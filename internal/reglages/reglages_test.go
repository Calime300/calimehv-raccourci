package reglages

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"calimehv-raccourci/internal/bloc"
)

// blocTest is a settings block with a fake token.
const blocTest = `{"format":1,"serveur":"http://localhost:8766","acces":"jeton-de-test-0123456789",` +
	`"boites":{"stock":true,"ventes":false,"or":false,"metiers":true,"scans":true}}`

// programmeAvecBloc writes a fake program that carries the settings block, and returns its path.
func programmeAvecBloc(t *testing.T, js string) string {
	t.Helper()
	dossier := t.TempDir()
	src := filepath.Join(dossier, "source.exe")
	if err := os.WriteFile(src, []byte("FAUX-PROGRAMME"), 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dossier, "essai.exe")
	if err := bloc.Append(src, exe, []byte(js)); err != nil {
		t.Fatalf("bloc.Append : %v", err)
	}
	return exe
}

func TestChargerPremierLancement(t *testing.T) {
	exe := programmeAvecBloc(t, blocTest)
	config := filepath.Join(t.TempDir(), "config")

	r, err := Charger(config, exe)
	if err != nil {
		t.Fatalf("Charger : %v", err)
	}
	if r.Acces != "jeton-de-test-0123456789" || !r.Boites.Scans || r.Boites.Ventes {
		t.Errorf("réglages mal lus : serveur=%q boites=%+v", r.Serveur, r.Boites)
	}
	info, err := os.Stat(filepath.Join(config, NomFichier))
	if err != nil {
		t.Fatalf("la copie n'a pas été faite : %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("droits de la copie = %v ; attendu 0600", info.Mode().Perm())
	}

	// With the same server and the same access, the copy is what is read from now on.
	modifiee := strings.Replace(blocTest, "\"boites\":{\"stock\":true", "\"boites\":{\"stock\":false", 1)
	if err := os.WriteFile(filepath.Join(config, NomFichier), []byte(modifiee), 0o600); err != nil {
		t.Fatal(err)
	}
	r2, err := Charger(config, exe)
	if err != nil {
		t.Fatalf("second Charger : %v", err)
	}
	if r2.Boites.Stock {
		t.Errorf("la copie n'a pas été relue : boites = %+v", r2.Boites)
	}
}

func TestChargerSansBloc(t *testing.T) {
	dossier := t.TempDir()
	exe := filepath.Join(dossier, "sans-bloc.exe")
	if err := os.WriteFile(exe, []byte("FAUX-PROGRAMME"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Charger(filepath.Join(dossier, "config"), exe)
	if err == nil || !strings.Contains(err.Error(), "pas de réglages") {
		t.Fatalf("erreur attendue, reçu %v", err)
	}
}

func TestValiderRefuseLesMauvaisReglages(t *testing.T) {
	mauvais := []string{
		`{"format":2,"serveur":"https://serveur.exemple.fr","acces":"x"}`,
		`{"format":1,"serveur":"http://serveur.exemple.fr","acces":"x"}`,
		`{"format":1,"serveur":"https://serveur.exemple.fr","acces":"  "}`,
		`pas du json`,
	}
	for _, js := range mauvais {
		if _, err := Valider([]byte(js)); err == nil {
			t.Errorf("Valider accepte à tort : %s", js)
		}
	}
}

// A program downloaded again replaces the saved copy and forgets the past sends; the same access changes nothing.
func TestChargerProgrammeRetelecharge(t *testing.T) {
	dossier := t.TempDir()
	ancien := programmeAvecBloc(t, `{"format":1,"serveur":"http://localhost:8766","acces":"ancien"}`)
	if _, err := Charger(dossier, ancien); err != nil {
		t.Fatal(err)
	}
	etat := filepath.Join(dossier, "etat.json")
	if err := os.WriteFile(etat, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Charger(dossier, ancien); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(etat); err != nil {
		t.Fatalf("la trace des envois doit rester : %v", err)
	}
	neuf := programmeAvecBloc(t, `{"format":1,"serveur":"https://serveur.exemple.fr","acces":"neuf"}`)
	r, err := Charger(dossier, neuf)
	if err != nil || r.Serveur != "https://serveur.exemple.fr" || r.Acces != "neuf" {
		t.Fatalf("nouveau bloc ignoré : %v %q", err, r.Serveur)
	}
	if _, err := os.Stat(etat); !os.IsNotExist(err) {
		t.Fatal("la trace des envois doit être effacée")
	}
	r, err = Charger(dossier, filepath.Join(dossier, "absent.exe"))
	if err != nil || r.Acces != "neuf" {
		t.Fatalf("la copie doit servir quand le programme n'a pas de bloc : %v", err)
	}
}

// The key of a member is the same for every download: a program with the same key but another server still
// replaces the copy (it forgets the past sends), and a key with a dot is accepted.
func TestChargerMemeCleAutreServeur(t *testing.T) {
	dossier := t.TempDir()
	cle := "12.abcDEF_-xyz"
	ancien := programmeAvecBloc(t, `{"format":1,"serveur":"http://localhost:8766","acces":"`+cle+`"}`)
	if _, err := Charger(dossier, ancien); err != nil {
		t.Fatal(err)
	}
	etat := filepath.Join(dossier, "etat.json")
	if err := os.WriteFile(etat, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	autre := programmeAvecBloc(t, `{"format":1,"serveur":"https://serveur.exemple.fr","acces":"`+cle+`"}`)
	r, err := Charger(dossier, autre)
	if err != nil || r.Serveur != "https://serveur.exemple.fr" || r.Acces != cle {
		t.Fatalf("adresse changée : la copie doit être remplacée : %v %q", err, r.Serveur)
	}
	if _, err := os.Stat(etat); !os.IsNotExist(err) {
		t.Fatal("la trace des envois doit être effacée quand l'adresse change")
	}
	if _, err := Valider([]byte(`{"format":1,"serveur":"https://serveur.exemple.fr","acces":"` + cle + `"}`)); err != nil {
		t.Fatalf("une clé avec un point doit être acceptée : %v", err)
	}
}
