package miseajour

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"calimehv-raccourci/internal/bloc"
	"calimehv-raccourci/internal/serveur"
)

// entree is one file of a test zip. A non-zero mode sets the zip's file mode (used for links).
type entree struct {
	nom     string
	contenu string
	mode    fs.FileMode
}

func faireZip(t *testing.T, entrees []entree) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, e := range entrees {
		h := &zip.FileHeader{Name: e.nom, Method: zip.Deflate}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		f, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(e.contenu)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// instantane lists every file under racine with its content, to check what was written.
func instantane(t *testing.T, racine string) map[string]string {
	t.Helper()
	res := map[string]string{}
	err := filepath.WalkDir(racine, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		donnees, err := os.ReadFile(chemin)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(racine, chemin)
		res[filepath.ToSlash(rel)] = string(donnees)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func ecrire(t *testing.T, chemin, contenu string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chemin, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

// jeuDeTest makes a game folder with Interface/AddOns (and an Auctionator folder that must never be touched).
func jeuDeTest(t *testing.T) string {
	t.Helper()
	jeu := t.TempDir()
	if err := os.MkdirAll(filepath.Join(jeu, "Interface", "AddOns", "Auctionator"), 0o755); err != nil {
		t.Fatal(err)
	}
	ecrire(t, filepath.Join(jeu, "Interface", "AddOns", "Auctionator", "Auctionator.toc"), "auctionator")
	return jeu
}

func TestPlusRecente(t *testing.T) {
	cas := []struct {
		serveur, actuelle string
		voulu             bool
	}{
		{"1.2.0", "1.1.9", true},
		{"1.10.0", "1.9.0", true},
		{"1.1.0", "1.2.0", false},
		{"1.2.0", "1.2.0", false},
		{"", "1.2.0", false},
		{"2", "dev", true}, // a version that is not numbers: any difference counts
		{"1.2.0", "dev", true},
	}
	for _, c := range cas {
		if got := PlusRecente(c.serveur, c.actuelle); got != c.voulu {
			t.Errorf("PlusRecente(%q, %q) = %v ; attendu %v", c.serveur, c.actuelle, got, c.voulu)
		}
	}
}

func TestVerifierPublication(t *testing.T) {
	// sha256("abc") is known.
	donnees := []byte("abc")
	p := serveur.Publication{Sha256: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", Taille: 3}
	if err := VerifierPublication(donnees, p); err != nil {
		t.Errorf("fichier correct refusé : %v", err)
	}
	p.Sha256 = strings.ToUpper(p.Sha256)
	if err := VerifierPublication(donnees, p); err != nil {
		t.Errorf("l'empreinte en majuscules doit être acceptée : %v", err)
	}
	fausse := p
	fausse.Sha256 = strings.Repeat("0", 64)
	if err := VerifierPublication(donnees, fausse); err == nil {
		t.Errorf("une empreinte fausse doit être refusée")
	}
	taille := p
	taille.Taille = 4
	if err := VerifierPublication(donnees, taille); err == nil {
		t.Errorf("une taille fausse doit être refusée")
	}
}

// Every refused zip: nothing is returned, and the game folder is left as it was.
func TestLireAddonRefus(t *testing.T) {
	gros := strings.Repeat("0", TailleMaxFichierAddon+1)
	toc := entree{"CalimeHV/CalimeHV.toc", "## Title: CalimeHV", 0}
	cas := map[string][]byte{
		"pas un zip":          []byte("ceci n'est pas un zip"),
		"chemin avec ..":      faireZip(t, []entree{toc, {"CalimeHV/../evil.lua", "x", 0}}),
		"chemin absolu":       faireZip(t, []entree{toc, {"/CalimeHV/evil.lua", "x", 0}}),
		"lecteur (C:)":        faireZip(t, []entree{toc, {"C:/CalimeHV/evil.lua", "x", 0}}),
		"antislash":           faireZip(t, []entree{toc, {"CalimeHV\\evil.lua", "x", 0}}),
		"autre dossier":       faireZip(t, []entree{toc, {"Autre/evil.lua", "x", 0}}),
		"fichier à la racine": faireZip(t, []entree{toc, {"evil.lua", "x", 0}}),
		"lien":                faireZip(t, []entree{toc, {"CalimeHV/lien.lua", "x", fs.ModeSymlink | 0o777}}),
		"fichier en double":   faireZip(t, []entree{toc, {"CalimeHV/a.lua", "x", 0}, {"CalimeHV/a.lua", "y", 0}}),
		"sans CalimeHV.toc":   faireZip(t, []entree{{"CalimeHV/a.lua", "x", 0}}),
		"composant vide":      faireZip(t, []entree{toc, {"CalimeHV//a.lua", "x", 0}}),
		"fichier trop gros":   faireZip(t, []entree{toc, {"CalimeHV/gros.lua", gros, 0}}),
		"un seul refus parmi": faireZip(t, []entree{toc, {"CalimeHV/ok.lua", "x", 0}, {"CalimeHV/../bad", "x", 0}}),
	}
	for nom, zipDonnees := range cas {
		t.Run(nom, func(t *testing.T) {
			jeu := jeuDeTest(t)
			avant := instantane(t, jeu)
			fichiers, err := LireAddon(zipDonnees)
			if err == nil {
				t.Fatalf("zip refusé accepté (%d fichiers)", len(fichiers))
			}
			if fichiers != nil {
				t.Errorf("aucun fichier ne doit être rendu")
			}
			if apres := instantane(t, jeu); !sameMap(avant, apres) {
				t.Errorf("le dossier du jeu a changé")
			}
		})
	}
}

func sameMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func TestLireAddonAccepte(t *testing.T) {
	zipDonnees := faireZip(t, []entree{
		{"CalimeHV/", "", 0},
		{"CalimeHV/CalimeHV.toc", "## Title: CalimeHV", 0},
		{"CalimeHV/Choix.lua", "-- vide", 0},
		{"CalimeHV/Core/a.lua", "print(1)", 0},
	})
	fichiers, err := LireAddon(zipDonnees)
	if err != nil {
		t.Fatalf("zip correct refusé : %v", err)
	}
	var chemins []string
	for _, f := range fichiers {
		chemins = append(chemins, f.Chemin)
	}
	sort.Strings(chemins)
	voulu := "CalimeHV.toc,Choix.lua,Core/a.lua"
	if got := strings.Join(chemins, ","); got != voulu {
		t.Errorf("chemins = %s ; attendu %s", got, voulu)
	}
}

// The zip's Choix.lua never replaces the members' one; the other files are written; nothing else is written.
func TestInstallerAddonGardeChoix(t *testing.T) {
	jeu := jeuDeTest(t)
	addon := filepath.Join(jeu, "Interface", "AddOns", "CalimeHV")
	ecrire(t, filepath.Join(addon, "Choix.lua"), "choix du membre")
	ecrire(t, filepath.Join(addon, "CalimeHV.toc"), "ancien")
	avant := instantane(t, jeu)

	fichiers, err := LireAddon(faireZip(t, []entree{
		{"CalimeHV/CalimeHV.toc", "nouveau", 0},
		{"CalimeHV/Choix.lua", "vide", 0},
		{"CalimeHV/Core/a.lua", "a", 0},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if err := InstallerAddon(jeu, fichiers); err != nil {
		t.Fatalf("installation : %v", err)
	}
	apres := instantane(t, jeu)
	if apres["Interface/AddOns/CalimeHV/Choix.lua"] != "choix du membre" {
		t.Errorf("Choix.lua a été remplacé")
	}
	if apres["Interface/AddOns/CalimeHV/CalimeHV.toc"] != "nouveau" {
		t.Errorf("CalimeHV.toc non mis à jour")
	}
	if apres["Interface/AddOns/CalimeHV/Core/a.lua"] != "a" {
		t.Errorf("Core/a.lua non écrit")
	}
	for chemin := range apres {
		if _, etait := avant[chemin]; !etait && !strings.HasPrefix(chemin, "Interface/AddOns/CalimeHV/") {
			t.Errorf("fichier écrit hors de l'addon : %s", chemin)
		}
	}
	if apres["Interface/AddOns/Auctionator/Auctionator.toc"] != "auctionator" {
		t.Errorf("Auctionator touché")
	}
}

// Without Choix.lua in the folder, the zip's one is written (the empty default).
func TestInstallerAddonCreeChoixAbsent(t *testing.T) {
	jeu := jeuDeTest(t)
	fichiers, err := LireAddon(faireZip(t, []entree{
		{"CalimeHV/CalimeHV.toc", "t", 0},
		{"CalimeHV/Choix.lua", "vide", 0},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if err := InstallerAddon(jeu, fichiers); err != nil {
		t.Fatal(err)
	}
	donnees, err := os.ReadFile(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV", "Choix.lua"))
	if err != nil || string(donnees) != "vide" {
		t.Errorf("Choix.lua absent non créé : %v %q", err, donnees)
	}
}

// Without Interface\AddOns in the game folder, nothing is created.
func TestInstallerAddonSansAddOns(t *testing.T) {
	jeu := t.TempDir()
	fichiers := []Fichier{{Chemin: "CalimeHV.toc", Donnees: []byte("t")}}
	if err := InstallerAddon(jeu, fichiers); err == nil {
		t.Fatal("installation sans Interface\\AddOns acceptée")
	}
	if entrees, _ := os.ReadDir(jeu); len(entrees) != 0 {
		t.Errorf("le dossier du jeu a été modifié")
	}
}

// When a step fails, the files already written are put back as they were.
func TestInstallerAddonRetourArriere(t *testing.T) {
	jeu := jeuDeTest(t)
	addon := filepath.Join(jeu, "Interface", "AddOns", "CalimeHV")
	ecrire(t, filepath.Join(addon, "b.lua"), "vieux")

	appel := 0
	defer func(ancien func(string, string) error) { renommer = ancien }(renommer)
	renommer = func(a, b string) error {
		appel++
		if appel == 2 {
			return errors.New("échec simulé")
		}
		return os.Rename(a, b)
	}
	fichiers := []Fichier{
		{Chemin: "b.lua", Donnees: []byte("nouveau")},
		{Chemin: "c.lua", Donnees: []byte("nouveau c")},
	}
	if err := InstallerAddon(jeu, fichiers); err == nil {
		t.Fatal("un échec devait être signalé")
	}
	apres := instantane(t, jeu)
	if apres["Interface/AddOns/CalimeHV/b.lua"] != "vieux" {
		t.Errorf("b.lua n'a pas été remis : %q", apres["Interface/AddOns/CalimeHV/b.lua"])
	}
	if _, ok := apres["Interface/AddOns/CalimeHV/c.lua"]; ok {
		t.Errorf("c.lua ne devait pas rester")
	}
	for chemin := range apres {
		if strings.HasSuffix(chemin, suffixeTmp) {
			t.Errorf("fichier temporaire oublié : %s", chemin)
		}
	}
}

func TestPreparerProgrammeGardeLeBloc(t *testing.T) {
	dossier := t.TempDir()
	exe := filepath.Join(dossier, "CalimeHV.exe")
	ecrire(t, exe, "ancien programme")
	reglages := []byte(`{"format":1,"serveur":"https://serveur.exemple.fr","acces":"jeton","boites":{"stock":true}}`)

	chemin, err := PreparerProgramme(exe, []byte("NOUVEAU PROGRAMME"), reglages)
	if err != nil {
		t.Fatalf("préparation : %v", err)
	}
	js, err := bloc.Read(chemin)
	if err != nil || !bytes.Equal(js, reglages) {
		t.Errorf("bloc de réglages non gardé : %v", err)
	}
	donnees, _ := os.ReadFile(chemin)
	if !bytes.HasPrefix(donnees, []byte("NOUVEAU PROGRAMME")) {
		t.Errorf("le programme téléchargé n'est pas au début du fichier")
	}
	if got, _ := os.ReadFile(exe); string(got) != "ancien programme" {
		t.Errorf("le programme en cours a été touché")
	}
}

func TestPreparerProgrammeRefuseReglagesAbimes(t *testing.T) {
	dossier := t.TempDir()
	exe := filepath.Join(dossier, "CalimeHV.exe")
	if _, err := PreparerProgramme(exe, []byte("x"), []byte("pas du json")); err == nil {
		t.Fatal("réglages invalides acceptés")
	}
	if _, err := os.Stat(exe + suffixeNouveau); !os.IsNotExist(err) {
		t.Errorf("un fichier « nouveau » est resté")
	}
}

func TestRemplacerProgrammeEtRetour(t *testing.T) {
	dossier := t.TempDir()
	exe := filepath.Join(dossier, "CalimeHV.exe")
	nouveau := exe + suffixeNouveau
	ecrire(t, exe, "ancien")
	ecrire(t, nouveau, "nouveau")

	// Second rename (new file into the old name) fails: the old program must come back.
	appel := 0
	defer func(ancien func(string, string) error) { renommer = ancien }(renommer)
	renommer = func(a, b string) error {
		appel++
		if appel == 2 {
			return errors.New("échec simulé")
		}
		return os.Rename(a, b)
	}
	if err := RemplacerProgramme(exe, nouveau); err == nil {
		t.Fatal("un échec devait être signalé")
	}
	if got, _ := os.ReadFile(exe); string(got) != "ancien" {
		t.Errorf("l'ancien programme n'a pas été remis : %q", got)
	}
	if _, err := os.Stat(nouveau); !os.IsNotExist(err) {
		t.Errorf("le fichier nouveau est resté")
	}

	// Normal case: the new program takes the name, the old one is removed at the next start.
	ecrire(t, nouveau, "nouveau")
	renommer = os.Rename
	if err := RemplacerProgramme(exe, nouveau); err != nil {
		t.Fatalf("remplacement : %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "nouveau" {
		t.Errorf("le nouveau programme n'est pas en place")
	}
	NettoyerAncien(exe)
	if _, err := os.Stat(exe + suffixeAncien); !os.IsNotExist(err) {
		t.Errorf("l'ancien programme est resté après le nettoyage")
	}
}

func TestVersionAddonEnregistree(t *testing.T) {
	config := t.TempDir()
	if v := VersionAddonInstallee(config); v != "" {
		t.Errorf("version inconnue attendue, reçu %q", v)
	}
	if err := EcrireVersionAddon(config, "1.4", "abc"); err != nil {
		t.Fatal(err)
	}
	if v := VersionAddonInstallee(config); v != "1.4" {
		t.Errorf("version = %q", v)
	}
}

// The server's answers: a wrong token is refused without the token in the message; nothing published gives no entry.
func TestVersionsEtTelechargementAvecFauxServeur(t *testing.T) {
	const bon = "jeton-de-test"
	const contenu = "PROGRAMME"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+bon {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"Accès refusé."}`))
			return
		}
		switch r.URL.Path {
		case "/api/livraison/versions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"programme": map[string]any{"windows": map[string]any{"version": "1.2.0", "sha256": "x", "taille": 9}},
			})
		case "/api/livraison/programme":
			_, _ = w.Write([]byte(contenu))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := serveur.Nouveau(srv.URL, bon)
	if err != nil {
		t.Fatal(err)
	}
	v, err := c.Versions()
	if err != nil {
		t.Fatalf("versions : %v", err)
	}
	if p := v.Programme["windows"]; p == nil || p.Version != "1.2.0" || p.Taille != 9 {
		t.Errorf("versions mal lues : %+v", v)
	}
	if v.Addon != nil {
		t.Errorf("addon non publié : une entrée est apparue")
	}
	donnees, err := c.Telecharger("/api/livraison/programme?systeme=windows", 100)
	if err != nil || string(donnees) != contenu {
		t.Fatalf("téléchargement : %v %q", err, donnees)
	}
	if _, err := c.Telecharger("/api/livraison/programme?systeme=windows", 4); err == nil {
		t.Errorf("un fichier plus gros que la limite a été accepté")
	}

	mauvais, _ := serveur.Nouveau(srv.URL, "jeton-faux")
	_, err = mauvais.Versions()
	if err == nil {
		t.Fatal("mauvais jeton accepté")
	}
	if strings.Contains(err.Error(), "jeton-faux") {
		t.Errorf("le jeton apparaît dans le message")
	}
}
