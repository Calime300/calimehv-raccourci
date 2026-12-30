// Package miseajour updates the program itself and the CalimeHV addon.
//
// Nothing is replaced before the downloaded file has the sha256 and the size the server announced. The addon zip
// is checked name by name before the first byte is written. The only folder of the game that is written is
// Interface/AddOns/CalimeHV. The functions here do nothing on their own: the window calls them after a click.
package miseajour

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"calimehv-raccourci/internal/bloc"
	"calimehv-raccourci/internal/fichier"
	"calimehv-raccourci/internal/jeu"
	"calimehv-raccourci/internal/serveur"
)

const (
	// TailleMaxProgramme is the largest program accepted from the server (100 MB).
	TailleMaxProgramme = 100 * 1024 * 1024
	// TailleMaxAddon is the largest addon zip accepted from the server (10 MB).
	TailleMaxAddon = 10 * 1024 * 1024
	// TailleMaxAddonDecompresse is the largest total size of the addon files once unzipped (20 MB).
	TailleMaxAddonDecompresse = 20 * 1024 * 1024
	// TailleMaxFichierAddon is the largest single addon file (5 MB).
	TailleMaxFichierAddon = 5 * 1024 * 1024
	// NombreMaxFichiers is the largest number of files in the addon zip.
	NombreMaxFichiers = 300

	// NomDossierAddon is the only folder of the addon: the zip must hold this folder and nothing else.
	NomDossierAddon = "CalimeHV"
	// NomFichierVersionAddon keeps the version of the installed addon, in the program's config folder.
	NomFichierVersionAddon = "addon.json"

	suffixeAncien  = ".ancien"
	suffixeNouveau = ".nouveau"
	suffixeTmp     = ".chvtmp"
)

// renommer renames a file. Tests replace it to make a step fail.
var renommer = os.Rename

