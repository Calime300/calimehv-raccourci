// Package envoi reads the settings and the choices from the server, merges the choices with the addon's,
// writes Choix.lua, and sends only the parts that changed (the filtered CalimeHVDB, and the Auctionator file
// when the scans box is checked).
//
// Preparer only reads: it says what a send would do. Envoyer does the same reading, then applies the boxes and
// characters chosen in the window, writes Choix.lua and sends.
package envoi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"calimehv-raccourci/internal/choix"
	"calimehv-raccourci/internal/fichier"
	"calimehv-raccourci/internal/filtre"
	"calimehv-raccourci/internal/jeu"
	"calimehv-raccourci/internal/lua"
	"calimehv-raccourci/internal/serveur"
)

// NomEtat is the file that keeps the hash of the last accepted send of each file.
const NomEtat = "etat.json"

// nomsBoites are the five boxes, in the order of the window and of Choix.lua.
var nomsBoites = []string{"stock", "ventes", "or", "metiers", "scans"}

// cleDernier is the etat.json key that keeps the time of the last complete send.
const cleDernier = "dernier"

// Step keys, in the order the window shows them.
const (
	EtapeLecture     = "lecture"
	EtapeJeu         = "jeu"
	EtapeCases       = "cases"
	EtapeChoixLua    = "choixlua"
	EtapePersonnages = "personnages"
	EtapeAddon       = "addon"
	EtapeAuctionator = "auctionator"
)

// EtapesOrdre lists the step keys in order.
var EtapesOrdre = []string{EtapeLecture, EtapeJeu, EtapeCases, EtapeChoixLua, EtapePersonnages, EtapeAddon, EtapeAuctionator}

// States of one step.
const (
	EtatAttente = "attente"
	EtatEnCours = "en_cours"
	EtatFait    = "fait"
	EtatEchec   = "echec"
)

// Progression is told at each change of a step: its key, its state, and one French line (may be empty).
type Progression func(etape, etat, ligne string)

// Options are the folders and switches of one send.
type Options struct {
	DossierJeu  string // game folder (the one that holds WTF)
	DossierEtat string // folder that keeps etat.json (the program's config folder)
	Force       bool   // send even when nothing changed
	// CompteChoisi is the game account folder the member chose before (kept in the preferences); "" when none.
	CompteChoisi string

	// BoitesVoulues are the boxes chosen in the window; nil means "unchanged". Sent only on Envoyer.
	BoitesVoulues *serveur.Boites
	// ChoixVoulus maps a character key to its new checked state. Only the changed characters are listed.
	// Each one is dated now.
	ChoixVoulus map[string]bool
}

// EtatEnvoi is the record of the last accepted send of one file.
type EtatEnvoi struct {
	Sha256   string `json:"sha256"`
	EnvoyeLe int64  `json:"envoye_le"`
	Compte   string `json:"compte"`
	Efface   int64  `json:"efface"` // the server's last erasure when the file was sent
}

// Rapport holds one French line per step, for the window and the logs. It never holds the token.
type Rapport struct {
	Lignes        []string
	ChoixLuaEcrit bool // true when Choix.lua was written: the member must /reload in the game
}

func (r *Rapport) ajouter(ligne string) {
	if ligne != "" {
		r.Lignes = append(r.Lignes, ligne)
	}
}

// PersonnageVu is one character of the merged choices, as the window lists it.
type PersonnageVu struct {
	Cle     string
	Royaume string
	Nom     string
	Coche   bool
	Date    int64
}

// Apercu is what a send would do, read without writing anything.
type Apercu struct {
	Boites             serveur.Boites
	Serveur            serveur.Reglages // the server's settings as read (boxes, characters, erasure)
	Compte             string           // account folder chosen ("" when none)
	Personnages        []PersonnageVu
	BoitesJeu          map[string]choix.Choix // boxes chosen in the game (kept by the window to merge later)
	EnvoiAddon         bool                   // the addon data would be sent
	EnvoiAuctionator   bool                   // the Auctionator file would be sent
	AuctionatorPresent bool                   // the Auctionator file exists in the account
	DernierEnvoi       int64                  // time of the last complete send, 0 if never
	Etapes             map[string]string
	Lignes             map[string]string // French preview line per step key
}

