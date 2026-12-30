// Package jeu finds the game folder and the game account folder that holds the member's characters.
// It only reads folders: nothing is written in WTF.
package jeu

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// CheminsParDefaut returns the usual folders where the game is installed.
func CheminsParDefaut() []string {
	return []string{
		os.Getenv("ProgramFiles(x86)"),
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramW6432"),
		`C:\`,
		`D:\`,
	}
}

// NomDossierForever is the only game folder accepted: World of Warcraft also holds other versions of the game
// (_classic_, _retail_...), which have their own WTF and must never be read or written.
const NomDossierForever = "_forever_"

// ChercherDossier looks for the game folder (_forever_, holding WTF) in the given folders.
// It checks each folder, the World of Warcraft folder inside it, and the folders inside that one.
func ChercherDossier(racines []string) (string, error) {
	for _, racine := range racines {
		if racine == "" {
			continue
		}
		for _, candidat := range candidats(racine) {
			if estDossierJeu(candidat) {
				return candidat, nil
			}
		}
	}
	return "", errors.New("Dossier _forever_ du jeu introuvable. Lance le jeu une fois, ou choisis le dossier à la main.")
}

func candidats(racine string) []string {
	res := []string{racine}
	if strings.EqualFold(filepath.Base(racine), "World of Warcraft") {
		for _, enfant := range dossiersEnfants(racine) {
			res = append(res, filepath.Join(racine, enfant))
		}
	}
	for _, nom := range dossiersEnfants(racine) {
		if strings.EqualFold(nom, "World of Warcraft") {
			chemin := filepath.Join(racine, nom)
			for _, enfant := range dossiersEnfants(chemin) {
				res = append(res, filepath.Join(chemin, enfant))
			}
		}
	}
	return res
}

func estDossierJeu(dossier string) bool {
	if !strings.EqualFold(filepath.Base(dossier), NomDossierForever) {
		return false
	}
	info, err := os.Stat(filepath.Join(dossier, "WTF"))
	return err == nil && info.IsDir()
}

// dossiersEnfants returns the names of the folders directly inside dossier (sorted). Nil when unreadable.
func dossiersEnfants(dossier string) []string {
	entrees, err := os.ReadDir(dossier)
	if err != nil {
		return nil
	}
	var noms []string
	for _, e := range entrees {
		if e.IsDir() {
			noms = append(noms, e.Name())
		}
	}
	return noms
}

// ErreurDossier is a problem with the game folder itself (WTF or WTF\Account missing or unreadable).
// Only this one is reported as "the program could not read the game folder".
type ErreurDossier struct{ Message string }

func (e *ErreurDossier) Error() string { return e.Message }

// ChoixCompteRequis is returned when several account folders exist and none of the rules picks one: the member
// must choose one in the window. Noms lists the folder names (never their content).
type ChoixCompteRequis struct{ Noms []string }

func (e *ChoixCompteRequis) Error() string {
	return "Plusieurs dossiers de compte : choisis le tien dans la liste."
}

// ChoisirCompte picks the account folder (WTF/Account/<name>, SavedVariables aside). Rules, in order:
//  1. only one folder: it is used;
//  2. the one the member chose before (prefere, from the preferences);
//  3. the one whose name is the BattleTag without its #1234 part (nomBnet), without case;
//  4. otherwise *ChoixCompteRequis lists the names, and the member picks one.
//
// Only the names of the folders are read here: no file of an account is opened before it is chosen.
func ChoisirCompte(dossierJeu, nomBnet, prefere string) (string, string, error) {
	racine := filepath.Join(dossierJeu, "WTF", "Account")
	if info, err := os.Stat(racine); err != nil || !info.IsDir() {
		return "", "", &ErreurDossier{"Dossier WTF\\Account introuvable dans le dossier du jeu."}
	}
	var comptes []string
	for _, nom := range dossiersEnfants(racine) {
		if !strings.EqualFold(nom, "SavedVariables") {
			comptes = append(comptes, nom)
		}
	}
	if len(comptes) == 0 {
		return "", "", &ErreurDossier{"Aucun dossier de compte dans WTF\\Account."}
	}
	if len(comptes) == 1 {
		return comptes[0], filepath.Join(racine, comptes[0]), nil
	}
	if prefere != "" {
		for _, nom := range comptes {
			if nom == prefere {
				return nom, filepath.Join(racine, nom), nil
			}
		}
	}
	if nomBnet != "" {
		for _, nom := range comptes {
			if strings.EqualFold(nom, nomBnet) {
				return nom, filepath.Join(racine, nom), nil
			}
		}
	}
	return "", "", &ChoixCompteRequis{Noms: comptes}
}

// DossierCompte is the folder of one account name inside WTF\Account.
func DossierCompte(dossierJeu, nom string) string {
	return filepath.Join(dossierJeu, "WTF", "Account", nom)
}

// DossierAddon is the only folder of the game that the program writes into: the addon's own folder.
func DossierAddon(dossierJeu string) string {
	return filepath.Join(dossierJeu, "Interface", "AddOns", "CalimeHV")
}

// DossierSavedVariables is the SavedVariables folder of an account folder.
func DossierSavedVariables(dossierCompte string) string {
	return filepath.Join(dossierCompte, "SavedVariables")
}
