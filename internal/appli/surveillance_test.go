package appli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"calimehv-raccourci/internal/serveur"
)

// faireServeurComptant answers like faireServeur and counts the sends (POST). The counter is atomic, so the test
// can read it while the send's last requests still run.
func faireServeurComptant(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	var envois int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+jetonTest {
			http.Error(w, `{"error":"Jeton absent."}`, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/envoi/reglages",
			r.Method == http.MethodPut && r.URL.Path == "/api/envoi/reglages":
			json.NewEncoder(w).Encode(serveur.Reglages{Format: 1, Boites: serveur.Boites{Or: true}, NomBnet: "Alina"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/livraison/versions":
			w.Write([]byte(`{"programme":{}}`))
		case r.Method == http.MethodPost:
			atomic.AddInt32(&envois, 1)
			w.Write([]byte(`{"ok":true,"changed":true,"summary":{}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return srv, &envois
}

// cheminLuaCalime is the CalimeHV.lua of the test game folder.
func cheminLuaCalime(jeu string) string {
	return filepath.Join(jeu, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua")
}

// reecrire changes the saved file the way the game does on /reload: a new content, so a new size and time.
func reecrire(t *testing.T, jeu, contenu string) {
	t.Helper()
	if err := os.WriteFile(cheminLuaCalime(jeu), []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

// preparer makes a service that has read the settings and the game folder, with its baseline not yet taken.
func preparer(t *testing.T) (*Service, string, *int32, func()) {
	t.Helper()
	srv, envois := faireServeurComptant(t)
	config := faireConfig(t, srv.URL)
	jeu := faireJeu(t)
	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	s.prefs.DossierJeu = jeu
	s.Rafraichir()
	if !s.Etat().Lu {
		t.Fatalf("lecture non faite : %+v", s.Etat())
	}
	return s, jeu, envois, srv.Close
}

// The first observation is the baseline: no send, even though the files are there.
func TestSurveillancePremierPassageSansEnvoi(t *testing.T) {
	s, _, envois, fin := preparer(t)
	defer fin()
	if s.VerifierSurveillance(func() {}) {
		t.Fatal("un envoi au premier passage")
	}
	s.VerifierSurveillance(func() {})
	if *envois != 0 {
		t.Errorf("envois sans changement = %d", *envois)
	}
}

// A rewrite is sent once the file reads the same on two consecutive checks, not before.
func TestSurveillanceEnvoieApresUneReecriture(t *testing.T) {
	s, jeu, envois, fin := preparer(t)
	defer fin()
	s.VerifierSurveillance(func() {}) // baseline

	reecrire(t, jeu, luaAddon+"\n-- /reload\n")
	if s.VerifierSurveillance(func() {}) {
		t.Fatal("envoi dès le premier constat du changement")
	}
	if !s.VerifierSurveillance(func() {}) {
		t.Fatal("pas d'envoi après un changement stable")
	}
	attendreFin(t, s)
	if *envois == 0 {
		t.Error("aucun envoi au serveur")
	}

	// The same files again: nothing new to send.
	avant := *envois
	s.VerifierSurveillance(func() {})
	s.VerifierSurveillance(func() {})
	attendreFin(t, s)
	if *envois != avant {
		t.Errorf("envoi sans changement : %d -> %d", avant, *envois)
	}
}

// While the file keeps changing, nothing is sent.
func TestSurveillancePasEnvoiPendantLeChangement(t *testing.T) {
	s, jeu, envois, fin := preparer(t)
	defer fin()
	s.VerifierSurveillance(func() {})

	reecrire(t, jeu, luaAddon+"-- a")
	s.VerifierSurveillance(func() {})
	reecrire(t, jeu, luaAddon+"-- ab")
	s.VerifierSurveillance(func() {})
	reecrire(t, jeu, luaAddon+"-- abc")
	s.VerifierSurveillance(func() {})
	if s.Etat().Occupe || *envois != 0 {
		t.Fatalf("envoi pendant que le fichier change : occupe=%v envois=%d", s.Etat().Occupe, *envois)
	}
}

// A change met while a send runs is kept, and sent on a later check once the send is over.
func TestSurveillanceAttendUnEnvoiEnCours(t *testing.T) {
	s, jeu, envois, fin := preparer(t)
	defer fin()
	s.VerifierSurveillance(func() {})

	s.mu.Lock()
	s.occupe = true // a send from a click runs
	s.mu.Unlock()
	reecrire(t, jeu, luaAddon+"\n-- /reload\n")
	s.VerifierSurveillance(func() {})
	if s.VerifierSurveillance(func() {}) {
		t.Fatal("envoi lancé pendant un autre envoi")
	}
	if *envois != 0 {
		t.Fatalf("envois pendant l'envoi en cours = %d", *envois)
	}

	s.mu.Lock()
	s.occupe = false
	s.mu.Unlock()
	if !s.VerifierSurveillance(func() {}) {
		t.Fatal("le changement gardé n'est pas envoyé après l'envoi")
	}
	attendreFin(t, s)
	if *envois == 0 {
		t.Error("aucun envoi après l'attente")
	}
}

// With no game folder or no account chosen, nothing happens.
func TestSurveillanceRienSansCompte(t *testing.T) {
	s, jeu, envois, fin := preparer(t)
	defer fin()
	s.mu.Lock()
	s.apercu.Compte = ""
	s.mu.Unlock()
	// A second account folder and no choice: neither is watched.
	if err := os.MkdirAll(filepath.Join(jeu, "WTF", "Account", "COMPTE-DEUX", "SavedVariables"), 0o755); err != nil {
		t.Fatal(err)
	}
	s.VerifierSurveillance(func() {})
	reecrire(t, jeu, luaAddon+"-- x")
	s.VerifierSurveillance(func() {})
	if s.VerifierSurveillance(func() {}) || *envois != 0 {
		t.Errorf("envoi sans compte : envois=%d", *envois)
	}

	// No game folder at all.
	vide := Nouveau(filepath.Join(t.TempDir(), "programme.exe"), t.TempDir(), "fr-FR")
	if vide.VerifierSurveillance(func() {}) {
		t.Error("envoi sans dossier du jeu")
	}
}

// The automatic send can be turned off: a rewrite then sends nothing, and turning it on again does not send the
// changes made while it was off.
func TestSurveillanceArretEtReprise(t *testing.T) {
	s, jeu, envois, fin := preparer(t)
	defer fin()
	s.VerifierSurveillance(func() {})

	s.ChangerEnvoiAuto(false)
	reecrire(t, jeu, luaAddon+"-- arret")
	s.VerifierSurveillance(func() {})
	if s.VerifierSurveillance(func() {}) || *envois != 0 {
		t.Fatalf("envoi automatique alors qu'il est arrêté : envois=%d", *envois)
	}

	s.ChangerEnvoiAuto(true)
	if s.VerifierSurveillance(func() {}) || s.VerifierSurveillance(func() {}) {
		t.Fatal("les changements faits pendant l'arrêt sont envoyés à la reprise")
	}
	if *envois != 0 {
		t.Errorf("envois à la reprise = %d", *envois)
	}

	// A new change, with the send on, is sent.
	reecrire(t, jeu, luaAddon+"-- apres reprise")
	s.VerifierSurveillance(func() {})
	if !s.VerifierSurveillance(func() {}) {
		t.Fatal("pas d'envoi après une réécriture, l'envoi automatique étant remis")
	}
	attendreFin(t, s)
}

// On by default: no saved choice means on, and the state says so.
func TestEnvoiAutoActifParDefaut(t *testing.T) {
	config := t.TempDir()
	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	if !s.Etat().EnvoiAuto {
		t.Error("l'envoi automatique n'est pas actif par défaut")
	}
	// A preferences file from before the choice existed: still on.
	if err := ecrirePrefs(config, Prefs{Langue: "fr", Compte: "COMPTE-TEST"}); err != nil {
		t.Fatal(err)
	}
	if !Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR").Etat().EnvoiAuto {
		t.Error("ancien fichier de préférences : envoi automatique éteint")
	}
}

// The choice is kept in preferences.json and read again by a new start.
func TestEnvoiAutoMemorise(t *testing.T) {
	config := t.TempDir()
	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	if e := s.ChangerEnvoiAuto(false); e.EnvoiAuto {
		t.Fatal("l'état garde l'envoi automatique actif après l'arrêt")
	}
	if p := lirePrefs(config); p.EnvoiAuto == nil || *p.EnvoiAuto {
		t.Fatalf("préférence non enregistrée : %+v", p)
	}
	if Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR").Etat().EnvoiAuto {
		t.Error("au redémarrage, l'envoi automatique est revenu actif")
	}
	s.ChangerEnvoiAuto(true)
	if !Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR").Etat().EnvoiAuto {
		t.Error("l'envoi automatique remis n'est pas gardé")
	}
}

// Server unreachable at the first read: the account stays watched, and the next rewrite is sent once it answers.
func TestSurveillanceApresUnePremiereLectureRatee(t *testing.T) {
	bon, envois := faireServeurComptant(t)
	defer bon.Close()
	var coupe atomic.Bool
	coupe.Store(true)
	relais := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if coupe.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		bon.Config.Handler.ServeHTTP(w, r)
	}))
	defer relais.Close()

	config := faireConfig(t, relais.URL)
	jeu := faireJeu(t)
	s := Nouveau(filepath.Join(config, "programme.exe"), config, "fr-FR")
	s.prefs.DossierJeu = jeu
	s.Rafraichir()
	if s.Etat().Lu {
		t.Fatal("la lecture devait échouer")
	}
	s.VerifierSurveillance(func() {}) // baseline

	coupe.Store(false)
	reecrire(t, jeu, luaAddon+"\n-- /reload\n")
	s.VerifierSurveillance(func() {})
	if !s.VerifierSurveillance(func() {}) {
		t.Fatal("pas d'envoi après une première lecture ratée")
	}
	attendreFin(t, s)
	if atomic.LoadInt32(envois) == 0 {
		t.Error("aucun envoi au serveur")
	}
}