// contexte is what one send reads before it writes anything.
type contexte struct {
	opts             Options
	rep              serveur.Reglages
	etat             map[string]EtatEnvoi
	nomCompte        string
	db               *lua.Table
	fusion           map[string]choix.Choix
	boitesJeu        map[string]choix.Choix // boxes chosen in the game, dated; only the ones with a date
	mtimeAddon       int64
	auctionator      []byte
	mtimeAuctionator int64
	auctionatorOK    error // nil when the Auctionator file was read
}

// Preparer reads everything a send needs and says what it would send. It writes nothing, in the game folder
// or elsewhere, and sends nothing to the server except the read request.
func Preparer(c *serveur.Client, opts Options) (Apercu, error) {
	ap := Apercu{Etapes: map[string]string{}, Lignes: map[string]string{}}
	for _, e := range EtapesOrdre {
		ap.Etapes[e] = EtatAttente
	}
	say := func(etape, etat, ligne string) {
		ap.Etapes[etape] = etat
		if ligne != "" {
			ap.Lignes[etape] = ligne
		}
	}
	ctx, err := charger(c, opts, say)
	if err != nil {
		return ap, err
	}
	ctx.apercu(&ap)
	return ap, nil
}

// Executer runs one send without window progress. Kept for the tests and the command line.
func Executer(c *serveur.Client, opts Options) (Rapport, error) {
	return Envoyer(c, opts, nil)
}

