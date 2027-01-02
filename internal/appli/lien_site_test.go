package appli

import (
	"os"
	"path/filepath"
	"testing"
)

// LienSite: the address of the settings copy when it is valid, "" when there are no valid settings.
func TestLienSiteVientDesReglages(t *testing.T) {
	// Invented address; the program never holds one of its own.
	config := faireConfig(t, "https://serveur.exemple.fr/")
	s := Nouveau(faireExe(t), config, "fr-FR")
	if got := s.LienSite(); got != "https://serveur.exemple.fr" {
		t.Errorf("adresse attendue sans la barre finale, reçu %q", got)
	}
	if !s.Etat().SiteDisponible {
		t.Errorf("le site doit être disponible avec des réglages valides")
	}

	// No settings copy in the config folder: no link, and the button stays hidden.
	vide := Nouveau(faireExe(t), t.TempDir(), "fr-FR")
	if got := vide.LienSite(); got != "" {
		t.Errorf("sans réglages, aucun lien attendu, reçu %q", got)
	}
	if vide.Etat().SiteDisponible {
		t.Errorf("sans réglages, le site ne doit pas être disponible")
	}

	// An address that is not allowed (plain http on a public name) gives no link.
	mauvais := faireConfig(t, "http://serveur.exemple.fr")
	if got := Nouveau(faireExe(t), mauvais, "fr-FR").LienSite(); got != "" {
		t.Errorf("adresse http publique refusée, aucun lien attendu, reçu %q", got)
	}
	// The copy was only read: nothing was written in the config folder.
	if _, err := os.Stat(filepath.Join(config, "reglages.json")); err != nil {
		t.Errorf("la copie des réglages doit rester : %v", err)
	}
}
