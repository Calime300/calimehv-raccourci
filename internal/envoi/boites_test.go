package envoi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"calimehv-raccourci/internal/choix"
	"calimehv-raccourci/internal/lua"
	"calimehv-raccourci/internal/serveur"
)

// The newest choice of each box wins: the game's or the server's. On the same date, unchecked wins.
func TestBoitesVusLaPlusRecenteGagne(t *testing.T) {
	cas := []struct {
		nom          string
		serveurCoche bool
		serveurDate  int64
		jeuCoche     bool
		jeuDate      int64 // 0 means the game has no entry for the box
		attendu      bool
	}{
		{"le jeu est plus récent", true, 100, false, 200, false},
		{"le serveur est plus récent", true, 200, false, 100, true},
		{"même date, décochée gagne (serveur coché)", true, 200, false, 200, false},
		{"même date, les deux cochés", true, 200, true, 200, true},
		{"pas de choix dans le jeu", false, 100, false, 0, false},
		{"jamais choisi sur le serveur", false, 0, true, 300, true},
	}
	for _, c := range cas {
		rep := serveur.Reglages{Boites: serveur.Boites{Stock: c.serveurCoche},
			BoitesDates: map[string]int64{"stock": c.serveurDate}}
		jeu := map[string]choix.Choix{}
		if c.jeuDate != 0 {
			jeu["stock"] = choix.Choix{Coche: c.jeuCoche, Date: c.jeuDate}
		}
		if got := BoitesVus(rep, jeu).Stock; got != c.attendu {
			t.Errorf("%s : case = %v ; attendu %v", c.nom, got, c.attendu)
		}
	}
}

// Only the game's boxes that are newer than the server's are sent, with their date.
func TestBoitesAEnvoyerSeulementLesPlusRecentes(t *testing.T) {
	rep := serveur.Reglages{
		Boites:      serveur.Boites{Stock: false, Ventes: true, Or: true},
		BoitesDates: map[string]int64{"stock": 100, "ventes": 300, "or": 400},
	}
	jeu := map[string]choix.Choix{
		"stock":  {Coche: true, Date: 200},  // newer: sent
		"ventes": {Coche: true, Date: 50},   // older: not sent
		"or":     {Coche: false, Date: 400}, // same date, unchecked: sent (the server keeps unchecked)
	}
	got := boitesAEnvoyer(rep, jeu)
	if len(got) != 2 {
		t.Fatalf("cases envoyées = %+v ; attendu stock et or", got)
	}
	if b := got["stock"]; !b.Coche || b.Date != 200 {
		t.Errorf("stock = %+v", b)
	}
	if b := got["or"]; b.Coche || b.Date != 400 {
		t.Errorf("or = %+v", b)
	}
	if _, ok := got["ventes"]; ok {
		t.Errorf("une case plus ancienne a été envoyée")
	}
}

// "or" is a Lua keyword: Choix.lua must write it as ["or"], and read back the same.
func TestChoixLuaEcritLaCleOr(t *testing.T) {
	jeuDir := faireJeu(t)
	boites := serveurBoites(serveur.Reglages{
		Boites:      serveur.Boites{Or: true},
		BoitesDates: map[string]int64{"or": 1767000500},
	})
	if _, err := ecrireChoix(jeuDir, map[string]choix.Choix{}, boites); err != nil {
		t.Fatalf("ecrireChoix : %v", err)
	}
	texte, err := os.ReadFile(filepath.Join(jeuDir, "Interface", "AddOns", "CalimeHV", "Choix.lua"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(texte), `["or"] = {`) {
		t.Errorf("clé « or » mal écrite : %s", texte)
	}
	valeurs, err := lua.Lire(texte)
	if err != nil {
		t.Fatalf("Choix.lua illisible : %v", err)
	}
	or := valeurs["CalimeHVChoixProgramme"].(*lua.Table).Sous("boites").Sous("or")
	if !or.Booleen("coche") {
		t.Errorf("« or » relu : coché attendu")
	}
	if d, _ := or.Entier("date"); d != 1767000500 {
		t.Errorf("« or » relu : date = %d", d)
	}
}