// Envoyer runs one send: it reads as Preparer does, then applies the boxes and characters chosen in opts,
// writes Choix.lua, and sends what changed. A failed step is reported and the others still run, except a
// failed change of boxes, which stops the send (nothing else may be sent with the old boxes).
// etat.json keeps the old record of a file whose send failed.
func Envoyer(c *serveur.Client, opts Options, prog Progression) (Rapport, error) {
	var rapport Rapport
	var echecs []string
	say := func(etape, etat, ligne string) {
		rapport.ajouter(ligne)
		if prog != nil {
			prog(etape, etat, ligne)
		}
	}
	echec := func(etape string, err error) {
		echecs = append(echecs, err.Error())
		say(etape, EtatEchec, err.Error())
	}

	ctx, err := charger(c, opts, say)
	if err != nil {
		return rapport, err
	}

	// 1. Boxes chosen in the game that are newer than the server's: sent first, before any data is sent or
	// filtered by the boxes. If this call fails, nothing else is sent.
	say(EtapeCases, EtatEnCours, "")
	nJeu := 0
	if aEnvoyer := boitesAEnvoyer(ctx.rep, ctx.boitesJeu); len(aEnvoyer) > 0 {
		apres, err := c.EnvoyerBoitesDatees(aEnvoyer)
		if err != nil {
			echec(EtapeCases, err)
			return rapport, errors.New("Cases non envoyées : rien d'autre n'a été envoyé. " + err.Error())
		}
		ctx.majReponse(apres)
		nJeu = len(aEnvoyer)
	}

	// 2. Boxes changed in the window: sent only when they differ from the server's.
	if bv := opts.BoitesVoulues; bv != nil && *bv != ctx.rep.Boites {
		apres, err := c.EnvoyerBoites(*bv)
		if err != nil {
			echec(EtapeCases, err)
			return rapport, errors.New("Cases non envoyées : rien d'autre n'a été envoyé. " + err.Error())
		}
		ctx.majReponse(apres)
		say(EtapeCases, EtatFait, "Cases envoyées au serveur.")
	} else if nJeu > 0 {
		say(EtapeCases, EtatFait, fmt.Sprintf("Cases du jeu envoyées au serveur : %d.", nJeu))
	} else {
		say(EtapeCases, EtatFait, "Cases : déjà à jour, rien envoyé.")
	}

	// 3. Characters changed in the window: dated now, so they win over older choices.
	maintenant := time.Now().Unix()
	for cle, coche := range opts.ChoixVoulus {
		v, connu := ctx.fusion[cle]
		if !connu {
			continue
		}
		v.Coche = coche
		v.Date = maintenant
		ctx.fusion[cle] = v
	}

	// 4. Choix.lua, read by the addon after /reload. This is the only file written in the game folder.
	// It holds the server's values, after the sends above.
	say(EtapeChoixLua, EtatEnCours, "")
	if changed, err := ecrireChoix(opts.DossierJeu, ctx.fusion, serveurBoites(ctx.rep)); err != nil {
		echec(EtapeChoixLua, err)
	} else if changed {
		rapport.ChoixLuaEcrit = true
		say(EtapeChoixLua, EtatFait, "Choix.lua : écrit.")
	} else {
		say(EtapeChoixLua, EtatFait, "Choix.lua : inchangé.")
	}

	// 5. The choices that the server does not have yet.
	say(EtapePersonnages, EtatEnCours, "")
	if liste := ctx.choixAEnvoyer(); len(liste) > 0 {
		if apres, err := c.EnvoyerPersonnages(liste); err != nil {
			echec(EtapePersonnages, err)
		} else {
			ctx.majReponse(apres) // this PUT may have erased data
			say(EtapePersonnages, EtatFait, fmt.Sprintf("Choix envoyés au serveur : %d.", len(liste)))
		}
	} else {
		say(EtapePersonnages, EtatFait, "Choix : rien de nouveau pour le serveur.")
	}

	// 6. The filtered CalimeHVDB: checked characters and parts only.
	say(EtapeAddon, EtatEnCours, "")
	if texte, err := ctx.fichierAddon(); err != nil {
		echec(EtapeAddon, err)
	} else if texte == nil {
		say(EtapeAddon, EtatFait, "CalimeHV : aucun personnage coché, rien envoyé.")
	} else if err := ctx.envoyerSiChange(c, say, EtapeAddon, "addon", "CalimeHV", texte, ctx.mtimeAddon); err != nil {
		echecs = append(echecs, err.Error())
	}

	// 7. Auctionator: only when the scans box is checked.
	say(EtapeAuctionator, EtatEnCours, "")
	if !ctx.boitesVues().Scans {
		say(EtapeAuctionator, EtatFait, "Auctionator : case « scans » non cochée, rien envoyé.")
	} else if ctx.auctionatorOK != nil {
		echec(EtapeAuctionator, ctx.auctionatorOK)
	} else if err := ctx.envoyerSiChange(c, say, EtapeAuctionator, "auctionator", "Auctionator",
		ctx.auctionator, ctx.mtimeAuctionator); err != nil {
		echecs = append(echecs, err.Error())
	}

	if len(echecs) > 0 {
		return rapport, errors.New("Un envoi a échoué. " + strings.Join(echecs, " "))
	}
	ctx.etat[cleDernier] = EtatEnvoi{EnvoyeLe: time.Now().Unix()}
	if err := ecrireEtat(opts.DossierEtat, ctx.etat); err != nil {
		return rapport, errors.New("État des envois impossible à écrire.")
	}
	return rapport, nil
}

