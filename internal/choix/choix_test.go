package choix

import "testing"

// entree builds one choice for a test.
func entree(nom string, coche bool, date int64) Choix {
	return Choix{Nom: nom, Coche: coche, Date: date}
}

func TestFusionnerRegleDeLaDate(t *testing.T) {
	addon := map[string]Choix{}
	addon["Alina Exemple"] = entree("Alina Exemple", true, 100)
	addon["Bruno Test"] = entree("Bruno Test", true, 300)
	addon["Carla Essai"] = entree("Carla Essai", true, 50)
	addon["Dora Modele"] = entree("Dora Modele", true, 10)

	serveur := map[string]Choix{}
	// Server newer: unchecked wins.
	serveur["Alina Exemple"] = entree("Alina Exemple", false, 200)
	// Same date: unchecked wins.
	serveur["Bruno Test"] = entree("Bruno Test", false, 300)
	// Server newer and checked.
	serveur["Carla Essai"] = entree("Carla Essai", true, 80)
	// Only on the server.
	serveur["Erwan Test"] = entree("Erwan Test", true, 5)

	fusion := Fusionner(addon, serveur)

	attendu := map[string]Choix{}
	attendu["Alina Exemple"] = entree("Alina Exemple", false, 200)
	attendu["Bruno Test"] = entree("Bruno Test", false, 300)
	attendu["Carla Essai"] = entree("Carla Essai", true, 80)
	attendu["Dora Modele"] = entree("Dora Modele", true, 10)
	attendu["Erwan Test"] = entree("Erwan Test", true, 5)

	if len(fusion) != len(attendu) {
		t.Fatalf("%d entrées ; attendu %d", len(fusion), len(attendu))
	}
	for cle, voulu := range attendu {
		if got := fusion[cle]; got != voulu {
			t.Errorf("%s = %+v ; attendu %+v", cle, got, voulu)
		}
	}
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
