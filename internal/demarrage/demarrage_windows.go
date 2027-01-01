//go:build windows

// Package demarrage turns the "open and close with WoW" choice on or off. The choice is the value "CalimeHV" in the
// Run key of the current user (no administrator right needed). Nothing else is saved on this PC: the registry is
// the only record, so the window reads it each time it is shown.
package demarrage

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// cleRun is the key Windows reads at each logon of the current user.
const cleRun = `Software\Microsoft\Windows\CurrentVersion\Run`

// nomValeur is the name of our value in that key.
const nomValeur = "CalimeHV"

// Disponible tells whether the choice can be used on this system. Here it always can.
func Disponible() bool {
	return true
}

// Actif tells whether the value is in the Run key (an older value without --veille counts too).
// A missing key or value means off, without an error.
func Actif() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, cleRun, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer k.Close()
	_, _, err = k.GetStringValue(nomValeur)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Activer writes the value: the path of the program in quotes, then --veille (see ValeurRegistre). Calling it again
// rewrites the value, so a moved, downloaded-again or older program is the one started at logon.
func Activer(exe string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, cleRun, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(nomValeur, ValeurRegistre(exe))
}

// Desactiver removes the value. A value that is already missing is not an error.
func Desactiver() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, cleRun, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer k.Close()
	err = k.DeleteValue(nomValeur)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}
