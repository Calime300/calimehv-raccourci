package jeu

import (
	"errors"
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

// Another version of the game next to Forever (and sorted before it) is never taken, even when it is the only one.
func TestChercherDossierSeulementForever(t *testing.T) {
	tmp := t.TempDir()
	wow := filepath.Join(tmp, "World of Warcraft")
	dossiers(t, wow, filepath.Join("_classic_", "WTF"))
	for _, choisi := range []string{tmp, wow, filepath.Join(wow, "_classic_")} {
		if trouve, err := ChercherDossier([]string{choisi}); err == nil {
			t.Errorf("%q accepté ; aucun dossier Forever ici", trouve)
		}
	}
	dossiers(t, wow, filepath.Join("_forever_", "WTF"))
	want := filepath.Join(wow, "_forever_")
	for _, choisi := range []string{tmp, wow, want} {
		if trouve, err := ChercherDossier([]string{choisi}); err != nil || trouve != want {
			t.Errorf("depuis %q : %q, %v ; attendu %q", choisi, trouve, err, want)
		}
	}
}

// jeuAvec makes a game folder whose WTF\Account holds the given account folders (invented names).
func jeuAvec(t *testing.T, comptes ...string) string {
	t.Helper()
	jeu := t.TempDir()
	dossiers(t, filepath.Join(jeu, "WTF", "Account"), comptes...)
	return jeu
}

func TestChoisirCompteUnSeulDossier(t *testing.T) {
	jeu := jeuAvec(t, "COMPTE-A", "SavedVariables")
	nom, dossier, err := ChoisirCompte(jeu, "Autre", "")
	if err != nil {
		t.Fatalf("ChoisirCompte : %v", err)
	}
	if nom != "COMPTE-A" || dossier != filepath.Join(jeu, "WTF", "Account", "COMPTE-A") {
		t.Errorf("compte = %q ; attendu COMPTE-A", nom)
	}
}

func TestChoisirCompteLaPreferenceGagne(t *testing.T) {
	jeu := jeuAvec(t, "COMPTE-A", "COMPTE-B")
	nom, _, err := ChoisirCompte(jeu, "COMPTE-A", "COMPTE-B")
	if err != nil || nom != "COMPTE-B" {
		t.Errorf("compte = %q, %v ; attendu COMPTE-B (choisi avant)", nom, err)
	}
}

func TestChoisirCompteParLeNomBattleNet(t *testing.T) {
	jeu := jeuAvec(t, "COMPTE-A", "Essai")
	nom, _, err := ChoisirCompte(jeu, "essai", "")
	if err != nil || nom != "Essai" {
		t.Errorf("compte = %q, %v ; attendu Essai (sans tenir compte de la casse)", nom, err)
	}
}

func TestChoisirCompteDemandeAuMembre(t *testing.T) {
	jeu := jeuAvec(t, "COMPTE-A", "COMPTE-B")
	_, _, err := ChoisirCompte(jeu, "Autre", "")
	var requis *ChoixCompteRequis
	if !errors.As(err, &requis) {
		t.Fatalf("erreur = %v ; attendu ChoixCompteRequis", err)
	}
	if len(requis.Noms) != 2 {
		t.Errorf("noms proposés = %v ; attendu les deux dossiers", requis.Noms)
	}
}

func TestChoisirCompteErreursDeDossier(t *testing.T) {
	var dossier *ErreurDossier
	if _, _, err := ChoisirCompte(t.TempDir(), "Essai", ""); !errors.As(err, &dossier) {
		t.Errorf("WTF\\Account absent : erreur = %v ; attendu ErreurDossier", err)
	}
	if _, _, err := ChoisirCompte(jeuAvec(t, "SavedVariables"), "Essai", ""); !errors.As(err, &dossier) {
		t.Errorf("aucun dossier de compte : erreur = %v ; attendu ErreurDossier", err)
	}
}
