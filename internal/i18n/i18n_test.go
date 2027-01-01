package i18n

import (
	"strings"
	"testing"
)

func TestTraduireFrancaisInchange(t *testing.T) {
	texte := "Dossier _forever_ du jeu introuvable. Lance le jeu une fois, ou choisis le dossier à la main."
	if got := Traduire(texte, FR); got != texte {
		t.Errorf("fr : %q", got)
	}
}

func TestTraduireAvecParametres(t *testing.T) {
	cas := []struct{ fr, voulu string }{
		{"Compte utilisé : COMPTE-A", "Account used: COMPTE-A"},
		{"Erreur 500 du serveur.", "Server error 500."},
		{"Auctionator.lua : fichier introuvable ou illisible.", "Auctionator.lua: file not found or unreadable."},
		{"CalimeHV : aucun personnage coché, rien envoyé.", "CalimeHV: no character checked, nothing sent."},
	}
	for _, c := range cas {
		if got := Traduire(c.fr, EN); got != c.voulu {
			t.Errorf("Traduire(%q) = %q ; attendu %q", c.fr, got, c.voulu)
		}
	}
}

// A message with no entry stays in French, so nothing is ever lost.
func TestTraduireInconnuReste(t *testing.T) {
	texte := "Un message qui n'est pas dans la table."
	if got := Traduire(texte, EN); got != texte {
		t.Errorf("inconnu : %q", got)
	}
}

// Every English text must have as many "{}" as its French text.
func TestNombreDeParametresIdentique(t *testing.T) {
	for _, e := range tableMsgs {
		if strings.Count(e.fr, "{}") != strings.Count(e.en, "{}") {
			t.Errorf("paramètres différents : %q / %q", e.fr, e.en)
		}
	}
}

// The message shown when the program has no settings is translated in both languages.
func TestMessageDezipper(t *testing.T) {
	fr := "Dézippe tout le dossier puis relance CalimeHV."
	if got := Traduire(fr, EN); got != "Unzip the whole folder, then restart CalimeHV." {
		t.Errorf("en : %q", got)
	}
	if got := Traduire(fr, FR); got != fr {
		t.Errorf("fr : %q", got)
	}
}

func TestLangue(t *testing.T) {
	if Langue("fr-FR") != FR || Langue("en-US") != EN || Langue("") != EN || Langue("de-DE") != EN {
		t.Errorf("Langue mal lue")
	}
}
