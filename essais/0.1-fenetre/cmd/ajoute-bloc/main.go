// Command ajoute-bloc adds a settings block to a built executable.
//
// Usage:
//
//	ajoute-bloc -entree <exe> -reglages <fichier.json> [-sortie <exe>]
//
// Without -sortie the executable is changed in place. An old block is replaced.
package main

import (
	"flag"
	"fmt"
	"os"

	"calimehv-essai/internal/bloc"
)

func main() {
	entree := flag.String("entree", "", "executable to read (required)")
	reglages := flag.String("reglages", "", "JSON settings file (required)")
	sortie := flag.String("sortie", "", "output executable (default: same as -entree)")
	flag.Parse()

	if *entree == "" || *reglages == "" {
		fmt.Fprintln(os.Stderr, "usage: ajoute-bloc -entree <exe> -reglages <fichier.json> [-sortie <exe>]")
		os.Exit(2)
	}
	if *sortie == "" {
		*sortie = *entree
	}

	js, err := os.ReadFile(*reglages)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erreur de lecture des réglages:", err)
		os.Exit(1)
	}
	if err := bloc.Append(*entree, *sortie, js); err != nil {
		fmt.Fprintln(os.Stderr, "erreur:", err)
		os.Exit(1)
	}
	fmt.Println("bloc de réglages ajouté à", *sortie)
}
