package lua

import (
	"bytes"
	"testing"
)

// exempleLua is invented data: escapes, raw UTF-8, long strings, numbers, booleans, nil and nested tables.
const exempleLua = `-- commentaire
--[[ commentaire
sur plusieurs lignes ]]
CalimeHVDB = {
	["format"] = 1,
	["texte"] = "Élodie \195\169 \"guillemets\" \\ \n fin",
	["brut"] = 'Été',
	["longue"] = [[ligne un
ligne deux]],
	["negatif"] = -12,
	["decimal"] = 2.5,
	["hexa"] = 0x1F,
	["vrai"] = true,
	["faux"] = false,
	["vide"] = nil,
	["liste"] = { 10, 20, nil, 40 },
	["imbrique"] = { ["a"] = { ["b"] = "c" } },
}
`

func TestLireDonnees(t *testing.T) {
	valeurs, err := Lire([]byte(exempleLua))
	if err != nil {
		t.Fatalf("Lire : %v", err)
	}
	db, ok := valeurs["CalimeHVDB"].(*Table)
	if !ok {
		t.Fatalf("CalimeHVDB absent ou pas une table")
	}
	if f, ok := db.Entier("format"); !ok || f != 1 {
		t.Errorf("format = %v, %v ; attendu 1", f, ok)
	}
	if got, want := db.Texte("texte"), "Élodie é \"guillemets\" \\ \n fin"; got != want {
		t.Errorf("texte = %q ; attendu %q", got, want)
	}
	if got := db.Texte("brut"); got != "Été" {
		t.Errorf("brut = %q", got)
	}
	if got := db.Texte("longue"); got != "ligne un\nligne deux" {
		t.Errorf("longue = %q", got)
	}
	if v, ok := db.Entier("negatif"); !ok || v != -12 {
		t.Errorf("negatif = %v, %v", v, ok)
	}
	if v, ok := db.Get("decimal").(float64); !ok || v != 2.5 {
		t.Errorf("decimal = %v", db.Get("decimal"))
	}
	if v, ok := db.Entier("hexa"); !ok || v != 31 {
		t.Errorf("hexa = %v, %v", v, ok)
	}
	if !db.Booleen("vrai") || db.Booleen("faux") {
		t.Errorf("booléens faux")
	}
	if db.Get("vide") != nil {
		t.Errorf("vide devrait être absent")
	}
	liste := db.Sous("liste")
	if v, _ := liste.Entier(int64(1)); v != 10 {
		t.Errorf("liste[1] = %v", v)
	}
	if _, ok := liste.Entier(int64(3)); ok {
		t.Errorf("liste[3] devrait être absent (nil)")
	}
	if v, _ := liste.Entier(int64(4)); v != 40 {
		t.Errorf("liste[4] = %v, attendu 40 (Lua compte aussi les nil)", v)
	}
	if got := db.Sous("imbrique").Sous("a").Texte("b"); got != "c" {
		t.Errorf("imbrique.a.b = %q", got)
	}
}

func TestRefuseDuCode(t *testing.T) {
	for _, texte := range []string{
		"CalimeHVDB = {}\nprint(\"x\")",
		"CalimeHVDB = {}\nos.exit()",
		"CalimeHVDB = { [\"a\"] = 1 ",
		"CalimeHVDB = \"non terminée",
		"CalimeHVDB = { [\"a\"] = function() end }",
	} {
		if _, err := Lire([]byte(texte)); err == nil {
			t.Errorf("Lire accepte à tort : %q", texte)
		}
	}
}

func TestAllerRetour(t *testing.T) {
	valeurs, err := Lire([]byte(exempleLua))
	if err != nil {
		t.Fatal(err)
	}
	premier, err := Ecrire("CalimeHVDB", valeurs["CalimeHVDB"])
	if err != nil {
		t.Fatalf("Ecrire : %v", err)
	}
	relu, err := Lire(premier)
	if err != nil {
		t.Fatalf("relecture : %v", err)
	}
	second, err := Ecrire("CalimeHVDB", relu["CalimeHVDB"])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(premier, second) {
		t.Errorf("l'écriture n'est pas stable :\n%s\n---\n%s", premier, second)
	}
}

func TestEcritLesCaracteresSpeciaux(t *testing.T) {
	table := NouvelleTable()
	table.Set("ctrl", "a\x01b\"c\\d\ne")
	texte, err := Ecrire("X", table)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(texte, []byte(`\001`)) {
		t.Errorf("le caractère de contrôle doit être écrit en \\001 : %s", texte)
	}
	relu, err := Lire(texte)
	if err != nil {
		t.Fatal(err)
	}
	if got := relu["X"].(*Table).Texte("ctrl"); got != "a\x01b\"c\\d\ne" {
		t.Errorf("relu = %q", got)
	}
}

func TestCopieEstIndependante(t *testing.T) {
	src := NouvelleTable()
	sous := NouvelleTable()
	sous.Set("v", "1")
	src.Set("s", sous)
	copie := Copie(src).(*Table)
	sous.Set("v", "2")
	if copie.Sous("s").Texte("v") != "1" {
		t.Errorf("la copie a suivi la source")
	}
}
