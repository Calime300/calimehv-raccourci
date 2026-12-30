package serveur

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// jetonTest is a fake token, used only in tests.
const jetonTest = "jeton-de-test-0123456789"

// serveurFaux starts a fake server and returns a client for it. hits counts the requests it receives.
func serveurFaux(t *testing.T, gestion http.HandlerFunc) (*Client, *int) {
	t.Helper()
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		gestion(w, r)
	}))
	t.Cleanup(srv.Close)
	c, err := Nouveau(srv.URL, jetonTest)
	if err != nil {
		t.Fatalf("Nouveau : %v", err)
	}
	return c, &hits
}

func TestVerifierAdresse(t *testing.T) {
	bonnes := [][2]string{
		{"https://serveur.exemple.fr/", "https://serveur.exemple.fr"},
		{"http://localhost:8766", "http://localhost:8766"},
		{"http://127.0.0.1:8766", "http://127.0.0.1:8766"},
		{"http://192.168.1.20:8766", "http://192.168.1.20:8766"},
		{"http://[::1]:8766", "http://[::1]:8766"},
	}
	for _, cas := range bonnes {
		got, err := VerifierAdresse(cas[0])
		if err != nil || got != cas[1] {
			t.Errorf("VerifierAdresse(%q) = %q, %v ; attendu %q", cas[0], got, err, cas[1])
		}
	}
	mauvaises := []string{
		"http://serveur.exemple.fr",
		"ftp://serveur.exemple.fr",
		"https://utilisateur:motdepasse@serveur.exemple.fr",
		"https://serveur.exemple.fr/?a=1",
		"https://serveur.exemple.fr/#x",
		"",
	}
	for _, entree := range mauvaises {
		if _, err := VerifierAdresse(entree); err == nil {
			t.Errorf("VerifierAdresse(%q) accepte à tort", entree)
		}
	}
}

func TestReglagesEnvoieLeJeton(t *testing.T) {
	c, _ := serveurFaux(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+jetonTest {
			http.Error(w, `{"error":"Jeton absent."}`, http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(Reglages{
			Format:      1,
			Boites:      Boites{Stock: true, Scans: true},
			Personnages: []Personnage{{Nom: "Alina Exemple", Coche: true, Date: 5}},
			NomBnet:     "Alina",
		})
	})
	r, err := c.Reglages()
	if err != nil {
		t.Fatalf("Reglages : %v", err)
	}
	if !r.Boites.Scans || !r.Boites.Stock || r.Boites.Or || len(r.Personnages) != 1 || r.NomBnet != "Alina" {
		t.Errorf("réglages mal lus : %+v", r)
	}
}

func TestRedirectionNonSuivie(t *testing.T) {
	ailleurs := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/api/envoi/reglages", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ailleurs", http.StatusFound)
	})
	mux.HandleFunc("/ailleurs", func(w http.ResponseWriter, r *http.Request) {
		ailleurs++
		w.Write([]byte(`{"format":1}`))
	})
	c, _ := serveurFaux(t, mux.ServeHTTP)
	_, err := c.Reglages()
	if err == nil || !strings.Contains(err.Error(), "redirection") {
		t.Fatalf("erreur attendue pour une redirection, reçu %v", err)
	}
	if ailleurs != 0 {
		t.Errorf("la redirection a été suivie (%d fois)", ailleurs)
	}
}

