// Package reglages reads the settings block at the end of the program, and keeps a copy in the user's
// config folder (on first run). The copy holds the access token: it is written with mode 0600 and never printed.
package reglages

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"calimehv-raccourci/internal/bloc"
	"calimehv-raccourci/internal/fichier"
	"calimehv-raccourci/internal/serveur"
)

const (
	// NomFichier is the name of the settings copy in the config folder.
	NomFichier = "reglages.json"
	// DossierAppli is the name of the program's folder in the user's config folder.
	DossierAppli = "CalimeHV"
)

// Reglages is the settings block: the server address, the access token and the boxes given when the
// program was made. The server's boxes are the reference value (see envoi).
type Reglages struct {
	Format  int            `json:"format"`
	Serveur string         `json:"serveur"`
	Acces   string         `json:"acces"`
	Boites  serveur.Boites `json:"boites"`
}

// DossierConfigParDefaut returns the program's folder in the user's config folder.
func DossierConfigParDefaut() (string, error) {
	racine, err := os.UserConfigDir()
	if err != nil {
		return "", errors.New("Dossier de configuration de l'utilisateur introuvable.")
	}
	return filepath.Join(racine, DossierAppli), nil
}

// Valider reads the settings JSON and checks it. Nothing is printed.
func Valider(js []byte) (Reglages, error) {
	var r Reglages
	if err := json.Unmarshal(js, &r); err != nil {
		return Reglages{}, errors.New("Réglages : le JSON n'est pas valide.")
	}
	if r.Format != 1 {
		return Reglages{}, errors.New("Réglages : format inconnu (seul le format 1 existe).")
	}
	if _, err := serveur.VerifierAdresse(r.Serveur); err != nil {
		return Reglages{}, err
	}
	if strings.TrimSpace(r.Acces) == "" {
		return Reglages{}, errors.New("Réglages : accès absent.")
	}
	return r, nil
}

// Charger returns the settings. The copy in dossier is used when it exists. On first run the block at the end
// of exe is copied to dossier (mode 0600) and used.
func Charger(dossier, exe string) (Reglages, error) {
	chemin := filepath.Join(dossier, NomFichier)
	donnees, err := os.ReadFile(chemin)
	if err == nil {
		return Valider(donnees)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return Reglages{}, errors.New("Le fichier de réglages est illisible.")
	}

	js, err := bloc.Read(exe)
	if errors.Is(err, bloc.ErrAucunBloc) {
		return Reglages{}, errors.New("Ce programme n'a pas de réglages. Demande un programme préparé au responsable.")
	}
	if err != nil {
		return Reglages{}, fmt.Errorf("Réglages du programme illisibles : %v", err)
	}
	r, err := Valider(js)
	if err != nil {
		return Reglages{}, err
	}
	if err := os.MkdirAll(dossier, 0o700); err != nil {
		return Reglages{}, errors.New("Impossible de créer le dossier de configuration.")
	}
	if err := fichier.EcrireAtomique(chemin, append(append([]byte{}, js...), '\n'), 0o600); err != nil {
		return Reglages{}, errors.New("Impossible d'écrire la copie des réglages.")
	}
	return r, nil
}
