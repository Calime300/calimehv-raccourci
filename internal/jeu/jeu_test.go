package jeu

import (
	"os"
	"path/filepath"
	"testing"
)

// dossiers creates every folder of the list (with its parents) under root.
func dossiers(t *testing.T, root string, chemins ...string) {
	t.Helper()
	for _, c := range chemins {
		if err := os.MkdirAll(filepath.Join(root, c), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestChercherDossier(t *testing.T) {
	tmp := t.TempDir()
	dossiers(t, tmp, filepath.Join("World of Warcraft", "_forever_", "WTF"))

	trouve, err := ChercherDossier([]string{"", tmp})
	if err != nil {
		t.Fatalf("ChercherDossier : %v", err)
	}
	if want := filepath.Join(tmp, "World of Warcraft", "_forever_"); trouve != want {
		t.Errorf("trouvé %q ; attendu %q", trouve, want)
	}
	if _, err := ChercherDossier([]string{t.TempDir()}); err == nil {
		t.Errorf("erreur attendue quand le jeu est absent")
	}
}

func TestChoisirCompte(t *testing.T) {
	jeuDir := t.TempDir()
	racine := filepath.Join(jeuDir, "WTF", "Account")
	// First account: Alina in its first level.
	dossiers(t, racine, filepath.Join("COMPTE-A", "Alina-Exemple"))
	// Second account: Bruno in a realm folder.
	dossiers(t, racine, filepath.Join("COMPTE-B", "Royaume-Test", "Bruno Test"))
	dossiers(t, racine, "SavedVariables")

	personnages := []Personnage{{Nom: "Alina Exemple"}, {Nom: "Bruno Test"}}
	// Both accounts hold one character: the one with the newest CalimeHV.lua wins.
	dossiers(t, racine, filepath.Join("COMPTE-B", "SavedVariables"))
	if err := os.WriteFile(filepath.Join(racine, "COMPTE-B", "SavedVariables", "CalimeHV.lua"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	nom, dossier, err := ChoisirCompte(jeuDir, personnages)
	if err != nil {
		t.Fatalf("ChoisirCompte : %v", err)
	}
	if nom != "COMPTE-B" || dossier != filepath.Join(racine, "COMPTE-B") {
		t.Errorf("compte = %q ; attendu COMPTE-B", nom)
	}

	if _, _, err := ChoisirCompte(jeuDir, []Personnage{{Nom: "Inconnu Absent"}}); err == nil {
		t.Errorf("erreur attendue : aucun compte ne contient ce personnage")
	}
	if _, _, err := ChoisirCompte(jeuDir, nil); err == nil {
		t.Errorf("erreur attendue : liste de personnages vide")
	}
}
