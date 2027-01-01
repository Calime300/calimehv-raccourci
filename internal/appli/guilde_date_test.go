package appli

import (
	"path/filepath"
	"testing"
)

// The date of the last guild recipes update is "never" at first, then kept after a restart of the program.
func TestDateRecettesGuildeGardee(t *testing.T) {
	config := t.TempDir()
	exe := filepath.Join(config, "programme.exe")

	s := Nouveau(exe, config, "fr-FR")
	if d := s.Etat().Guilde.Dernier; d != 0 {
		t.Fatalf("date avant tout clic = %d ; attendu 0", d)
	}
	s.mu.Lock()
	s.noterGuildeLocked(1700000000)
	s.mu.Unlock()

	if d := Nouveau(exe, config, "fr-FR").Etat().Guilde.Dernier; d != 1700000000 {
		t.Errorf("date après redémarrage = %d ; attendu 1700000000", d)
	}
}
