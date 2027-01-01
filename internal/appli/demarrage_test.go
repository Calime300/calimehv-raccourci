package appli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// fauxDemarrage replaces the registry choice in tests: nothing real is read or written.
type fauxDemarrage struct {
	disponible    bool
	actif         bool
	exe           string // path written by the last Activer
	activations   int
	errActiver    error
	errDesactiver error
}

func (f *fauxDemarrage) Disponible() bool { return f.disponible }

func (f *fauxDemarrage) Actif() (bool, error) { return f.actif, nil }

func (f *fauxDemarrage) Activer(exe string) error {
	f.activations++
	if f.errActiver != nil {
		return f.errActiver
	}
	f.actif = true
	f.exe = exe
	return nil
}

func (f *fauxDemarrage) Desactiver() error {
	if f.errDesactiver != nil {
		return f.errDesactiver
	}
	f.actif = false
	return nil
}

// TestMain makes every test of this package use the fake choice, also the services made by Nouveau.
func TestMain(m *testing.M) {
	registreDemarrage = &fauxDemarrage{disponible: true}
	os.Exit(m.Run())
}

// serviceDemarrage makes a service with the given fake choice and a program path in a temporary folder.
func serviceDemarrage(t *testing.T, f *fauxDemarrage) (*Service, string) {
	t.Helper()
	config := t.TempDir()
	exe := filepath.Join(config, "programme.exe")
	s := Nouveau(exe, config, "fr-FR")
	s.demarrage = f
	return s, exe
}

// Off by default: a new PC with no choice shows the box unticked.
func TestDemarrageDesactiveParDefaut(t *testing.T) {
	f := &fauxDemarrage{disponible: true}
	s, _ := serviceDemarrage(t, f)
	e := s.Etat()
	if !e.DemarrageDisponible {
		t.Fatal("la case n'est pas disponible sur un système qui la permet")
	}
	if e.Demarrage {
		t.Error("le lancement au démarrage est coché par défaut")
	}
	if f.activations != 0 {
		t.Errorf("le registre a été écrit sans clic : %d fois", f.activations)
	}
}

// A click on the box writes the value with the program path; the state shows it ticked.
func TestDemarrageActiver(t *testing.T) {
	f := &fauxDemarrage{disponible: true}
	s, exe := serviceDemarrage(t, f)
	e := s.ChangerDemarrage(true)
	if !e.Demarrage {
		t.Fatal("la case n'est pas cochée après l'activation")
	}
	if f.exe != exe {
		t.Errorf("chemin écrit = %q ; attendu %q", f.exe, exe)
	}
	if e.Erreur {
		t.Error("erreur signalée après une activation réussie")
	}
}

// A click off removes the value; the state shows it unticked.
func TestDemarrageDesactiver(t *testing.T) {
	f := &fauxDemarrage{disponible: true, actif: true}
	s, _ := serviceDemarrage(t, f)
	if e := s.ChangerDemarrage(false); e.Demarrage {
		t.Fatal("la case est restée cochée après la désactivation")
	}
	if f.actif {
		t.Error("la valeur du registre est restée")
	}
}

// A failed write is shown as an error, and the box stays unticked.
func TestDemarrageErreur(t *testing.T) {
	f := &fauxDemarrage{disponible: true, errActiver: errors.New("refusé")}
	s, _ := serviceDemarrage(t, f)
	e := s.ChangerDemarrage(true)
	if !e.Erreur {
		t.Fatal("l'échec du registre n'est pas signalé")
	}
	if e.Demarrage {
		t.Error("la case est cochée malgré l'échec")
	}
	if e.Message != "Impossible de changer le lancement au démarrage de l'ordinateur." {
		t.Errorf("message = %q", e.Message)
	}

	f2 := &fauxDemarrage{disponible: true, actif: true, errDesactiver: errors.New("refusé")}
	s2, _ := serviceDemarrage(t, f2)
	if e2 := s2.ChangerDemarrage(false); !e2.Erreur {
		t.Error("l'échec de la désactivation n'est pas signalé")
	}
}

// On a system without the choice, the card is hidden and a click is refused with a message.
func TestDemarrageIndisponible(t *testing.T) {
	f := &fauxDemarrage{disponible: false}
	s, _ := serviceDemarrage(t, f)
	e := s.Etat()
	if e.DemarrageDisponible || e.Demarrage {
		t.Errorf("état = %+v ; attendu indisponible et éteint", e)
	}
	e = s.ChangerDemarrage(true)
	if !e.Erreur || f.activations != 0 {
		t.Errorf("activation refusée attendue : erreur=%v activations=%d", e.Erreur, f.activations)
	}
}

// At start, a choice already on is written again with the current program path (moved or downloaded again).
func TestDemarrageRafraichitLeChemin(t *testing.T) {
	f := &fauxDemarrage{disponible: true, actif: true, exe: `C:\ancien\programme.exe`}
	s, exe := serviceDemarrage(t, f)
	if err := s.RafraichirDemarrage(); err != nil {
		t.Fatal(err)
	}
	if f.exe != exe {
		t.Errorf("chemin après démarrage = %q ; attendu %q", f.exe, exe)
	}
}

// At start, a choice that is off is left alone: nothing is written.
func TestDemarrageEteintNeEcritRien(t *testing.T) {
	f := &fauxDemarrage{disponible: true}
	s, _ := serviceDemarrage(t, f)
	if err := s.RafraichirDemarrage(); err != nil {
		t.Fatal(err)
	}
	if f.activations != 0 || f.actif {
		t.Errorf("écriture au démarrage alors que la case est éteinte : %d", f.activations)
	}
}