func TestErreurSansJeton(t *testing.T) {
	c, _ := serveurFaux(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"Jeton absent, inconnu ou révoqué."}`, http.StatusUnauthorized)
	})
	_, err := c.Reglages()
	if err == nil || !strings.Contains(err.Error(), "(401)") {
		t.Fatalf("erreur 401 attendue, reçu %v", err)
	}
	if strings.Contains(err.Error(), jetonTest) {
		t.Errorf("le jeton apparaît dans le message d'erreur")
	}
}

func TestEnvoiFichierGzip(t *testing.T) {
	c, _ := serveurFaux(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/envoi/addon" {
			t.Errorf("requête inattendue : %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Encoding") != "gzip" || r.Header.Get("X-Fichier-Modifie") != "1767000000" {
			t.Errorf("en-têtes incorrects : %v", r.Header)
		}
		gz, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Fatalf("corps non gzip : %v", err)
		}
		donnees, _ := io.ReadAll(gz)
		if string(donnees) != "CalimeHVDB = {}\n" {
			t.Errorf("contenu reçu = %q", donnees)
		}
		w.Write([]byte(`{"ok":true,"changed":true,"summary":{"personnages":1}}`))
	})
	bilan, err := c.EnvoyerFichier("addon", []byte("CalimeHVDB = {}\n"), 1767000000)
	if err != nil {
		t.Fatalf("EnvoyerFichier : %v", err)
	}
	if !bilan.Changed {
		t.Errorf("changed attendu à vrai")
	}
}

func TestFichierTropGrosNonEnvoye(t *testing.T) {
	c, hits := serveurFaux(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true}`))
	})
	// Random bytes do not shrink with gzip: more than 8 MB once compressed.
	donnees := make([]byte, 9*1024*1024)
	rand.New(rand.NewSource(1)).Read(donnees)
	if _, err := c.EnvoyerFichier("addon", donnees, 1767000000); err == nil {
		t.Fatalf("erreur attendue pour un fichier de plus de 8 Mo")
	}
	if *hits != 0 {
		t.Errorf("une requête a été envoyée (%d)", *hits)
	}
}

func TestGenreInconnu(t *testing.T) {
	c, hits := serveurFaux(t, func(w http.ResponseWriter, r *http.Request) {})
	if _, err := c.EnvoyerFichier("autre", []byte("x"), 1767000000); err == nil {
		t.Fatalf("genre inconnu accepté")
	}
	if *hits != 0 {
		t.Errorf("une requête a été envoyée")
	}
}

// The settings give the date of each box's last choice; a missing field means 0 (never chosen).
func TestReglagesLitLesDatesDesCases(t *testing.T) {
	c, _ := serveurFaux(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"format":1,"boites":{"or":true},"boites_dates":{"or":7}}`))
	})
	r, err := c.Reglages()
	if err != nil {
		t.Fatalf("Reglages : %v", err)
	}
	if r.DateBoite("or") != 7 || r.DateBoite("stock") != 0 {
		t.Errorf("dates des cases mal lues : or=%d stock=%d", r.DateBoite("or"), r.DateBoite("stock"))
	}
	var vide Reglages
	if vide.DateBoite("scans") != 0 {
		t.Errorf("sans dates, la date doit être 0")
	}
}

// EnvoyerBoitesDatees sends the key boites_datees with the coche and date of each box.
func TestEnvoyerBoitesDateesEnvoieLeBonCorps(t *testing.T) {
	c, _ := serveurFaux(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("méthode = %s ; attendu PUT", r.Method)
		}
		var recu struct {
			Boites map[string]BoiteDatee `json:"boites_datees"`
		}
		if err := json.NewDecoder(r.Body).Decode(&recu); err != nil {
			t.Fatalf("corps illisible : %v", err)
		}
		if got := recu.Boites["stock"]; !got.Coche || got.Date != 5 || len(recu.Boites) != 1 {
			t.Errorf("boites_datees reçues = %+v", recu.Boites)
		}
		w.Write([]byte(`{"format":1,"boites_dates":{"stock":5}}`))
	})
	rep, err := c.EnvoyerBoitesDatees(map[string]BoiteDatee{"stock": {Coche: true, Date: 5}})
	if err != nil {
		t.Fatalf("EnvoyerBoitesDatees : %v", err)
	}
	if rep.DateBoite("stock") != 5 {
		t.Errorf("réponse sans la date envoyée : %+v", rep.BoitesDates)
	}
}
