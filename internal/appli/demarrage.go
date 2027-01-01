package appli

import (
	"calimehv-raccourci/internal/demarrage"
	"calimehv-raccourci/internal/veille"
)

// ReglageDemarrage is the "open and close with WoW" choice as the window needs it. The real one reads and writes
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

// demarrerVeille starts the watch (CalimeHV.exe --veille) when it does not run yet. A test file may replace it.
var demarrerVeille = veille.Assurer

// reglageDemarrage returns the choice the service uses. Caller holds s.mu, or the service is not shared yet.
func (s *Service) reglageDemarrage() ReglageDemarrage {
	if s.demarrage == nil {
		return registreDemarrage
	}
	return s.demarrage
}

// RafraichirDemarrage runs once at start. When the choice is on, it writes the value of the program now (so a
// program that was moved, downloaded again or is an older version is the one started with WoW), and starts the
// watch when it does not run. When the choice is off, nothing is written. It returns an error only when the
// registry could not be read or written.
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
	if err := r.Activer(s.exe); err != nil {
		return err
	}
	demarrerVeille(s.exe)
	return nil
}

// ChangerWow turns the "open and close with WoW" choice on or off. It writes only the registry value of this
// program, and starts the watch at once when the choice is turned on. Nothing is sent and nothing is written in the
// game folder.
func (s *Service) ChangerWow(actif bool) Etat {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.reglageDemarrage()
	if !r.Disponible() {
		s.message = "L'ouverture avec WoW n'est pas disponible sur ce système."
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
		s.message = "Impossible de changer l'ouverture avec WoW."
		s.erreur = true
		return s.etatLocked()
	}
	if actif {
		demarrerVeille(s.exe)
	}
	return s.etatLocked()
}

// WowCoche tells whether the choice is on, read from the registry now. The window uses it to decide whether to
// close when WoW closes.
func (s *Service) WowCoche() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.reglageDemarrage()
	if !r.Disponible() {
		return false
	}
	actif, err := r.Actif()
	return err == nil && actif
}