// PlusRecente reports whether the server's version is newer than the current one. Versions made of numbers
// separated by dots are compared number by number. When one of them is not made of numbers, any difference counts.
func PlusRecente(serveurVersion, actuelle string) bool {
	if serveurVersion == "" || serveurVersion == actuelle {
		return false
	}
	a, okA := versionNombres(serveurVersion)
	b, okB := versionNombres(actuelle)
	if !okA || !okB {
		return true
	}
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int64
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func versionNombres(v string) ([]int64, bool) {
	var res []int64
	for _, morceau := range strings.Split(v, ".") {
		n, err := strconv.ParseInt(morceau, 10, 64)
		if err != nil || n < 0 {
			return nil, false
		}
		res = append(res, n)
	}
	return res, true
}

// VerifierPublication checks the downloaded bytes against the server's sha256 and size.
func VerifierPublication(donnees []byte, p serveur.Publication) error {
	if int64(len(donnees)) != p.Taille {
		return errors.New("Fichier reçu de taille différente de celle annoncée par le serveur. Rien n'a été remplacé.")
	}
	somme := sha256.Sum256(donnees)
	if hex.EncodeToString(somme[:]) != strings.ToLower(p.Sha256) {
		return errors.New("Fichier reçu différent de celui annoncé par le serveur (empreinte). Rien n'a été remplacé.")
	}
	return nil
}

// PreparerProgramme writes the new program next to the running one (exe + ".nouveau"), with the settings block
// given at its end. The running program is not touched. It returns the path of the new file.
func PreparerProgramme(exe string, nouveau, reglages []byte) (string, error) {
	chemin := exe + suffixeNouveau
	if err := os.WriteFile(chemin, nouveau, 0o755); err != nil {
		return "", errors.New("Le nouveau programme ne peut pas être écrit à côté de l'ancien.")
	}
	if err := bloc.Append(chemin, chemin, reglages); err != nil {
		_ = os.Remove(chemin)
		return "", errors.New("Le réglage du nouveau programme ne peut pas être ajouté.")
	}
	// Read the block back: it must be the member's settings, and the program part must be the downloaded one.
	js, err := bloc.Read(chemin)
	if err != nil || !bytes.Equal(js, reglages) {
		_ = os.Remove(chemin)
		return "", errors.New("Le nouveau programme n'a pas gardé les réglages. Rien n'a été remplacé.")
	}
	return chemin, nil
}

// RemplacerProgramme puts the prepared program (nouveau) in place of the running one (exe).
// Windows lets a running file be renamed but not overwritten, so the old file is renamed first, then the new one
// takes its name. If the new file cannot be put in place, the old one is renamed back. The old file is removed by
// NettoyerAncien at the next start.
func RemplacerProgramme(exe, nouveau string) error {
	ancien := exe + suffixeAncien
	_ = os.Remove(ancien)
	if err := renommer(exe, ancien); err != nil {
		_ = os.Remove(nouveau)
		return errors.New("Le programme actuel ne peut pas être mis de côté. Rien n'a été remplacé.")
	}
	if err := renommer(nouveau, exe); err != nil {
		_ = os.Remove(nouveau)
		if errRetour := renommer(ancien, exe); errRetour != nil {
			return errors.New("L'ancien programme n'a pas pu être remis en place. Renomme le fichier « " +
				filepath.Base(ancien) + " » en « " + filepath.Base(exe) + " ».")
		}
		return errors.New("Le nouveau programme n'a pas pu être mis en place. L'ancien est gardé.")
	}
	return nil
}

// NettoyerAncien removes the old program left by RemplacerProgramme. It is called at each start: a running
// program cannot be removed, so this does nothing until the old one has closed. Errors are ignored.
func NettoyerAncien(exe string) {
	_ = os.Remove(exe + suffixeAncien)
}

// Fichier is one file of the addon: its path inside the CalimeHV folder (with "/") and its bytes.
type Fichier struct {
	Chemin  string
	Donnees []byte
}

// LireAddon checks the addon zip and returns its files. Nothing is written. The zip is refused when:
// a name is absolute, holds "..", a drive letter, a backslash or a control character; a link or a special file is
// in it; a file is outside the CalimeHV folder; the CalimeHV.toc file is missing; a file is repeated; or the
// size or number of files is over the limits.
func LireAddon(zipDonnees []byte) ([]Fichier, error) {
	r, err := zip.NewReader(bytes.NewReader(zipDonnees), int64(len(zipDonnees)))
	if err != nil {
		return nil, errors.New("Addon : fichier zip illisible. Rien n'a été installé.")
	}
	if len(r.File) > NombreMaxFichiers {
		return nil, errors.New("Addon : trop de fichiers dans le zip. Rien n'a été installé.")
	}
	vus := map[string]bool{}
	var fichiers []Fichier
	var total int64
	for _, f := range r.File {
		chemin, dossier, err := cheminAddon(f)
		if err != nil {
			return nil, err
		}
		if dossier {
			continue
		}
		if vus[chemin] {
			return nil, errors.New("Addon : un fichier est présent deux fois. Rien n'a été installé.")
		}
		vus[chemin] = true
		if f.UncompressedSize64 > TailleMaxFichierAddon {
			return nil, errors.New("Addon : un fichier est trop gros. Rien n'a été installé.")
		}
		total += int64(f.UncompressedSize64)
		if total > TailleMaxAddonDecompresse {
			return nil, errors.New("Addon : trop gros une fois dézippé. Rien n'a été installé.")
		}
		donnees, err := lireEntree(f)
		if err != nil {
			return nil, err
		}
		fichiers = append(fichiers, Fichier{Chemin: chemin, Donnees: donnees})
	}
	if !vus[NomDossierAddon+".toc"] {
		return nil, errors.New("Addon : le fichier CalimeHV.toc manque. Rien n'a été installé.")
	}
	return fichiers, nil
}

// cheminAddon checks one zip entry. It returns its path inside the CalimeHV folder and whether it is a folder.
func cheminAddon(f *zip.File) (string, bool, error) {
	nom := f.Name
	refus := errors.New("Addon : chemin refusé dans le zip. Rien n'a été installé.")
	if strings.ContainsAny(nom, "\\:\x00") || strings.HasPrefix(nom, "/") {
		return "", false, refus
	}
	mode := f.Mode()
	if mode&(fs.ModeSymlink|fs.ModeDevice|fs.ModeNamedPipe|fs.ModeSocket|fs.ModeIrregular) != 0 {
		return "", false, errors.New("Addon : lien ou fichier spécial refusé dans le zip. Rien n'a été installé.")
	}
	dossier := strings.HasSuffix(nom, "/")
	morceaux := strings.Split(strings.TrimSuffix(nom, "/"), "/")
	for _, m := range morceaux {
		if m == "" || m == "." || m == ".." {
			return "", false, refus
		}
	}
	if morceaux[0] != NomDossierAddon {
		return "", false, errors.New("Addon : seul le dossier CalimeHV est permis dans le zip. Rien n'a été installé.")
	}
	if len(morceaux) == 1 {
		if dossier {
			return "", true, nil
		}
		return "", false, errors.New("Addon : un fichier est en dehors du dossier CalimeHV. Rien n'a été installé.")
	}
	return strings.Join(morceaux[1:], "/"), dossier, nil
}

// lireEntree reads one zip entry, at most TailleMaxFichierAddon bytes (the declared size is not trusted).
func lireEntree(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, errors.New("Addon : fichier du zip illisible. Rien n'a été installé.")
	}
	defer rc.Close()
	donnees, err := io.ReadAll(io.LimitReader(rc, TailleMaxFichierAddon+1))
	if err != nil {
		return nil, errors.New("Addon : fichier du zip illisible. Rien n'a été installé.")
	}
	if len(donnees) > TailleMaxFichierAddon {
		return nil, errors.New("Addon : un fichier est trop gros. Rien n'a été installé.")
	}
	return donnees, nil
}

