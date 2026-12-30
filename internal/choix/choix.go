// Package choix holds the character choices of the server and the key of each character.
package choix

import (
	"sort"

	"calimehv-raccourci/internal/serveur"
)

// Choix is the choice made for one character, with the date of the last change in seconds.
type Choix struct {
	Royaume string
	Nom     string
	Coche   bool
	Date    int64
}

// Cle is the key of a character: "realm-name", or the name alone when the realm is empty.
// It is the same key as in the addon (clePersonnage).
func Cle(royaume, nom string) string {
	if royaume == "" {
		return nom
	}
	return royaume + "-" + nom
}

// AEnvoyer returns the characters of the merged choices that the server does not have yet, or has with another
// choice or date. A character whose name is unknown is not sent. The list is sorted by key.
func AEnvoyer(fusion map[string]Choix, dejaServeur map[string]Choix) []serveur.Personnage {
	cles := make([]string, 0, len(fusion))
	for cle := range fusion {
		cles = append(cles, cle)
	}
	sort.Strings(cles)
	var liste []serveur.Personnage
	for _, cle := range cles {
		f := fusion[cle]
		if f.Nom == "" {
			continue
		}
		if s, ok := dejaServeur[cle]; ok && s.Coche == f.Coche && s.Date == f.Date {
			continue
		}
		liste = append(liste, serveur.Personnage{Royaume: f.Royaume, Nom: f.Nom, Coche: f.Coche, Date: f.Date})
	}
	return liste
}