// charger reads the server, the record of the last sends, the account and the addon's saved data. It writes
// nothing. Each step is reported through say.
func charger(c *serveur.Client, opts Options, say func(etape, etat, ligne string)) (*contexte, error) {
	say(EtapeLecture, EtatEnCours, "")
	rep, err := c.Reglages()
	if err != nil {
		say(EtapeLecture, EtatEchec, err.Error())
		return nil, err
	}
	etat, err := lireEtat(opts.DossierEtat)
	if err != nil {
		say(EtapeLecture, EtatEchec, err.Error())
		return nil, err
	}
	say(EtapeLecture, EtatFait, "Réglages reçus du serveur.")

	// The server erased data since a file was sent: forget that send so the file goes again. Only the server's
	// values are compared: the two clocks may differ.
	oublier(etat, rep.Efface)

	say(EtapeJeu, EtatEnCours, "")
	// The account folder: the one chosen before, else the one named like the BattleTag (see jeu.ChoisirCompte).
	// Nothing of a folder is read before it is chosen.
	nomCompte, dossierCompte, err := jeu.ChoisirCompte(opts.DossierJeu, rep.NomBnet, opts.CompteChoisi)
	if err != nil {
		say(EtapeJeu, EtatEchec, err.Error())
		return nil, err
	}

	// The addon's saved data (read only, parsed as data).
	donneesAddon, mtimeAddon, err := fichier.LireStable(
		filepath.Join(jeu.DossierSavedVariables(dossierCompte), "CalimeHV.lua"), serveur.TailleMaxLue)
	if err != nil {
		say(EtapeJeu, EtatEchec, err.Error())
		return nil, err
	}
	valeurs, err := lua.Lire(donneesAddon)
	if err != nil {
		err = fmt.Errorf("CalimeHV.lua illisible : %v", err)
		say(EtapeJeu, EtatEchec, err.Error())
		return nil, err
	}
	db, ok := valeurs["CalimeHVDB"].(*lua.Table)
	if !ok {
		err = errors.New("CalimeHV.lua : données CalimeHVDB absentes.")
		say(EtapeJeu, EtatEchec, err.Error())
		return nil, err
	}
	if f, ok := db.Entier("format"); !ok || f != 1 {
		err = errors.New("CalimeHV.lua : format inconnu (seul le format 1 est accepté).")
		say(EtapeJeu, EtatEchec, err.Error())
		return nil, err
	}
	say(EtapeJeu, EtatFait, "Compte utilisé : "+nomCompte)

	ctx := &contexte{opts: opts, rep: rep, etat: etat, nomCompte: nomCompte, db: db}
	ctx.fusion = choix.Fusionner(choixAddon(db), ctx.serveurChoix())
	cocherInconnus(db, ctx.fusion)
	ctx.boitesJeu = boitesDuJeu(db)
	ctx.mtimeAddon = mtimeAddon
	ctx.auctionator, ctx.mtimeAuctionator, ctx.auctionatorOK = fichier.LireStable(
		filepath.Join(jeu.DossierSavedVariables(dossierCompte), "Auctionator.lua"), serveur.TailleMaxLue)
	return ctx, nil
}

// serveurChoix indexes the server's characters with the keys of the addon.
func (ctx *contexte) serveurChoix() map[string]choix.Choix {
	return choixServeur(ctx.db, ctx.rep.Personnages)
}

// boitesVues returns the five boxes as they are or will be after the sends: the game's choice when it is newer.
func (ctx *contexte) boitesVues() serveur.Boites {
	return BoitesVus(ctx.rep, ctx.boitesJeu)
}

// majReponse keeps the server's newest answer (boxes, characters, erasure date).
func (ctx *contexte) majReponse(r serveur.Reglages) {
	ctx.rep = r
	oublier(ctx.etat, r.Efface)
}

// choixAEnvoyer lists every character of the chosen account with its checkbox and date, checked or not: each
// send gives the server the whole list (the server keeps the newest choice of each one).
func (ctx *contexte) choixAEnvoyer() []serveur.Personnage {
	cles := make([]string, 0, len(ctx.fusion))
	for cle := range ctx.fusion {
		cles = append(cles, cle)
	}
	sort.Strings(cles)
	var liste []serveur.Personnage
	for _, cle := range cles {
		f := ctx.fusion[cle]
		if f.Nom == "" {
			continue
		}
		liste = append(liste, serveur.Personnage{Royaume: f.Royaume, Nom: f.Nom, Coche: f.Coche, Date: f.Date})
	}
	return liste
}

// fichierAddon builds the filtered CalimeHVDB. It returns nil when no character is checked.
func (ctx *contexte) fichierAddon() ([]byte, error) {
	coches := map[string]bool{}
	for cle, choisi := range ctx.fusion {
		if choisi.Coche {
			coches[cle] = true
		}
	}
	filtree := filtre.Filtrer(ctx.db, coches, ctx.boitesVues())
	if filtree.Sous("personnages").Len() == 0 {
		return nil, nil
	}
	return lua.Ecrire("CalimeHVDB", filtree)
}

