package appli

import (
	"calimehv-raccourci/internal/demarrage"
)

// ReglageDemarrage is the "start with the computer" choice as the window needs it. The real one reads and writes
// the Windows registry (see internal/demarrage). Tests replace it, so they never touch a real registry.
type ReglageDemarrage interface {
	Disponible() bool
	Actif() (bool, error)
	Activer(exe string) error
	Desactiver() error
}

// registreSysteme is the real choice, kept in the registry of this PC.
type registreSysteme struct{}

func (registreSysteme) Disponible() bool         { return demarrage.Disponible() }
func (registreSysteme) Actif() (bool, error)     { return demarrage.Actif() }
func (registreSysteme) Activer(exe string) error { return demarrage.Activer(exe) }
func (registreSysteme) Desactiver() error        { return demarrage.Desactiver() }

// registreDemarrage is the choice a new Service uses. A test file may replace it before the tests run.
var registreDemarrage ReglageDemarrage = registreSysteme{}

// reglageDemarrage returns the choice the service uses. Caller holds s.mu, or the service is not shared yet.
func (s *Service) reglageDemarrage() ReglageDemarrage {
	if s.demarrage == nil {
		return registreDemarrage
	}
	return s.demarrage
}

// RafraichirDemarrage runs once at start. When the choice is already on, it writes the path of the program now,
// so a program that was moved or downloaded again is the one started at logon. When the choice is off, nothing
// is written. It returns an error only when the registry could not be read or written.
func (s *Service) RafraichirDemarrage() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.reglageDemarrage()
	if !r.Disponible() {
		return nil
	}
	actif, err := r.Actif()
	if err != nil {
		return err
	}
	if !actif {
		return nil
	}
	return r.Activer(s.exe)
}

// ChangerDemarrage turns the start with the computer on or off. It writes only the registry value of this program.
// Nothing is sent and nothing is written in the game folder.
func (s *Service) ChangerDemarrage(actif bool) Etat {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.reglageDemarrage()
	if !r.Disponible() {
		s.message = "Le lancement au démarrage n'est pas disponible sur ce système."
		s.erreur = true
		return s.etatLocked()
	}
	var err error
	if actif {
		err = r.Activer(s.exe)
	} else {
		err = r.Desactiver()
	}
	if err != nil {
		s.message = "Impossible de changer le lancement au démarrage de l'ordinateur."
		s.erreur = true
	}
	return s.etatLocked()
}
