// Package jeu finds the game folder and the game account folder that holds the member's characters.
// It only reads folders: nothing is written in WTF.
package jeu

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Personnage is a character of the member's account, as the server gives it.
type Personnage struct {
	Royaume string
	Nom     string
}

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

// ChercherDossier looks for the game folder (the one that holds WTF) in the given folders.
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
	return "", errors.New("Dossier du jeu introuvable. Le programme ne sait pas le trouver tout seul.")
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

// ChoisirCompte finds the account folder (WTF/Account/<account>) that holds the most of the given characters.
// It returns the account name and its folder. If two accounts hold the same number, the one whose
// CalimeHV.lua is the newest wins.
func ChoisirCompte(dossierJeu string, personnages []Personnage) (string, string, error) {
	if len(personnages) == 0 {
		return "", "", errors.New("Le serveur ne connaît aucun personnage de ce membre : " +
			"reconnecte-toi sur le site, puis relance le programme.")
	}
	racine := filepath.Join(dossierJeu, "WTF", "Account")
	if info, err := os.Stat(racine); err != nil || !info.IsDir() {
		return "", "", errors.New("Dossier WTF\\Account introuvable dans le dossier du jeu.")
	}

	meilleur := 0
	var egalite []string
	for _, nom := range dossiersEnfants(racine) {
		if strings.EqualFold(nom, "SavedVariables") {
			continue
		}
		n := nombrePersonnages(filepath.Join(racine, nom), personnages)
		switch {
		case n > meilleur:
			meilleur = n
			egalite = []string{nom}
		case n == meilleur && n > 0:
			egalite = append(egalite, nom)
		}
	}
	if meilleur == 0 {
		return "", "", errors.New("Aucun compte de jeu ne contient les personnages de ce membre.")
	}

	choisi := egalite[0]
	if len(egalite) > 1 {
		var plusRecent time.Time
		for _, nom := range egalite {
			info, err := os.Stat(filepath.Join(racine, nom, "SavedVariables", "CalimeHV.lua"))
			if err == nil && info.ModTime().After(plusRecent) {
				plusRecent = info.ModTime()
				choisi = nom
			}
		}
	}
	return choisi, filepath.Join(racine, choisi), nil
}

// nombrePersonnages counts the characters that have a folder in the account folder.
func nombrePersonnages(dossierCompte string, personnages []Personnage) int {
	n := 0
	for _, p := range personnages {
		if trouvePersonnage(dossierCompte, p) {
			n++
		}
	}
	return n
}

// trouvePersonnage looks for the character's folder one or two levels inside the account folder.
// The folder may be named "Name" or "First-Last" (a space in the name becomes a dash).
func trouvePersonnage(dossierCompte string, p Personnage) bool {
	noms := []string{p.Nom, strings.ReplaceAll(p.Nom, " ", "-")}
	correspond := func(nom string) bool {
		for _, n := range noms {
			if n != "" && strings.EqualFold(nom, n) {
				return true
			}
		}
		return false
	}
	for _, niveau1 := range dossiersEnfants(dossierCompte) {
		if correspond(niveau1) {
			return true
		}
		for _, niveau2 := range dossiersEnfants(filepath.Join(dossierCompte, niveau1)) {
			if correspond(niveau2) {
				return true
			}
		}
	}
	return false
}

// DossierAddon is the only folder of the game that the program writes into: the addon's own folder.
func DossierAddon(dossierJeu string) string {
	return filepath.Join(dossierJeu, "Interface", "AddOns", "CalimeHV")
}

// DossierSavedVariables is the SavedVariables folder of an account folder.
func DossierSavedVariables(dossierCompte string) string {
	return filepath.Join(dossierCompte, "SavedVariables")
}
