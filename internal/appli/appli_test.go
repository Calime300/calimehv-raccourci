package appli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"calimehv-raccourci/internal/serveur"
)

const jetonTest = "jeton-de-test-0123456789"

// luaAddon is an invented CalimeHV.lua with one character.
const luaAddon = `CalimeHVDB = {
	["format"] = 1,
	["personnages"] = {
		["Alina Exemple"] = {
			["identite"] = { ["date"] = 1767000000, ["contenu"] = { ["nom"] = "Alina Exemple", ["royaume"] = "" } },
			["or"] = { ["date"] = 1767000000, ["contenu"] = { ["cuivre"] = 12345 } },
		},
	},
	["choix"] = {},
}
`

// faireConfig writes the settings copy and returns the config folder.
func faireConfig(t *testing.T, adresse string) string {
	t.Helper()
	config := t.TempDir()
	js := `{"format":1,"serveur":"` + adresse + `","acces":"` + jetonTest +
		`","boites":{"stock":false,"ventes":false,"or":true,"metiers":false,"scans":false}}`
	if err := os.WriteFile(filepath.Join(config, "reglages.json"), []byte(js), 0o600); err != nil {
		t.Fatal(err)
	}
	return config
}

// faireJeu writes an invented game folder with one account.
func faireJeu(t *testing.T) string {
	t.Helper()
	jeu := filepath.Join(t.TempDir(), "_forever_")
	compte := filepath.Join(jeu, "WTF", "Account", "COMPTE-TEST")
	if err := os.MkdirAll(filepath.Join(compte, "SavedVariables"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(compte, "Alina Exemple"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compte, "SavedVariables", "CalimeHV.lua"), []byte(luaAddon), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV"), 0o755); err != nil {
		t.Fatal(err)
	}
	return jeu
}

// faireServeur answers the settings request with one character of the account, and accepts the sends.
func faireServeur(t *testing.T, reponses *[]string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+jetonTest {
			http.Error(w, `{"error":"Jeton absent."}`, http.StatusUnauthorized)
			return
		}
		*reponses = append(*reponses, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/envoi/reglages",
			r.Method == http.MethodPut && r.URL.Path == "/api/envoi/reglages":
			json.NewEncoder(w).Encode(serveur.Reglages{
				Format:  1,
				Boites:  serveur.Boites{Or: true},
				NomBnet: "Alina",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/livraison/versions":
			w.Write([]byte(`{"programme":{}}`))
		case r.Method == http.MethodPost:
			w.Write([]byte(`{"ok":true,"changed":true,"summary":{}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// Launch reads only: nothing is written in the game folder, nothing is sent, and the state holds no token.
func TestRafraichirNeEcritRienEtNeCacheRien(t *testing.T) {
	var reponses []string
	srv := faireServeur(t, &reponses)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	jeu := faireJeu(t)

	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	s.prefs.DossierJeu = jeu
	avant := contenuDossier(t, jeu)
	e := s.Rafraichir()

	if !e.Lu || !e.DossierTrouve {
		t.Fatalf("lecture non faite : %+v", e)
	}
	if apres := contenuDossier(t, jeu); apres != avant {
		t.Errorf("le dossier du jeu a changé au lancement")
	}
	if strings.Join(reponses, "|") != "GET /api/livraison/versions|GET /api/envoi/reglages" {
		t.Errorf("requêtes au lancement = %v", reponses)
	}
	if texte, _ := json.Marshal(e); strings.Contains(string(texte), jetonTest) {
		t.Errorf("le jeton apparaît dans l'état")
	}
}

// A click sends the boxes and the changed characters; the report never holds the token.
func TestEnvoyerAvecClicEtRapportSansJeton(t *testing.T) {
	var reponses []string
	srv := faireServeur(t, &reponses)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	jeu := faireJeu(t)

	s := Nouveau(filepath.Join(config, "programme.exe"), config, "en-US")
	s.prefs.DossierJeu = jeu
	s.Rafraichir()

	fin := make(chan struct{}, 100)
	ok, _ := s.Envoyer(func() {
		fin <- struct{}{}
	})
	if !ok {
		t.Fatal("envoi refusé")
	}
	attendreFin(t, s)

	if !strings.Contains(strings.Join(reponses, "|"), "PUT /api/envoi/reglages") {
		t.Errorf("les cases n'ont pas été envoyées : %v", reponses)
	}
	rapport := s.Rapport()
	if strings.Contains(rapport, jetonTest) {
		t.Errorf("le rapport contient le jeton")
	}
	if !strings.Contains(rapport, "Boxes") {
		t.Errorf("rapport sans étapes : %s", rapport)
	}
	if !strings.Contains(rapport, "done") {
		t.Errorf("rapport sans états : %s", rapport)
	}
	// A click never writes in the game folder: no Choix.lua is created.
	if _, err := os.Stat(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV", "Choix.lua")); !os.IsNotExist(err) {
		t.Errorf("Choix.lua écrit par un clic : %v", err)
	}
}

// attendreFin waits until the send is over (the state says so).
func attendreFin(t *testing.T, s *Service) {
	t.Helper()
	for i := 0; i < 500; i++ {
		if !s.Etat().Occupe {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("l'envoi ne se termine pas")
}

// contenuDossier gives the names and sizes of all files of a folder (to detect any write).
func contenuDossier(t *testing.T, dossier string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(dossier, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s %d %d\n", p, info.Size(), info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestPreferencesAllerRetour(t *testing.T) {
	config := t.TempDir()
	if err := ecrirePrefs(config, Prefs{Langue: "en", DossierJeu: "C:\\exemple"}); err != nil {
		t.Fatal(err)
	}
	p := lirePrefs(config)
	if p.Langue != "en" || p.DossierJeu != "C:\\exemple" {
		t.Errorf("préférences relues : %+v", p)
	}
}

// TestVersionAddonDuJeu: the version comes from the .toc in the game, and is empty without it.
func TestVersionAddonDuJeu(t *testing.T) {
	dossier := t.TempDir()
	if v := versionAddonDuJeu(dossier); v != "" {
		t.Fatalf("sans addon : %q", v)
	}
	addon := filepath.Join(dossier, "Interface", "AddOns", "CalimeHV")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(addon, "CalimeHV.toc"), []byte("## Interface: 16001\r\n## Version: 0.15.0\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := versionAddonDuJeu(dossier); v != "0.15.0" {
		t.Fatalf("version lue : %q", v)
	}
}
