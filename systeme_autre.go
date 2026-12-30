//go:build !windows

package main

import "os"

// langueSysteme returns the language from the environment (LANG), used on systems other than Windows.
func langueSysteme() string {
	return os.Getenv("LANG")
}
