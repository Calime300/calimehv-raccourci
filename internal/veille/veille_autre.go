//go:build !windows

package veille

import (
	"errors"
)

// errIndisponible is returned by Lancer on systems without the choice.
var errIndisponible = errors.New("ouverture avec WoW indisponible sur ce système")

// Existe is always false here: there is no watch and no window to look for.
func Existe(nom string) bool {
	return false
}

// Lancer always fails here: the choice is not shown on this system.
func Lancer(exe string, args ...string) error {
	return errIndisponible
}

// Assurer does nothing here.
func Assurer(exe string) {}

// TenirFenetre does nothing here.
func TenirFenetre() {}

// ExecuterVeille does nothing here: the watch runs on Windows only. It returns at once.
func ExecuterVeille(exe string, dossierJeu func() string) {}

// WowOuvert is always false here: WoW is not looked for on this system.
func WowOuvert(dossierJeu string) bool {
	return false
}
