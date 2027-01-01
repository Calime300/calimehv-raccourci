// Package reglages reads the program's settings, and keeps a copy in the user's config folder (on first run).
// The settings come from the file CalimeHV-reglages.json next to the program, or from the old block at the end of
// the program. The copy holds the access token: it is written with mode 0600 and never printed.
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
	"calimehv-raccourci/internal/envoi"
	"calimehv-raccourci/internal/fichier"
	"calimehv-raccourci/internal/serveur"
)

const (
	// NomFichier is the name of the settings copy in the config folder.
	NomFichier = "reglages.json"
	// NomFichierACote is the settings file next to the program, given in the zip with it.
	NomFichierACote = "CalimeHV-reglages.json"
	// DossierAppli is the name of the program's folder in the user's config folder.
	DossierAppli = "CalimeHV"
)

// ErrPasDeReglages is shown when the program has no settings at all (no file next to it, no old block, no copy).
// Usually the zip was not unzipped. Nothing is sent then.
var ErrPasDeReglages = errors.New("Dézippe tout le dossier puis relance CalimeHV.")

// errFichierACoteAbime is shown when the settings file next to the program cannot be read or checked.
var errFichierACoteAbime = errors.New("Le fichier CalimeHV-reglages.json à côté du programme est abîmé. Dézippe tout le dossier puis relance CalimeHV.")

// errCopieNonEcrite is shown when the settings copy is not in the config folder: the program is then not replaced.
var errCopieNonEcrite = errors.New("La copie des réglages n'est pas écrite. Rien n'a été remplacé.")

// Reglages holds the server address, the access token and the boxes given when the program was made.
// The server's boxes are the reference value (see envoi).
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

// Charger returns the settings. The copy in dossier is used, unless the settings the program was given (see
// lireSource) carry another server or another access key: the program was then downloaded again, and its settings
// replace the copy. The key is the same for every download of a member, so a change of server is what tells a new
// program apart. The record of the past sends goes with the old copy, so that everything is sent again. An update
// of the program carries the current settings, so it changes nothing here.
func Charger(dossier, exe string) (Reglages, error) {
	chemin := filepath.Join(dossier, NomFichier)
	var copie *Reglages
	donnees, err := os.ReadFile(chemin)
	switch {
	case err == nil:
		r, err := Valider(donnees)
		if err != nil {
			return Reglages{}, err
		}
		copie = &r
	case !errors.Is(err, fs.ErrNotExist):
		return Reglages{}, errors.New("Le fichier de réglages est illisible.")
	}

	r, js, err := lireSource(exe)
	if copie != nil && (err != nil || (r.Acces == copie.Acces && r.Serveur == copie.Serveur)) {
		return *copie, nil
	}
	if err != nil {
		return Reglages{}, err
	}
	if err := os.MkdirAll(dossier, 0o700); err != nil {
		return Reglages{}, errors.New("Impossible de créer le dossier de configuration.")
	}
	// Before the new copy: if this fails, the next launch tries again.
	if err := os.Remove(filepath.Join(dossier, envoi.NomEtat)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Reglages{}, errors.New("Impossible d'effacer la trace des anciens envois.")
	}
	if err := fichier.EcrireAtomique(chemin, append(append([]byte{}, js...), '\n'), 0o600); err != nil {
		return Reglages{}, errors.New("Impossible d'écrire la copie des réglages.")
	}
	return r, nil
}

// VerifierCopie checks that the settings copy is in dossier and is readable. The update replaces the program only
// after this check: the new program relies on the copy to keep the member's settings.
func VerifierCopie(dossier string) error {
	donnees, err := os.ReadFile(filepath.Join(dossier, NomFichier))
	if err != nil {
		return errCopieNonEcrite
	}
	if _, err := Valider(donnees); err != nil {
		return errCopieNonEcrite
	}
	return nil
}

// lireSource reads the settings the program was given. The file next to the program comes first; when there is
// none, the old block at the end of the program is read (programs made before the file existed). It returns the
// raw JSON too, to keep a copy of it.
func lireSource(exe string) (Reglages, []byte, error) {
	// On Mac the program is inside the .app bundle, so the file is looked for in the folder of the program itself.
	donnees, err := os.ReadFile(filepath.Join(filepath.Dir(exe), NomFichierACote))
	switch {
	case err == nil:
		r, err := Valider(donnees)
		if err != nil {
			return Reglages{}, nil, errFichierACoteAbime
		}
		return r, donnees, nil
	case errors.Is(err, fs.ErrNotExist):
		// No file next to the program: the old block is read below.
	default:
		return Reglages{}, nil, errFichierACoteAbime
	}
	return lireDuProgramme(exe)
}

// lireDuProgramme reads and checks the old settings block at the end of exe.
func lireDuProgramme(exe string) (Reglages, []byte, error) {
	js, err := bloc.Read(exe)
	if errors.Is(err, bloc.ErrAucunBloc) || errors.Is(err, fs.ErrNotExist) {
		return Reglages{}, nil, ErrPasDeReglages
	}
	if err != nil {
		return Reglages{}, nil, fmt.Errorf("Réglages du programme illisibles : %v", err)
	}
	r, err := Valider(js)
	return r, js, err
}
