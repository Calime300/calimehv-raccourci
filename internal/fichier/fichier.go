// Package fichier reads and writes local files safely.
package fichier

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// EcrireAtomique writes donnees to chemin through a temporary file, so an interrupted write keeps the old file.
func EcrireAtomique(chemin string, donnees []byte, mode fs.FileMode) error {
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, donnees, mode); err != nil {
		return err
	}
	if err := os.Rename(tmp, chemin); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// LireStable reads a whole file. It refuses a file bigger than limite bytes, and a file whose size or time
// changed while it was read (the game may be writing it). It returns the content and the file time in seconds.
func LireStable(chemin string, limite int64) ([]byte, int64, error) {
	nom := filepath.Base(chemin)
	avant, err := os.Stat(chemin)
	if err != nil || !avant.Mode().IsRegular() {
		return nil, 0, fmt.Errorf("%s : fichier introuvable ou illisible.", nom)
	}
	if avant.Size() > limite {
		return nil, 0, fmt.Errorf("%s : fichier trop gros.", nom)
	}
	f, err := os.Open(chemin)
	if err != nil {
		return nil, 0, fmt.Errorf("%s : fichier introuvable ou illisible.", nom)
	}
	defer f.Close()
	donnees, err := io.ReadAll(io.LimitReader(f, limite+1))
	if err != nil {
		return nil, 0, fmt.Errorf("%s : lecture impossible.", nom)
	}
	apres, err := os.Stat(chemin)
	if err != nil || apres.Size() != avant.Size() || !apres.ModTime().Equal(avant.ModTime()) ||
		int64(len(donnees)) != avant.Size() {
		return nil, 0, fmt.Errorf("%s : le fichier a changé pendant la lecture (le jeu écrit peut-être dedans). "+
			"Réessaie dans un instant.", nom)
	}
	return donnees, avant.ModTime().Unix(), nil
}
