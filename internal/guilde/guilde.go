// Package guilde turns the guild recipes sent by the server into the file Guilde.lua of the CalimeHV addon.
//
// The server's text is never run: every string is written as a quoted Lua string, with the quote, the backslash
// and every control byte escaped. Ids must be whole numbers, else the whole answer is refused. The only file
// written is Guilde.lua in Interface/AddOns/CalimeHV, and only when the addon is already installed.
package guilde

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"calimehv-raccourci/internal/fichier"
	"calimehv-raccourci/internal/jeu"
	"calimehv-raccourci/internal/serveur"
)

// NomFichier is the Lua file written in the addon folder.
const NomFichier = "Guilde.lua"

// formatAttendu is the only format of the server's answer this program reads.
const formatAttendu = 1

// Donnees is the guild recipes, ready to write.
type Donnees struct {
	Date    int64 // generatedAt of the server, 0 when unknown
	Metiers []Metier
}

// Metier is one profession: its crafters and its recipes.
type Metier struct {
	Nom      string
	Artisans []Artisan
	Recettes []Recette
}

// Artisan is one crafter. Niveau is nil when the server does not know it.
type Artisan struct {
	Nom    string
	Niveau *int64
}

// Recette is one recipe known by at least one crafter. Objet and Niveau are nil when unknown.
type Recette struct {
	Sort   int64
	Objet  *int64
	Nom    string
	Niveau *int64
	Qui    []string
}

// Answer of GET /api/livraison/guilde. Only the fields the file needs are read; the others are ignored.
type reponse struct {
	Format      int          `json:"format"`
	GeneratedAt *int64       `json:"generatedAt"`
	Professions []metierBrut `json:"professions"`
}

type metierBrut struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Crafters []artisanBrut `json:"crafters"`
	Recipes  []recetteBrut `json:"recipes"`
}

type artisanBrut struct {
	Name  string `json:"name"`
	Level *int64 `json:"level"`
}

type recetteBrut struct {
	Spell string   `json:"spell"`
	Item  *string  `json:"item"`
	Name  string   `json:"name"`
	Skill *int64   `json:"skill"`
	Who   []string `json:"who"`
}

// entier accepts only a text made of digits that fits in an int64 (ids of the game).
var entier = regexp.MustCompile(`^[0-9]{1,18}$`)

func idEntier(texte, quoi string) (int64, error) {
	if !entier.MatchString(texte) {
		return 0, fmt.Errorf("Recettes de guilde refusées : %s n'est pas un nombre entier.", quoi)
	}
	n, err := strconv.ParseInt(texte, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("Recettes de guilde refusées : %s n'est pas un nombre entier.", quoi)
	}
	return n, nil
}

// Lire reads the server's answer and checks it. Nothing is written. It refuses any format but 1, and any id
// that is not a whole number. Every recipe is kept: one that nobody knows has an empty list of names.
func Lire(donnees []byte) (Donnees, error) {
	var r reponse
	if err := json.Unmarshal(donnees, &r); err != nil {
		return Donnees{}, errors.New("Réponse inattendue du serveur (recettes de guilde).")
	}
	if r.Format != formatAttendu {
		return Donnees{}, errors.New("Format des recettes de guilde inconnu : le programme doit être mis à jour.")
	}
	var d Donnees
	if r.GeneratedAt != nil {
		d.Date = *r.GeneratedAt
	}
	for _, m := range r.Professions {
		if _, err := idEntier(m.ID, "un identifiant de métier"); err != nil {
			return Donnees{}, err
		}
		metier := Metier{Nom: m.Name}
		for _, a := range m.Crafters {
			metier.Artisans = append(metier.Artisans, Artisan{Nom: a.Name, Niveau: a.Level})
		}
		for _, rb := range m.Recipes {
			sort, err := idEntier(rb.Spell, "un identifiant de sort")
			if err != nil {
				return Donnees{}, err
			}
			rec := Recette{Sort: sort, Nom: rb.Name, Niveau: rb.Skill}
			if rb.Item != nil && *rb.Item != "" {
				objet, err := idEntier(*rb.Item, "un identifiant d'objet")
				if err != nil {
					return Donnees{}, err
				}
				rec.Objet = &objet
			}
			for _, qui := range rb.Who {
				if qui != "" {
					rec.Qui = append(rec.Qui, qui)
				}
			}
			metier.Recettes = append(metier.Recettes, rec)
		}
		d.Metiers = append(d.Metiers, metier)
	}
	return d, nil
}

