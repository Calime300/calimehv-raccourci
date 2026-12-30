package appli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"calimehv-raccourci/internal/serveur"
)

// faireServeurReglages answers the settings like the server, keeps the bodies of the PUTs, and can refuse them.
func faireServeurReglages(t *testing.T, refuser bool, corps *[]string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+jetonTest {
			http.Error(w, `{"error":"Jeton absent."}`, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/api/envoi/reglages":
			b, _ := io.ReadAll(r.Body)
			*corps = append(*corps, string(b))
			if refuser {
				http.Error(w, `{"error":"Erreur 500 du serveur."}`, http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(serveur.Reglages{Format: 1, Boites: serveur.Boites{Or: true, Stock: true},
				Personnages: []serveur.Personnage{{Royaume: "", Nom: "Alina Exemple", Coche: false, Date: 1}}, NomBnet: "Alina"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/envoi/reglages":
			json.NewEncoder(w).Encode(serveur.Reglages{Format: 1, Boites: serveur.Boites{Or: true},
				Personnages: []serveur.Personnage{{Royaume: "", Nom: "Alina Exemple", Coche: true, Date: 1}}, NomBnet: "Alina"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/livraison/versions":
			w.Write([]byte(`{"programme":{}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// Each click sends only its own box, and the window then shows the server's answer.
func TestChangerCaseEnvoieSaSeuleCase(t *testing.T) {
	var corps []string
	srv := faireServeurReglages(t, false, &corps)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	s.prefs.DossierJeu = faireJeu(t)
	s.Rafraichir()

	e := s.ChangerCase("stock", true)
	if len(corps) != 1 || !strings.Contains(corps[0], `"boites":{"stock":true}`) {
		t.Fatalf("corps envoyé inattendu : %v", corps)
	}
	if !e.Boites.Stock || !e.Boites.Or {
		t.Errorf("la fenêtre ne montre pas la réponse du serveur : %+v", e.Boites)
	}
}

// A refused save puts the box back as the server has it, and says so.
func TestChangerCaseEchecRemetLaCase(t *testing.T) {
	var corps []string
	srv := faireServeurReglages(t, true, &corps)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	s.prefs.DossierJeu = faireJeu(t)
	s.Rafraichir()

	e := s.ChangerCase("ventes", true)
	if !e.Erreur || !strings.Contains(e.Message, "Non enregistré") {
		t.Errorf("l'échec n'est pas dit : erreur=%v message=%q", e.Erreur, e.Message)
	}
	if e.Boites.Ventes {
		t.Errorf("la case doit revenir comme sur le serveur")
	}
	if strings.Contains(e.Message, jetonTest) {
		t.Errorf("le message contient le jeton")
	}
}

// A character's checkbox is found by its key and saved with today's date.
func TestChangerPersonnageEnvoieUnPersonnage(t *testing.T) {
	var corps []string
	srv := faireServeurReglages(t, false, &corps)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	s.prefs.DossierJeu = faireJeu(t)
	s.Rafraichir()

	e := s.ChangerPersonnage("Alina Exemple", false)
	if len(corps) != 1 || !strings.Contains(corps[0], `"coche":false`) || !strings.Contains(corps[0], `"nom":"Alina Exemple"`) {
		t.Fatalf("corps envoyé inattendu : %v", corps)
	}
	if e.Erreur {
		t.Errorf("erreur inattendue : %s", e.Message)
	}
}
