// Test program: a small Wails window that shows the system and the settings block
// found at the end of its own executable.
package main

import (
	"embed"
	"io/fs"
	"log"
	"os"

	"calimehv-essai/internal/bloc"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// frontendFiles holds the static page in frontend/dist (plain HTML and JS, no npm).
//
//go:embed frontend/dist
var frontendFiles embed.FS

func main() {
	// Headless mode: write the settings block to a file and exit, without a window.
	// Usage: calimehv-essai.exe --lire-bloc <fichier de sortie>
	if len(os.Args) > 1 && os.Args[1] == "--lire-bloc" {
		if len(os.Args) != 3 {
			os.Exit(2)
		}
		os.Exit(lireBlocSansFenetre(os.Args[2]))
	}

	page, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}

	app := NewApp()
	err = wails.Run(&options.App{
		Title:  "CalimeHV (essai)",
		Width:  720,
		Height: 520,
		AssetServer: &assetserver.Options{
			Assets: page,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// lireBlocSansFenetre writes the settings JSON (or an error line) to outfile.
// It returns the exit code: 0 when the block was written, 1 otherwise.
func lireBlocSansFenetre(outfile string) int {
	exe, err := os.Executable()
	if err != nil {
		return ecrireSortie(outfile, "ERREUR: chemin de l'exécutable introuvable", 1)
	}
	js, err := bloc.Read(exe)
	if err != nil {
		return ecrireSortie(outfile, "ERREUR: "+err.Error(), 1)
	}
	return ecrireSortie(outfile, string(js), 0)
}

// ecrireSortie writes text to outfile and returns code, or 1 if the write fails.
func ecrireSortie(outfile string, texte string, code int) int {
	if err := os.WriteFile(outfile, []byte(texte), 0o644); err != nil {
		return 1
	}
	return code
}