// apercu fills what the window shows before a click. It only reads.
func (ctx *contexte) apercu(ap *Apercu) {
	ap.Boites = ctx.boitesVues()
	ap.BoitesJeu = ctx.boitesJeu
	ap.Serveur = ctx.rep
	ap.Compte = ctx.nomCompte
	ap.DernierEnvoi = ctx.etat[cleDernier].EnvoyeLe
	ap.AuctionatorPresent = ctx.auctionatorOK == nil

	cles := make([]string, 0, len(ctx.fusion))
	for cle := range ctx.fusion {
		cles = append(cles, cle)
	}
	sort.Strings(cles)
	for _, cle := range cles {
		f := ctx.fusion[cle]
		ap.Personnages = append(ap.Personnages, PersonnageVu{
			Cle: cle, Royaume: f.Royaume, Nom: f.Nom, Coche: f.Coche, Date: f.Date,
		})
	}

	ap.Lignes[EtapePersonnages] = fmt.Sprintf("Choix : %d à envoyer au serveur à chaque envoi.", len(ctx.choixAEnvoyer()))

	if texte, err := ctx.fichierAddon(); err != nil {
		ap.Lignes[EtapeAddon] = "CalimeHV : impossible à préparer. " + err.Error()
	} else if texte == nil {
		ap.Lignes[EtapeAddon] = "CalimeHV : aucun personnage coché, rien ne sera envoyé."
	} else {
		ap.EnvoiAddon = !ctx.dejaEnvoye("addon", texte)
		ap.Lignes[EtapeAddon] = lignePrevue(ap.EnvoiAddon, "CalimeHV")
	}

	switch {
	case !ap.Boites.Scans:
		ap.Lignes[EtapeAuctionator] = "Auctionator : case « scans » non cochée, rien ne sera envoyé."
	case ctx.auctionatorOK != nil:
		ap.Lignes[EtapeAuctionator] = ctx.auctionatorOK.Error()
	default:
		ap.EnvoiAuctionator = !ctx.dejaEnvoye("auctionator", ctx.auctionator)
		ap.Lignes[EtapeAuctionator] = lignePrevue(ap.EnvoiAuctionator, "Auctionator")
	}
}

func lignePrevue(aEnvoyer bool, nom string) string {
	if aEnvoyer {
		return nom + " : sera envoyé."
	}
	return nom + " : déjà à jour, rien ne sera envoyé."
}

// dejaEnvoye tells whether the file's hash equals the last accepted send (never when forced).
func (ctx *contexte) dejaEnvoye(genre string, donnees []byte) bool {
	if ctx.opts.Force {
		return false
	}
	somme := sha256.Sum256(donnees)
	return ctx.etat[genre].Sha256 == hex.EncodeToString(somme[:])
}

// envoyerSiChange sends one file when its hash differs from the last accepted one (or when forced).
// etat is saved only after an accepted send. The error is already reported through say.
func (ctx *contexte) envoyerSiChange(c *serveur.Client, say func(string, string, string), etape,
	genre, nomFichier string, donnees []byte, mtime int64) error {
	somme := sha256.Sum256(donnees)
	empreinte := hex.EncodeToString(somme[:])
	if !ctx.opts.Force && ctx.etat[genre].Sha256 == empreinte {
		say(etape, EtatFait, nomFichier+" : rien de nouveau depuis le dernier envoi, rien envoyé.")
		return nil
	}
	bilan, err := c.EnvoyerFichier(genre, donnees, mtime)
	if err != nil {
		say(etape, EtatEchec, nomFichier+" : échec. "+err.Error()+" L'ancien état est gardé.")
		return err
	}
	ctx.etat[genre] = EtatEnvoi{Sha256: empreinte, EnvoyeLe: time.Now().Unix(), Compte: ctx.nomCompte,
		Efface: ctx.rep.Efface}
	if err := ecrireEtat(ctx.opts.DossierEtat, ctx.etat); err != nil {
		e := errors.New("État des envois impossible à écrire.")
		say(etape, EtatEchec, e.Error())
		return e
	}
	if bilan.Changed {
		say(etape, EtatFait, nomFichier+" : envoyé, le serveur a mis ses données à jour.")
	} else {
		say(etape, EtatFait, nomFichier+" : envoyé, le serveur avait déjà ces données.")
	}
	return nil
}

// oublier forgets the sends made before the server's last erasure (the time of the record is not compared).
func oublier(etat map[string]EtatEnvoi, efface int64) {
	for genre, envoye := range etat {
		if genre != cleDernier && envoye.Efface != efface {
			delete(etat, genre)
		}
	}
}

