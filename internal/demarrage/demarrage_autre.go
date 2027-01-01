//go:build !windows

// Package demarrage turns the "start with the computer" choice on or off. Only Windows has it for now: on other
// systems the choice is not shown and cannot be set.
package demarrage

import "errors"

// errIndisponible is returned by Activer and Desactiver on systems without the choice.
var errIndisponible = errors.New("lancement au démarrage indisponible sur ce système")

// Disponible tells whether the choice can be used on this system. Here it cannot.
func Disponible() bool {
	return false
}

// Actif is always off here.
func Actif() (bool, error) {
	return false, nil
}

// Activer always fails here.
func Activer(exe string) error {
	return errIndisponible
}

// Desactiver always fails here.
func Desactiver() error {
	return errIndisponible
}
