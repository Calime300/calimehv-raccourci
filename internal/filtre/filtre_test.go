package filtre

import (
	"strings"
	"testing"

	"calimehv-raccourci/internal/lua"
	"calimehv-raccourci/internal/serveur"
)

// donneesTest is invented data: two characters, with a choice and a local-only part.
const donneesTest = `CalimeHVDB = {
	["format"] = 1,
	["personnages"] = {
		["Alina Exemple"] = {
			["identite"] = { ["date"] = 1, ["contenu"] = { ["nom"] = "Alina Exemple" } },
			["talents"] = { ["date"] = 1767000000, ["contenu"] = { { ["groupe"] = 1, ["actif"] = true, ["points"] = { { ["x"] = 1020, ["points"] = 4 } } } } },
			["or"] = { ["date"] = 1, ["contenu"] = { ["cuivre"] = 5 } },
			["ventes"] = { ["date"] = 1, ["contenu"] = {} },
			["courrier"] = { ["date"] = 1, ["contenu"] = {} },
		},
		["Bruno Test"] = {
			["identite"] = { ["date"] = 1, ["contenu"] = { ["nom"] = "Bruno Test" } },
			["talents"] = { ["date"] = 1767000000, ["contenu"] = { { ["groupe"] = 1, ["actif"] = true, ["points"] = { { ["x"] = 1020, ["points"] = 4 } } } } },
			["or"] = { ["date"] = 1, ["contenu"] = { ["cuivre"] = 9 } },
		},
	},
	["choix"] = { ["Alina Exemple"] = { ["coche"] = true, ["date"] = 1 } },
}
`

func TestFiltrerGardeSeulementLeCoche(t *testing.T) {
	valeurs, err := lua.Lire([]byte(donneesTest))
	if err != nil {
		t.Fatal(err)
	}
	db := valeurs["CalimeHVDB"].(*lua.Table)

	coches := map[string]bool{"Alina Exemple": true}
	sortie := Filtrer(db, coches, serveur.Boites{Or: true})

	texte, err := lua.Ecrire("CalimeHVDB", sortie)
	if err != nil {
		t.Fatal(err)
	}
	s := string(texte)
	if strings.Contains(s, "Bruno Test") {
		t.Errorf("un personnage non coché est passé")
	}
	if strings.Contains(s, "choix") || strings.Contains(s, "courrier") || strings.Contains(s, "ventes") {
		t.Errorf("une partie non autorisée est passée : %s", s)
	}
	if !strings.Contains(s, `["identite"]`) || !strings.Contains(s, `["or"]`) {
		t.Errorf("identite ou or manquant : %s", s)
	}
	if sortie.Sous("personnages").Sous("Alina Exemple") == nil {
		t.Errorf("Alina Exemple absent")
	}
	if n := strings.Count(s, `["talents"]`); n != 1 {
		t.Errorf("talents présent %d fois ; attendu 1 (Alina seulement) : %s", n, s)
	}
}

// talents is always sent for a checked character, even with every box unchecked (it depends on no box).
func TestFiltrerGardeLesTalentsSansAucuneCase(t *testing.T) {
	valeurs, err := lua.Lire([]byte(donneesTest))
	if err != nil {
		t.Fatal(err)
	}
	db := valeurs["CalimeHVDB"].(*lua.Table)

	sortie := Filtrer(db, map[string]bool{"Alina Exemple": true}, serveur.Boites{})
	perso := sortie.Sous("personnages").Sous("Alina Exemple")
	if perso == nil {
		t.Fatal("Alina Exemple absent")
	}
	if perso.Get("talents") == nil {
		t.Errorf("talents absent pour un personnage coché, cases toutes décochées")
	}
	if perso.Get("identite") == nil {
		t.Errorf("identite absente pour un personnage coché")
	}
	if perso.Get("or") != nil {
		t.Errorf("or sorti alors que la case Or est décochée")
	}
}

// talents is not sent for a character that is not checked.
func TestFiltrerSansTalentsPourUnNonCoche(t *testing.T) {
	valeurs, err := lua.Lire([]byte(donneesTest))
	if err != nil {
		t.Fatal(err)
	}
	db := valeurs["CalimeHVDB"].(*lua.Table)

	sortie := Filtrer(db, map[string]bool{}, serveur.Boites{Stock: true, Ventes: true, Or: true, Metiers: true})
	if sortie.Sous("personnages").Len() != 0 {
		t.Errorf("un personnage non coché est passé")
	}
	texte, err := lua.Ecrire("CalimeHVDB", sortie)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(texte), "talents") {
		t.Errorf("talents sorti pour un personnage non coché : %s", texte)
	}
}

func TestPartiesDesCases(t *testing.T) {
	got := Parties(serveur.Boites{Stock: true, Metiers: true})
	attendu := "sacs banque metiers recettes horsListe recharges"
	if strings.Join(got, " ") != attendu {
		t.Errorf("Parties = %q ; attendu %q", strings.Join(got, " "), attendu)
	}
}

// The game's "boites" entries never leave the PC: the filtered table has only format and characters.
func TestFiltrerNeGardePasLesCasesDuJeu(t *testing.T) {
	valeurs, err := lua.Lire([]byte(`CalimeHVDB = { ["format"] = 1, ["personnages"] = {}, ` +
		`["boites"] = { ["stock"] = { ["coche"] = true, ["date"] = 5 } } }`))
	if err != nil {
		t.Fatal(err)
	}
	sortie := Filtrer(valeurs["CalimeHVDB"].(*lua.Table), map[string]bool{}, serveur.Boites{Stock: true})
	if sortie.Get("boites") != nil {
		t.Errorf("les cases du jeu sont sorties avec le fichier filtré")
	}
}
