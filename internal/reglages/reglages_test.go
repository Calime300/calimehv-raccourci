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

// programmeDans writes a fake program (no block) named CalimeHV.exe in dossier, and returns its path.
func programmeDans(t *testing.T, dossier string) string {
	t.Helper()
	exe := filepath.Join(dossier, "CalimeHV.exe")
	if err := os.WriteFile(exe, []byte("FAUX-PROGRAMME"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

// fichierACote writes CalimeHV-reglages.json next to exe, with the given content.
func fichierACote(t *testing.T, exe, contenu string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(filepath.Dir(exe), NomFichierACote), []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

const reglagesACote = `{"format":1,"serveur":"https://serveur.exemple.fr","acces":"cle-de-test-fichier",` +
	`"boites":{"stock":false,"ventes":true,"or":false,"metiers":false,"scans":true}}`

// A program with only the settings file next to it: the file is read and copied.
func TestChargerFichierACoteSeul(t *testing.T) {
	dossier := t.TempDir()
	exe := programmeDans(t, dossier)
	fichierACote(t, exe, reglagesACote)
	config := filepath.Join(t.TempDir(), "config")

	r, err := Charger(config, exe)
	if err != nil {
		t.Fatalf("Charger : %v", err)
	}
	if r.Serveur != "https://serveur.exemple.fr" || r.Acces != "cle-de-test-fichier" || !r.Boites.Ventes {
		t.Errorf("réglages du fichier mal lus : %+v", r)
	}
	if err := VerifierCopie(config); err != nil {
		t.Errorf("la copie doit être écrite : %v", err)
	}
}

// A program with only the old block at its end still works (programs made before the file existed).
func TestChargerBlocSeul(t *testing.T) {
	exe := programmeAvecBloc(t, blocTest)
	r, err := Charger(filepath.Join(t.TempDir(), "config"), exe)
	if err != nil || r.Acces != "jeton-de-test-0123456789" {
		t.Fatalf("bloc seul : %v %+v", err, r)
	}
}

// With the file next to the program and an old block, the file wins.
func TestChargerFichierGagneSurBloc(t *testing.T) {
	dossier := t.TempDir()
	src := programmeDans(t, dossier)
	exe := filepath.Join(dossier, "avec-bloc.exe")
	if err := bloc.Append(src, exe, []byte(blocTest)); err != nil {
		t.Fatal(err)
	}
	fichierACote(t, exe, reglagesACote)
	r, err := Charger(filepath.Join(t.TempDir(), "config"), exe)
	if err != nil || r.Serveur != "https://serveur.exemple.fr" || r.Acces != "cle-de-test-fichier" {
		t.Fatalf("le fichier à côté doit gagner sur le bloc : %v %+v", err, r)
	}
}

// A settings file next to the program, with another server than the copy, replaces the copy and forgets the sends.
func TestChargerFichierACoteAutreAdresse(t *testing.T) {
	dossier := t.TempDir()
	exe := programmeDans(t, dossier)
	fichierACote(t, exe, `{"format":1,"serveur":"http://localhost:8766","acces":"cle-de-test-fichier"}`)
	config := t.TempDir()
	if _, err := Charger(config, exe); err != nil {
		t.Fatal(err)
	}
	etat := filepath.Join(config, "etat.json")
	if err := os.WriteFile(etat, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	fichierACote(t, exe, reglagesACote)
	r, err := Charger(config, exe)
	if err != nil || r.Serveur != "https://serveur.exemple.fr" {
		t.Fatalf("la copie doit être remplacée : %v %+v", err, r)
	}
	if _, err := os.Stat(etat); !os.IsNotExist(err) {
		t.Fatal("la trace des envois doit être effacée")
	}
}

// A damaged settings file next to the program: the copy is kept when there is one.
func TestChargerFichierACoteAbimeGardeLaCopie(t *testing.T) {
	dossier := t.TempDir()
	exe := programmeDans(t, dossier)
	config := t.TempDir()
	fichierACote(t, exe, reglagesACote)
	if _, err := Charger(config, exe); err != nil {
		t.Fatal(err)
	}
	fichierACote(t, exe, "pas du json")
	r, err := Charger(config, exe)
	if err != nil || r.Acces != "cle-de-test-fichier" {
		t.Fatalf("la copie doit être gardée : %v %+v", err, r)
	}
}

// A damaged settings file next to the program and no copy: a clear error, nothing is copied.
func TestChargerFichierACoteAbimeSansCopie(t *testing.T) {
	dossier := t.TempDir()
	exe := programmeDans(t, dossier)
	fichierACote(t, exe, "pas du json")
	config := filepath.Join(t.TempDir(), "config")
	_, err := Charger(config, exe)
	if err == nil || err.Error() != errFichierACoteAbime.Error() {
		t.Fatalf("erreur claire attendue, reçu %v", err)
	}
	if _, err := os.Stat(filepath.Join(config, NomFichier)); !os.IsNotExist(err) {
		t.Fatal("aucune copie ne doit être écrite")
	}
}

// No settings at all (zip not unzipped): the message says to unzip the whole folder, and no copy is written.
func TestChargerAucunReglage(t *testing.T) {
	dossier := t.TempDir()
	exe := programmeDans(t, dossier)
	config := filepath.Join(dossier, "config")
	_, err := Charger(config, exe)
	if err == nil || err.Error() != "Dézippe tout le dossier puis relance CalimeHV." {
		t.Fatalf("message attendu, reçu %v", err)
	}
	if _, err := os.Stat(filepath.Join(config, NomFichier)); !os.IsNotExist(err) {
		t.Fatal("aucune copie ne doit être écrite")
	}
}

// A program that does not exist at its path (moved away) and no copy: same message.
func TestChargerProgrammeAbsent(t *testing.T) {
	_, err := Charger(t.TempDir(), filepath.Join(t.TempDir(), "absent.exe"))
	if err != ErrPasDeReglages {
		t.Fatalf("message attendu, reçu %v", err)
	}
}

// The copy is checked before an update replaces the program.
func TestVerifierCopie(t *testing.T) {
	config := t.TempDir()
	if VerifierCopie(config) == nil {
		t.Fatal("sans copie, la vérification doit échouer")
	}
	if err := os.WriteFile(filepath.Join(config, NomFichier), []byte("pas du json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if VerifierCopie(config) == nil {
		t.Fatal("une copie abîmée doit échouer")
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