// cocherInconnus adds the saved characters nobody has chosen yet: they are checked by default (date 0, so any
// real choice wins over it).
func cocherInconnus(db *lua.Table, fusion map[string]choix.Choix) {
	for _, cle := range db.Sous("personnages").Cles() {
		nom, ok := cle.(string)
		if !ok {
			continue
		}
		if _, connu := fusion[nom]; connu {
			continue
		}
		contenu := db.Sous("personnages").Sous(nom).Sous("identite").Sous("contenu")
		fusion[nom] = choix.Choix{Royaume: contenu.Texte("royaume"), Nom: contenu.Texte("nom"), Coche: true}
	}
}

// choixAddon reads CalimeHVDB.choix with the names of each character.
func choixAddon(db *lua.Table) map[string]choix.Choix {
	res := map[string]choix.Choix{}
	for _, cle := range db.Sous("choix").Cles() {
		nom, ok := cle.(string)
		if !ok {
			continue
		}
		entree := db.Sous("choix").Sous(nom)
		date, _ := entree.Entier("date")
		contenu := db.Sous("personnages").Sous(nom).Sous("identite").Sous("contenu")
		res[nom] = choix.Choix{
			Royaume: contenu.Texte("royaume"),
			Nom:     contenu.Texte("nom"),
			Coche:   entree.Booleen("coche"),
			Date:    date,
		}
	}
	return res
}

// choixServeur indexes the server's characters by key.
func choixServeur(db *lua.Table, personnages []serveur.Personnage) map[string]choix.Choix {
	res := map[string]choix.Choix{}
	for _, p := range personnages {
		cle, royaume := choix.Cle(p.Royaume, p.Nom), p.Royaume
		for _, c := range db.Sous("personnages").Cles() {
			nom, ok := c.(string)
			if !ok {
				continue
			}
			contenu := db.Sous("personnages").Sous(nom).Sous("identite").Sous("contenu")
			if memePersonnage(contenu.Texte("royaume"), contenu.Texte("nom"), p.Royaume, p.Nom) {
				cle, royaume = nom, contenu.Texte("royaume")
				break
			}
		}
		res[cle] = choix.Choix{Royaume: royaume, Nom: p.Nom, Coche: p.Coche, Date: p.Date}
	}
	return res
}

// memePersonnage compares two characters as the server does: names without case, an empty realm matches any.
func memePersonnage(royaumeA, nomA, royaumeB, nomB string) bool {
	return strings.EqualFold(nomA, nomB) &&
		(royaumeA == "" || royaumeB == "" || strings.EqualFold(royaumeA, royaumeB))
}

// serveurBoites gives the server's five boxes with the date of each one, keyed by box name.
func serveurBoites(rep serveur.Reglages) map[string]choix.Choix {
	res := make(map[string]choix.Choix, len(nomsBoites))
	for _, nom := range nomsBoites {
		res[nom] = choix.Choix{Coche: valeurBoite(rep.Boites, nom), Date: rep.DateBoite(nom)}
	}
	return res
}

// BoitesVus returns the five boxes as the window shows them: for each box, the game's choice when it is newer
// than the server's, else the server's. Nothing is sent or written.
func BoitesVus(rep serveur.Reglages, jeu map[string]choix.Choix) serveur.Boites {
	fusion := choix.Fusionner(jeu, serveurBoites(rep))
	var b serveur.Boites
	for _, nom := range nomsBoites {
		poserBoite(&b, nom, fusion[nom].Coche)
	}
	return b
}

// boitesAEnvoyer lists the boxes chosen in the game whose merged value (checked and date) differs from the
// server's: those are the game choices that are newer. Keys are box names.
func boitesAEnvoyer(rep serveur.Reglages, jeu map[string]choix.Choix) map[string]serveur.BoiteDatee {
	fusion := choix.Fusionner(jeu, serveurBoites(rep))
	srv := serveurBoites(rep)
	res := map[string]serveur.BoiteDatee{}
	for nom := range jeu {
		f, s := fusion[nom], srv[nom]
		if f.Coche != s.Coche || f.Date != s.Date {
			res[nom] = serveur.BoiteDatee{Coche: f.Coche, Date: f.Date}
		}
	}
	return res
}