// ChaineLua writes a text as a Lua quoted string. The quote, the backslash and every control byte (below 32,
// and 127) are written as a decimal escape of three digits, so the text can never end the string.
func ChaineLua(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&b, "\\%03d", c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// Lua writes the content of Guilde.lua, in the format the addon reads.
func Lua(d Donnees) []byte {
	var b strings.Builder
	b.WriteString("-- Data by CalimeHV. Do not edit.\n")
	b.WriteString("local _, ns = ...\n")
	b.WriteString("ns.guilde = {\n")
	fmt.Fprintf(&b, " format = %d, date = %d,\n", formatAttendu, d.Date)
	b.WriteString(" metiers = {\n")
	for _, m := range d.Metiers {
		b.WriteString("  { nom = " + ChaineLua(m.Nom) + ", artisans = {")
		for i, a := range m.Artisans {
			if i == 0 {
				b.WriteString(" ")
			} else {
				b.WriteString(", ")
			}
			b.WriteString("{ nom = " + ChaineLua(a.Nom))
			if a.Niveau != nil {
				fmt.Fprintf(&b, ", niveau = %d", *a.Niveau)
			}
			b.WriteString(" }")
		}
		if len(m.Artisans) > 0 {
			b.WriteString(" ")
		}
		b.WriteString("},\n")
		b.WriteString("    recettes = {")
		for i, r := range m.Recettes {
			if i == 0 {
				b.WriteString("\n     ")
			} else {
				b.WriteString(",\n     ")
			}
			fmt.Fprintf(&b, " { sort = %d", r.Sort)
			if r.Objet != nil {
				fmt.Fprintf(&b, ", objet = %d", *r.Objet)
			}
			b.WriteString(", nom = " + ChaineLua(r.Nom))
			if r.Niveau != nil {
				fmt.Fprintf(&b, ", niveau = %d", *r.Niveau)
			}
			b.WriteString(", qui = {")
			for j, q := range r.Qui {
				if j == 0 {
					b.WriteString(" ")
				} else {
					b.WriteString(", ")
				}
				b.WriteString(ChaineLua(q))
			}
			if len(r.Qui) > 0 {
				b.WriteString(" ")
			}
			b.WriteString("} }")
		}
		if len(m.Recettes) > 0 {
			b.WriteString("\n    ")
		}
		b.WriteString("} },\n")
	}
	b.WriteString(" },\n")
	b.WriteString("}\n")
	return []byte(b.String())
}

// VerifierAddon returns an error (in French) when the addon CalimeHV is not installed in the game folder.
// Nothing is written.
func VerifierAddon(dossierJeu string) error {
	addOns := filepath.Join(dossierJeu, "Interface", "AddOns")
	if info, err := os.Stat(addOns); err != nil || !info.IsDir() {
		return errors.New("Dossier Interface\\AddOns introuvable dans le dossier du jeu. Rien n'a été écrit.")
	}
	info, err := os.Stat(jeu.DossierAddon(dossierJeu))
	if err != nil || !info.IsDir() {
		return errors.New("L'addon CalimeHV n'est pas installé dans le jeu. Installe-le d'abord avec « Installer l'addon », puis refais ce clic.")
	}
	return nil
}

// Ecrire writes contenu as Guilde.lua in the addon folder, through a temporary file. The addon must be installed.
// An existing Guilde.lua that is not a plain file is never replaced.
func Ecrire(dossierJeu string, contenu []byte) error {
	if err := VerifierAddon(dossierJeu); err != nil {
		return err
	}
	cible := filepath.Join(jeu.DossierAddon(dossierJeu), NomFichier)
	if info, err := os.Lstat(cible); err == nil && !info.Mode().IsRegular() {
		return errors.New("Guilde.lua existe mais n'est pas un fichier ordinaire. Rien n'a été écrit.")
	}
	if err := fichier.EcrireAtomique(cible, contenu, 0o644); err != nil {
		_ = os.Remove(cible + ".tmp")
		return errors.New("Fichier Guilde.lua impossible à écrire. L'ancienne version est gardée.")
	}
	return nil
}

// Mettre downloads the guild recipes, checks them and writes Guilde.lua. The addon is checked first, so nothing is
// downloaded when it is not installed. The caller runs it after a click only.
func Mettre(c *serveur.Client, dossierJeu string) error {
	if err := VerifierAddon(dossierJeu); err != nil {
		return err
	}
	brut, err := c.RecettesGuilde()
	if err != nil {
		return err
	}
	d, err := Lire(brut)
	if err != nil {
		return err
	}
	return Ecrire(dossierJeu, Lua(d))
}
