package choix

import "testing"

// entree builds one choice for a test.
func entree(nom string, coche bool, date int64) Choix {
	return Choix{Nom: nom, Coche: coche, Date: date}
}

func TestCle(t *testing.T) {
	if Cle("", "Alina Exemple") != "Alina Exemple" {
		t.Errorf("royaume vide : la clé doit être le nom seul")
	}
	if Cle("Royaume-Test", "Alina") != "Royaume-Test-Alina" {
		t.Errorf("royaume non vide : mauvaise clé")
	}
}

func TestAEnvoyer(t *testing.T) {
	serveur := map[string]Choix{}
	serveur["Alina Exemple"] = entree("Alina Exemple", true, 100)

	fusion := map[string]Choix{}
	// Same as the server: not sent.
	fusion["Alina Exemple"] = entree("Alina Exemple", true, 100)
	// New: sent.
	fusion["Bruno Test"] = entree("Bruno Test", true, 200)
	// No name known: not sent.
	fusion["Carla Essai"] = Choix{Coche: true, Date: 300}

	liste := AEnvoyer(fusion, serveur)
	if len(liste) != 1 || liste[0].Nom != "Bruno Test" || !liste[0].Coche || liste[0].Date != 200 {
		t.Errorf("AEnvoyer = %+v ; attendu seulement Bruno Test", liste)
	}
}