// boitesDuJeu reads the boxes clicked in the game (CalimeHVDB.boites). A box without a date was never chosen
// and is left out.
func boitesDuJeu(db *lua.Table) map[string]choix.Choix {
	res := map[string]choix.Choix{}
	for _, nom := range nomsBoites {
		entree := db.Sous("boites").Sous(nom)
		if entree == nil {
			continue
		}
		date, _ := entree.Entier("date")
		if date <= 0 {
			continue
		}
		res[nom] = choix.Choix{Coche: entree.Booleen("coche"), Date: date}
	}
	return res
}

// valeurBoite returns the checked state of one box by its name.
func valeurBoite(b serveur.Boites, nom string) bool {
	switch nom {
	case "stock":
		return b.Stock
	case "ventes":
		return b.Ventes
	case "or":
		return b.Or
	case "metiers":
		return b.Metiers
	case "scans":
		return b.Scans
	}
	return false
}

// poserBoite sets the checked state of one box by its name.
func poserBoite(b *serveur.Boites, nom string, coche bool) {
	switch nom {
	case "stock":
		b.Stock = coche
	case "ventes":
		b.Ventes = coche
	case "or":
		b.Or = coche
	case "metiers":
		b.Metiers = coche
	case "scans":
		b.Scans = coche
	}
}

// ecrireChoix writes Choix.lua in the addon's folder, only when its content changes. It holds the characters
// (fusion) and the five boxes with their dates (boites). It returns true when the file was written.
func ecrireChoix(dossierJeu string, fusion map[string]choix.Choix, boites map[string]choix.Choix) (bool, error) {
	dossier := jeu.DossierAddon(dossierJeu)
	if info, err := os.Stat(dossier); err != nil || !info.IsDir() {
		return false, errors.New("dossier de l'addon CalimeHV introuvable : installe l'addon avant d'envoyer des choix.")
	}
	personnages := lua.NouvelleTable()
	for cle, c := range fusion {
		entree := lua.NouvelleTable()
		entree.Set("coche", c.Coche)
		entree.Set("date", c.Date)
		personnages.Set(cle, entree)
	}
	table := lua.NouvelleTable()
	table.Set("format", int64(1))
	table.Set("personnages", personnages)
	lesBoites := lua.NouvelleTable()
	for _, nom := range nomsBoites {
		b := boites[nom]
		entree := lua.NouvelleTable()
		entree.Set("coche", b.Coche)
		entree.Set("date", b.Date)
		lesBoites.Set(nom, entree) // "or" is a Lua keyword: the writer puts every key in ["..."]
	}
	table.Set("boites", lesBoites)
	code, err := lua.Ecrire("CalimeHVChoixProgramme", table)
	if err != nil {
		return false, err
	}
	texte := append([]byte("-- Written by the CalimeHV program: do not edit.\n"), code...)

	chemin := filepath.Join(dossier, "Choix.lua")
	if actuel, err := os.ReadFile(chemin); err == nil && bytes.Equal(actuel, texte) {
		return false, nil
	}
	if err := fichier.EcrireAtomique(chemin, texte, 0o644); err != nil {
		return false, errors.New("Choix.lua impossible à écrire.")
	}
	return true, nil
}

// lireEtat reads etat.json. A missing file is an empty record.
func lireEtat(dossier string) (map[string]EtatEnvoi, error) {
	etat := map[string]EtatEnvoi{}
	donnees, err := os.ReadFile(filepath.Join(dossier, NomEtat))
	if errors.Is(err, os.ErrNotExist) {
		return etat, nil
	}
	if err != nil {
		return nil, errors.New("État des envois illisible. Supprime-le puis relance.")
	}
	if err := json.Unmarshal(donnees, &etat); err != nil {
		return nil, errors.New("État des envois illisible. Supprime-le puis relance.")
	}
	return etat, nil
}

// ecrireEtat saves etat.json (mode 0600).
func ecrireEtat(dossier string, etat map[string]EtatEnvoi) error {
	donnees, err := json.MarshalIndent(etat, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dossier, 0o700); err != nil {
		return err
	}
	return fichier.EcrireAtomique(filepath.Join(dossier, NomEtat), append(donnees, '\n'), 0o600)
}
