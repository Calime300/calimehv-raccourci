// Command ajoute-bloc copies the program and appends a settings block at its end (for tests and the demo).
// Usage: ajoute-bloc <programme entree> <programme sortie> <reglages.json>
package main

import (
	"fmt"
	"os"

	"calimehv-raccourci/internal/bloc"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: ajoute-bloc <programme entree> <programme sortie> <reglages.json>")
		os.Exit(2)
	}
	js, err := os.ReadFile(os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, "réglages illisibles")
		os.Exit(1)
	}
	if err := bloc.Append(os.Args[1], os.Args[2], js); err != nil {
		fmt.Fprintln(os.Stderr, "bloc non ajouté :", err)
		os.Exit(1)
	}
	fmt.Println("bloc ajouté :", os.Args[2])
}
