package demarrage

import (
	"path/filepath"
	"testing"
)

// The value starts the program in watch mode, with its path in quotes.
func TestValeurRegistre(t *testing.T) {
	exe := filepath.Join("C:", "Programmes", "CalimeHV", "CalimeHV.exe")
	voulu := `"` + exe + `" --veille`
	if got := ValeurRegistre(exe); got != voulu {
		t.Errorf("ValeurRegistre = %q ; attendu %q", got, voulu)
	}
}