// InstallerAddon writes the checked files into dossierJeu/Interface/AddOns/CalimeHV. Choix.lua is kept when it
// already exists (it holds the members' choices). The folder Interface/AddOns must exist already. Each file is
// written to a temporary file first, then renamed. When a step fails, the files already written are put back as
// they were, and the new ones are removed.
func InstallerAddon(dossierJeu string, fichiers []Fichier) error {
	addOns := filepath.Join(dossierJeu, "Interface", "AddOns")
	if info, err := os.Stat(addOns); err != nil || !info.IsDir() {
		return errors.New("Dossier Interface\\AddOns introuvable dans le dossier du jeu. Rien n'a été installé.")
	}
	dossier := jeu.DossierAddon(dossierJeu)
	if err := os.MkdirAll(dossier, 0o755); err != nil {
		return errors.New("Dossier de l'addon CalimeHV impossible à créer.")
	}

	type trace struct {
		chemin   string
		ancien   []byte
		existait bool
	}
	var faits []trace
	retour := func() {
		for i := len(faits) - 1; i >= 0; i-- {
			t := faits[i]
			if t.existait {
				_ = os.WriteFile(t.chemin, t.ancien, 0o644)
			} else {
				_ = os.Remove(t.chemin)
			}
		}
	}

	for _, f := range fichiers {
		cible := filepath.Join(dossier, filepath.FromSlash(f.Chemin))
		if rel, err := filepath.Rel(dossier, cible); err != nil || strings.HasPrefix(rel, "..") {
			retour()
			return errors.New("Addon : chemin refusé. Rien n'a été installé.")
		}
		if f.Chemin == "Choix.lua" {
			if _, err := os.Stat(cible); err == nil {
				continue // keep the members' choices
			}
		}
		if err := os.MkdirAll(filepath.Dir(cible), 0o755); err != nil {
			retour()
			return errors.New("Dossier de l'addon impossible à créer. L'ancienne version est gardée.")
		}
		ancien, err := os.ReadFile(cible)
		existait := err == nil
		tmp := cible + suffixeTmp
		if err := os.WriteFile(tmp, f.Donnees, 0o644); err != nil {
			_ = os.Remove(tmp)
			retour()
			return errors.New("Fichier de l'addon impossible à écrire. L'ancienne version est gardée.")
		}
		if err := renommer(tmp, cible); err != nil {
			_ = os.Remove(tmp)
			retour()
			return errors.New("Fichier de l'addon impossible à remplacer. L'ancienne version est gardée.")
		}
		faits = append(faits, trace{chemin: cible, ancien: ancien, existait: existait})
	}
	return nil
}

// VersionAddonInstallee reads the version of the installed addon, as the program recorded it ("" when unknown).
func VersionAddonInstallee(config string) string {
	donnees, err := os.ReadFile(filepath.Join(config, NomFichierVersionAddon))
	if err != nil {
		return ""
	}
	var v struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(donnees, &v) != nil {
		return ""
	}
	return v.Version
}

// EcrireVersionAddon records the version of the addon just installed.
func EcrireVersionAddon(config, version, sha string) error {
	donnees, err := json.MarshalIndent(map[string]string{"version": version, "sha256": sha}, "", "  ")
	if err != nil {
		return fmt.Errorf("version de l'addon : %w", err)
	}
	return fichier.EcrireAtomique(filepath.Join(config, NomFichierVersionAddon), append(donnees, '\n'), 0o600)
}
