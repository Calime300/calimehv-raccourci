// Package choix merges the characters' choices of the addon and of the server.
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

// completer copies the names from the other side when the chosen side has none.
func completer(v *Choix, autre Choix) {
	if v.Nom == "" {
		v.Nom = autre.Nom
	}
	if v.Royaume == "" {
		v.Royaume = autre.Royaume
	}
}

// Fusionner merges the two sides. A choice on one side only is kept as it is.
// When both sides have it, the newest date wins. On the same date, unchecked wins.
func Fusionner(addon, serveur map[string]Choix) map[string]Choix {
	res := make(map[string]Choix, len(addon)+len(serveur))
	for cle, a := range addon {
		s, dansServeur := serveur[cle]
		if !dansServeur {
			res[cle] = a
			continue
		}
		var v, autre Choix
		switch {
		case s.Date > a.Date:
			v, autre = s, a
		case a.Date > s.Date:
			v, autre = a, s
		default:
			v, autre = a, s
			v.Coche = a.Coche && s.Coche
		}
		completer(&v, autre)
		res[cle] = v
	}
	for cle, s := range serveur {
		if _, dansAddon := addon[cle]; !dansAddon {
			res[cle] = s
		}
	}
	return res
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
