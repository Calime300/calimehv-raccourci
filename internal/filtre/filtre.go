// Package filtre builds the filtered CalimeHVDB table that is sent to the server: only the checked characters and
// only the parts of the checked boxes. Nothing else of the game file leaves the PC.
package filtre

import (
	"calimehv-raccourci/internal/lua"
	"calimehv-raccourci/internal/serveur"
)

// partiesToujours are sent for every checked character, whatever the boxes: they depend on no box.
var partiesToujours = []string{"identite", "talents"}

// partiesParCase gives the saved parts of each box.
var partiesParCase = []struct {
	cochee func(serveur.Boites) bool
	parts  []string
}{
	{func(b serveur.Boites) bool { return b.Stock }, []string{"sacs", "banque"}},
	{func(b serveur.Boites) bool { return b.Ventes }, []string{"ventes"}},
	{func(b serveur.Boites) bool { return b.Or }, []string{"or"}},
	{func(b serveur.Boites) bool { return b.Metiers }, []string{"metiers", "recettes", "horsListe", "recharges"}},
}

// Parties returns the names of the saved parts allowed by the checked boxes (partiesToujours not included).
func Parties(boites serveur.Boites) []string {
	var res []string
	for _, p := range partiesParCase {
		if p.cochee(boites) {
			res = append(res, p.parts...)
		}
	}
	return res
}

// Filtrer returns a new CalimeHVDB table with format 1 and the checked characters only.
// Each character keeps its identite and talents, and the parts of the checked boxes. The data is copied, never changed.
func Filtrer(db *lua.Table, coches map[string]bool, boites serveur.Boites) *lua.Table {
	sortie := lua.NouvelleTable()
	sortie.Set("format", int64(1))
	persos := lua.NouvelleTable()
	sortie.Set("personnages", persos)

	source := db.Sous("personnages")
	parties := Parties(boites)
	for _, cle := range source.Cles() {
		nom, ok := cle.(string)
		if !ok || !coches[nom] {
			continue
		}
		perso := source.Sous(cle)
		if perso == nil {
			continue
		}
		nouveau := lua.NouvelleTable()
		for _, partie := range partiesToujours {
			if valeur := perso.Get(partie); valeur != nil {
				nouveau.Set(partie, lua.Copie(valeur))
			}
		}
		for _, partie := range parties {
			if valeur := perso.Get(partie); valeur != nil {
				nouveau.Set(partie, lua.Copie(valeur))
			}
		}
		persos.Set(nom, nouveau)
	}
	return sortie
}
