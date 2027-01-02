// Package appli holds what the program window shows and does, without the window itself (so it can be tested).
// The window (main package) only calls these methods and shows the state they return.
//
// Nothing here writes into the game folder. Data is sent only by Envoyer (started by a click) and by the automatic
// send (surveillance.go): while the program is open, a rewrite of the game's saved files (/reload, logout) sends
// by itself, when the member keeps that choice on. Starting the program sends nothing.
package appli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"calimehv-raccourci/internal/choix"
	"calimehv-raccourci/internal/envoi"
	"calimehv-raccourci/internal/fichier"
	"calimehv-raccourci/internal/guilde"
	"calimehv-raccourci/internal/i18n"
	"calimehv-raccourci/internal/jeu"
	"calimehv-raccourci/internal/miseajour"
	"calimehv-raccourci/internal/reglages"
	"calimehv-raccourci/internal/serveur"
)

// NomPreferences is the file, in the config folder, that keeps the language and the game folder.
const NomPreferences = "preferences.json"

// LienAuctionator is the official page of Auctionator. The program only opens it in the browser: it never
// downloads or installs Auctionator.
const LienAuctionator = "https://www.curseforge.com/wow/addons/auctionator"

// systemeCourant is the name the server uses for this system's program.
func systemeCourant() string {
	if runtime.GOOS == "darwin" {
		return "mac"
	}
	return "windows"
}

// MiseAJourVue is what the window shows about updates. Messages are translated; no token is in it.
type MiseAJourVue struct {
	VersionProgramme  string `json:"versionProgramme"`  // version of this program (set at build time)
	ProgrammeNouvelle string `json:"programmeNouvelle"` // newer program offered ("" for none)
	ProgrammePubliee  bool   `json:"programmePubliee"`  // a program is published for this system
	AddonPresent      bool   `json:"addonPresent"`      // the CalimeHV folder exists in the game folder
	AddonVersion      string `json:"addonVersion"`      // installed addon version ("" when unknown)
	AddonNouvelle     string `json:"addonNouvelle"`     // addon version offered ("" for none)
	AddonPublie       bool   `json:"addonPublie"`       // an addon is published
	AuctionatorAbsent bool   `json:"auctionatorAbsent"` // Auctionator folder missing: show the link
	Lu                bool   `json:"lu"`                // versions were read from the server
	Occupe            bool   `json:"occupe"`            // an update is running
	Message           string `json:"message"`           // one line for the member ("" for none)
	Erreur            bool   `json:"erreur"`
	Recharger         bool   `json:"recharger"`         // the addon changed: /reload in the game
	Cible             string `json:"cible"`             // what Message and Occupe are about: "programme", "addon" or ""
	Etape             string `json:"etape"`             // step of the running update: "telechargement", "installation", "guilde"
	Pourcent          int    `json:"pourcent"`          // part downloaded, 0 to 100
	ProgrammeInstalle string `json:"programmeInstalle"` // program version installed by this window ("" for none)
}

// GuildeVue is what the window shows about the guild recipes button. Message is translated; no token is in it.
type GuildeVue struct {
	Occupe  bool   `json:"occupe"`  // a download and write is running
	Message string `json:"message"` // one line for the member ("" for none)
	Erreur  bool   `json:"erreur"`
	Dernier int64  `json:"dernier"` // last successful update, in seconds since 1970 (0 for never)
}

// majEtat is the update state kept between two calls of the window.
type majEtat struct {
	versions           serveur.Versions
	lu                 bool
	erreur             bool
	message            string // French, translated on output
	enCours            bool
	recharger          bool
	programmeInstallee string // version of the program installed by this window ("" for none)
	cible              string
	etape              string
	pourcent           int
}

// VariableConfig is the environment variable that replaces the config folder (for tests and the demo only).
const VariableConfig = "CALIMEHV_CONFIG_DIR"

// Prefs are the choices the member made in the window. They hold no token.
type Prefs struct {
	Langue     string `json:"langue"`
	DossierJeu string `json:"dossier_jeu"`
	Compte     string `json:"compte"` // the game account folder the member chose ("" when none)
	// EnvoiAuto is the automatic send (see surveillance.go). nil (no saved choice) means on.
	EnvoiAuto *bool `json:"envoi_auto,omitempty"`
	// GuildeDernier is when the guild recipes were last written on this PC (seconds since 1970, 0 for never).
	GuildeDernier int64 `json:"guilde_dernier,omitempty"`
}

// PersonneVue is one character line of the window.
type PersonneVue struct {
	Cle     string `json:"cle"`
	Nom     string `json:"nom"`
	Royaume string `json:"royaume"`
	Coche   bool   `json:"coche"`
}

// EtapeVue is one step line of the window. Nom and Ligne are already translated.
type EtapeVue struct {
	Cle   string `json:"cle"`
	Nom   string `json:"nom"`
	Etat  string `json:"etat"`
	Ligne string `json:"ligne"`
}

// Etat is everything the window shows. It never holds the token.
type Etat struct {
	Langue        string         `json:"langue"`
	DossierJeu    string         `json:"dossierJeu"`
	DossierTrouve bool           `json:"dossierTrouve"`
	Lu            bool           `json:"lu"`      // settings and game folder were read
	Occupe        bool           `json:"occupe"`  // a send is running
	Message       string         `json:"message"` // one line for the member, translated ("" for none)
	Erreur        bool           `json:"erreur"`  // the last step failed
	DernierEnvoi  int64          `json:"dernierEnvoi"`
	ReglagesLus   bool           `json:"reglagesLus"`  // boxes and characters were read from the server
	Boites        serveur.Boites `json:"boites"`       // the server's boxes (changed at once on each click)
	Personnages   []PersonneVue  `json:"personnages"`  // the server's characters (same list as the site)
	Comptes       []string       `json:"comptes"`      // account folders to pick from (when the member must choose)
	CompteChoisi  string         `json:"compteChoisi"` // the account folder in use ("" when none chosen yet)
	Etapes        []EtapeVue     `json:"etapes"`
	MiseAJour     MiseAJourVue   `json:"miseAJour"`
	Guilde        GuildeVue      `json:"guilde"`    // guild recipes button (addon area)
	EnvoiAuto     bool           `json:"envoiAuto"` // automatic send on: a /reload or logout sends while the program is open
	// Start with the computer: DemarrageDisponible is false on systems without it (the card is then hidden).
	DemarrageDisponible bool `json:"demarrageDisponible"`
	Demarrage           bool `json:"demarrage"` // the value is in the Run key of this PC (read each time)

	// Site button: true when the settings copy holds a valid server address (see LienSite).
	SiteDisponible bool `json:"siteDisponible"`
}

// Service keeps the state of the window between two calls.
type Service struct {
	mu      sync.Mutex
	exe     string
	config  string
	version string // program version, set at build time
	maj     majEtat
	prefs   Prefs
	lu      bool
	apercu  envoi.Apercu
	acces   string // kept to hide it from the report; never shown
	dossier string // game folder found or chosen; never shown in the report
	etapes  map[string]string
	lignes  map[string]string
	occupe  bool
	erreur  bool
	message string // French, translated on output
	rapport []string
	dernier int64
	comptes []string // account folder names the member may pick from

	// Guild recipes: the button's state (see MettreAJourGuilde). Messages are French, translated on output.
	guildeMsg     string
	guildeErreur  bool
	guildeEnCours bool

	// Automatic send: the state kept between two checks of the game's saved files (see surveillance.go).
	surveillance surveillance

	// Boxes and characters: what the server has, read again on focus and every 30 s. A click is saved at once.
	client          *serveur.Client // kept from the last read; nil before the first one
	reglages        serveur.Reglages
	reglagesOK      bool
	enregistrements int // saves running now: a refresh started before or during one is dropped
	versionRegl     int // changes of the settings so far: a refresh that sees a change is dropped

	// Start with the computer: the registry choice (see demarrage.go). Nil means the real registry.
	demarrage ReglageDemarrage
	notifier  func() // tells the window an update moved (nil in tests)
}

// DossierConfig returns the config folder: the environment variable when set, else the user's folder.
func DossierConfig() (string, error) {
	if d := os.Getenv(VariableConfig); d != "" {
		return d, nil
	}
	return reglages.DossierConfigParDefaut()
}

// Nouveau creates the service. exe is the program's own file (it holds the settings block), config its config folder.
func Nouveau(exe, config, langueSysteme string) *Service {
	s := &Service{exe: exe, config: config, etapes: map[string]string{}, lignes: map[string]string{}, demarrage: registreDemarrage}
	// An old program left by an update is removed here, once it is no longer running.
	miseajour.NettoyerAncien(exe)
	s.prefs = lirePrefs(config)
	if s.prefs.Langue != i18n.FR && s.prefs.Langue != i18n.EN {
		s.prefs.Langue = i18n.Langue(langueSysteme)
	}
	return s
}

func (s *Service) langue() string { return s.prefs.Langue }

// t translates one French message.
func (s *Service) t(texte string) string { return i18n.Traduire(texte, s.prefs.Langue) }

// DefinirLangue changes the language and remembers it.
func (s *Service) DefinirLangue(langue string) (Etat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if langue != i18n.FR && langue != i18n.EN {
		return s.etatLocked(), errors.New("langue inconnue")
	}
	s.prefs.Langue = langue
	err := ecrirePrefs(s.config, s.prefs)
	return s.etatLocked(), err
}

// Rafraichir reads the settings, the game folder and the account, and says what a send would do.
// It writes nothing in the game folder and sends nothing (only the read request).
func (s *Service) Rafraichir() Etat {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lu = false
	s.erreur = false
	s.message = ""
	s.etapes = map[string]string{}
	s.lignes = map[string]string{}
	s.rapport = nil
	s.maj.lu = false
	s.maj.erreur = false
	s.maj.message = ""
	s.maj.cible = ""
	s.maj.versions = serveur.Versions{}
	s.comptes = nil

	r, err := reglages.Charger(s.config, s.exe)
	if err != nil {
		s.erreur = true
		s.message = err.Error()
		return s.etatLocked()
	}
	s.acces = r.Acces
	c, err := serveur.Nouveau(r.Serveur, r.Acces)
	if err != nil {
		s.erreur = true
		s.message = err.Error()
		return s.etatLocked()
	}

	s.dossier = s.trouverDossier()
	c.Identite = identiteDe(s.dossier)
	s.lireMisesAJour(c)
	s.client = c
	s.acces = r.Acces

	if s.dossier == "" {
		s.message = "Le programme ne sait pas trouver le dossier du jeu."
		return s.etatLocked()
	}
	ap, err := envoi.Preparer(c, envoi.Options{DossierJeu: s.dossier, DossierEtat: s.config, CompteChoisi: s.prefs.Compte})
	s.apercu = ap
	s.etapes = ap.Etapes
	s.lignes = ap.Lignes
	if err != nil {
		s.erreur = true
		var requis *jeu.ChoixCompteRequis
		var dossier *jeu.ErreurDossier
		switch {
		case s.etapes[envoi.EtapeLecture] == envoi.EtatEchec:
			s.message = err.Error() // the server, not the game folder
		case errors.As(err, &requis):
			s.comptes = requis.Noms
			s.message = err.Error() // the member picks the account folder in the window
		case errors.As(err, &dossier):
			s.message = "Ce programme n'a pas pu lire le dossier du jeu. Choisis-le à la main."
			s.lignes[envoi.EtapeJeu] = err.Error()
		default:
			s.message = err.Error()
		}
		return s.etatLocked()
	}
	s.lu = true
	s.appliquerReglages(ap.Serveur)
	s.dernier = ap.DernierEnvoi
	s.message = "Réglages du programme et dossier du jeu lus. Rien n'a été écrit ni envoyé."
	return s.etatLocked()
}

// trouverDossier returns the game folder: the one remembered, else the one found in the usual places.
// It returns "" when none is found. Nothing is written.
func (s *Service) trouverDossier() string {
	if s.prefs.DossierJeu != "" {
		// A folder remembered by an older version may be another version of the game: it is checked again.
		if trouve, err := jeu.ChercherDossier([]string{s.prefs.DossierJeu}); err == nil {
			return trouve
		}
	}
	trouve, err := jeu.ChercherDossier(jeu.CheminsParDefaut())
	if err != nil {
		return ""
	}
	return trouve
}

// ChoisirCompte remembers the game account folder the member picked from the list, then reads again. Only a name
// of the list shown to the member is accepted.
func (s *Service) ChoisirCompte(nom string) Etat {
	s.mu.Lock()
	valide := false
	for _, n := range s.comptes {
		if n == nom {
			valide = true
		}
	}
	if !valide {
		s.message = "Choisis un dossier de la liste."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	s.prefs.Compte = nom
	err := ecrirePrefs(s.config, s.prefs)
	s.mu.Unlock()
	if err != nil {
		s.mu.Lock()
		s.message = "Impossible de mémoriser le compte choisi."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	return s.Rafraichir()
}

// ChoisirDossier remembers the folder the member picked (_forever_, or the World of Warcraft folder holding it) and
// reads again. Another version of the game is refused.
func (s *Service) ChoisirDossier(chemin string) Etat {
	trouve, err := jeu.ChercherDossier([]string{chemin})
	if err != nil {
		s.mu.Lock()
		s.message = "Choisis le dossier _forever_ de World of Warcraft, pas celui d'une autre version du jeu."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	s.mu.Lock()
	s.prefs.DossierJeu = trouve
	err = ecrirePrefs(s.config, s.prefs)
	s.mu.Unlock()
	if err != nil {
		s.mu.Lock()
		s.message = "Impossible de mémoriser le dossier du jeu."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	return s.Rafraichir()
}

// Envoyer starts one send in the background after a click. Only the game data is sent: the boxes and characters
// were already saved at each click. notifier is called at each change of state. It returns
// false (and a message) when a send is already running or the game folder is not known.
func (s *Service) Envoyer(notifier func()) (bool, Etat) {
	s.mu.Lock()
	if s.occupe {
		s.message = "Envoi déjà en cours."
		e := s.etatLocked()
		s.mu.Unlock()
		return false, e
	}
	if !s.lu || s.dossier == "" {
		s.message = "Le dossier du jeu n'est pas encore connu."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return false, e
	}
	s.occupe = true
	s.erreur = false
	s.message = ""
	s.rapport = nil
	s.etapes = map[string]string{}
	s.lignes = map[string]string{}
	dossier, config, acces, compte := s.dossier, s.config, s.acces, s.prefs.Compte
	s.mu.Unlock()

	go func() {
		rap, err := s.executer(dossier, config, acces, compte, notifier)
		s.mu.Lock()
		s.occupe = false
		s.rapport = rap.Lignes
		if err != nil {
			s.erreur = true
			s.message = "L'envoi n'est pas complet. Regarde le détail de l'envoi, corrige le problème, puis clique sur « Envoyer » pour recommencer."
		} else {
			s.dernier = time.Now().Unix()
			s.message = "Envoi terminé."
		}
		s.mu.Unlock()
		notifier()
		// The send may have changed the server's characters: read them again.
		s.ActualiserReglages()
		notifier()
	}()
	return true, s.Etat()
}

// appliquerReglages keeps the server's boxes and characters as the window shows them. Caller holds s.mu.
func (s *Service) appliquerReglages(r serveur.Reglages) {
	s.reglages = r
	s.reglagesOK = true
	s.versionRegl++
}

// enregistrer sends one change of the settings at once (a click). Only the settings change: no game data is sent
// and nothing is written in the game folder. On failure the window keeps the server's values, so the box is put back.
func (s *Service) enregistrer(envoyer func(c *serveur.Client) (serveur.Reglages, error), nomChamp string) Etat {
	s.mu.Lock()
	if s.client == nil || !s.reglagesOK {
		s.message = "Lis d'abord les réglages : clique sur « Réessayer » ou relance le programme."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	c, acces := s.client, s.acces
	s.enregistrements++
	s.versionRegl++
	s.mu.Unlock()

	r, err := envoyer(c)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.enregistrements--
	s.versionRegl++
	if err != nil {
		msg := err.Error()
		if acces != "" {
			msg = strings.ReplaceAll(msg, acces, "[caché]")
		}
		s.erreur = true
		s.message = "Non enregistré sur le serveur (" + nomChamp + ") : " + msg +
			" Ce choix est remis comme sur le serveur."
		return s.etatLocked()
	}
	s.appliquerReglages(r)
	s.erreur = false
	s.message = "Enregistré sur le serveur."
	return s.etatLocked()
}

// ChangerCase saves one box at once (nom is "stock", "ventes", "or", "metiers" or "scans").
func (s *Service) ChangerCase(nom string, coche bool) Etat {
	switch nom {
	case "stock", "ventes", "or", "metiers", "scans":
	default:
		s.mu.Lock()
		s.message = "Case inconnue."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	return s.enregistrer(func(c *serveur.Client) (serveur.Reglages, error) {
		return c.EnvoyerCase(nom, coche)
	}, "case « "+nom+" »")
}

// ChangerPersonnage saves one character's checkbox at once, dated now (the newest choice wins on the server).
// cle is the character's key as the window shows it (see choix.Cle).
func (s *Service) ChangerPersonnage(cle string, coche bool) Etat {
	s.mu.Lock()
	var trouve *serveur.Personnage
	for i := range s.reglages.Personnages {
		p := s.reglages.Personnages[i]
		if choix.Cle(p.Royaume, p.Nom) == cle {
			trouve = &p
		}
	}
	if trouve == nil {
		s.message = "Personnage inconnu : clique sur « Réessayer »."
		s.erreur = true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	p := *trouve
	s.mu.Unlock()
	p.Coche = coche
	p.Date = time.Now().Unix()
	return s.enregistrer(func(c *serveur.Client) (serveur.Reglages, error) {
		return c.EnvoyerPersonnages([]serveur.Personnage{p})
	}, "personnage « "+p.Nom+" »")
}

// ActualiserReglages reads the server's boxes and characters again (window focus, every 30 s). The answer is dropped
// when a save runs or changed the settings since the read started, so it cannot undo a click. Nothing is written.
func (s *Service) ActualiserReglages() Etat {
	s.mu.Lock()
	if s.client == nil || s.enregistrements > 0 || s.occupe {
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	c, depart := s.client, s.versionRegl
	s.mu.Unlock()

	r, err := c.Reglages()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil && s.enregistrements == 0 && s.versionRegl == depart {
		s.appliquerReglages(r)
	}
	return s.etatLocked()
}

// executer runs envoi.Envoyer with the progress sent to the window. The boxes and characters are not sent here:
// each click saves them at once (see ChangerCase and ChangerPersonnage).
func (s *Service) executer(dossier, config, acces, compte string, notifier func()) (envoi.Rapport, error) {
	r, err := reglages.Charger(config, s.exe)
	if err != nil {
		return envoi.Rapport{}, err
	}
	c, err := nouveauClient(r.Serveur, r.Acces, dossier)
	if err != nil {
		return envoi.Rapport{}, err
	}
	prog := func(etape, etat, ligne string) {
		s.mu.Lock()
		s.etapes[etape] = etat
		if ligne != "" {
			s.lignes[etape] = ligne
		}
		s.mu.Unlock()
		notifier()
	}
	opts := envoi.Options{DossierJeu: dossier, DossierEtat: config, CompteChoisi: compte}
	rap, err := envoi.Envoyer(c, opts, prog)
	if err != nil && acces != "" {
		// The report must never hold the token.
		err = errors.New(strings.ReplaceAll(err.Error(), acces, "[caché]"))
	}
	return rap, err
}

// Etat returns the state for the window.
func (s *Service) Etat() Etat {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.etatLocked()
}

func (s *Service) etatLocked() Etat {
	e := Etat{
		Langue:        s.prefs.Langue,
		DossierJeu:    s.dossier,
		DossierTrouve: s.dossier != "",
		Lu:            s.lu,
		Occupe:        s.occupe,
		Erreur:        s.erreur,
		DernierEnvoi:  s.dernier,
		Message:       s.t(s.message),
		Comptes:       s.comptes,
		CompteChoisi:  s.prefs.Compte,
		EnvoiAuto:     s.envoiAutoLocked(),
	}
	if r := s.reglageDemarrage(); r.Disponible() {
		e.DemarrageDisponible = true
		if actif, err := r.Actif(); err == nil {
			e.Demarrage = actif
		}
	}
	if s.reglagesOK {
		e.ReglagesLus = true
		e.Boites = s.reglages.Boites
		for _, p := range s.reglages.Personnages {
			e.Personnages = append(e.Personnages, PersonneVue{
				Cle: choix.Cle(p.Royaume, p.Nom), Nom: p.Nom, Royaume: p.Royaume, Coche: p.Coche,
			})
		}
	}
	for _, cle := range envoi.EtapesOrdre {
		etat := s.etapes[cle]
		if etat == "" {
			etat = envoi.EtatAttente
		}
		ligne := s.lignes[cle]
		if ligne == "" && s.lu && !s.occupe {
			ligne = s.apercu.Lignes[cle]
		}
		e.Etapes = append(e.Etapes, EtapeVue{
			Cle: cle, Nom: s.t(nomEtape(cle)), Etat: etat, Ligne: s.t(ligne),
		})
	}
	e.SiteDisponible = s.LienSite() != ""
	e.MiseAJour = s.miseAJourLocked()
	e.Guilde = GuildeVue{Occupe: s.guildeEnCours, Message: s.t(s.guildeMsg), Erreur: s.guildeErreur, Dernier: s.prefs.GuildeDernier}
	return e
}

// miseAJourLocked computes what the window shows about updates. The server's versions are kept from the last read.
func (s *Service) miseAJourLocked() MiseAJourVue {
	v := MiseAJourVue{
		VersionProgramme: s.version,
		Lu:               s.maj.lu,
		Occupe:           s.maj.enCours,
		Erreur:           s.maj.erreur,
		Message:          s.t(s.maj.message),
		Recharger:        s.maj.recharger,
		Cible:            s.maj.cible,
		Etape:            s.maj.etape,
		Pourcent:         s.maj.pourcent,

		ProgrammeInstalle: s.maj.programmeInstallee,
	}
	if s.dossier != "" {
		v.AddonPresent = dossierExiste(jeu.DossierAddon(s.dossier))
		v.AuctionatorAbsent = !dossierExiste(filepath.Join(s.dossier, "Interface", "AddOns", "Auctionator"))
	}
	if v.AddonPresent {
		v.AddonVersion = miseajour.VersionAddonInstallee(s.config)
	}
	if !s.maj.lu {
		return v
	}
	if p := s.maj.versions.Programme[systemeCourant()]; p != nil {
		v.ProgrammePubliee = true
		if p.Version != s.maj.programmeInstallee && miseajour.PlusRecente(p.Version, s.version) {
			v.ProgrammeNouvelle = p.Version
		}
	}
	if a := s.maj.versions.Addon; a != nil {
		v.AddonPublie = true
		if !v.AddonPresent || v.AddonVersion != a.Version {
			v.AddonNouvelle = a.Version
		}
	}
	return v
}

func dossierExiste(chemin string) bool {
	info, err := os.Stat(chemin)
	return err == nil && info.IsDir()
}

// DefinirVersion sets the program version shown in the window (set at build time by the main package).
func (s *Service) DefinirVersion(version string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.version = version
	versionProgramme = version
}

// versionProgramme is the program's own version, kept for the calls made outside the lock (see identiteDe).
// It is set at start by DefinirVersion, before any call to the server.
var versionProgramme = "dev"

// identiteDe tells the server who is calling: this program's version, its system, and the version of the addon as it
// is in the game now (so an addon replaced by hand is reported right).
func identiteDe(dossier string) serveur.Identite {
	return serveur.Identite{Programme: versionProgramme, Systeme: systemeCourant(), Addon: versionAddonDuJeu(dossier)}
}

// versionAddonDuJeu reads "## Version" in the addon's .toc file. The game folder is only read. It is empty when the
// game folder is unknown, the addon is not installed or the line is missing.
func versionAddonDuJeu(dossier string) string {
	if dossier == "" {
		return ""
	}
	contenu, err := os.ReadFile(filepath.Join(jeu.DossierAddon(dossier), "CalimeHV.toc"))
	if err != nil {
		return ""
	}
	for _, ligne := range strings.Split(string(contenu), "\n") {
		if valeur, trouve := strings.CutPrefix(strings.TrimSpace(ligne), "## Version:"); trouve {
			return strings.TrimSpace(valeur)
		}
	}
	return ""
}

// nouveauClient is serveur.Nouveau with the program's identity (see identiteDe) on every request.
func nouveauClient(adresse, acces, dossier string) (*serveur.Client, error) {
	c, err := serveur.Nouveau(adresse, acces)
	if err != nil {
		return nil, err
	}
	c.Identite = identiteDe(dossier)
	return c, nil
}

// lireMisesAJour reads the published versions. It sends only the read request and writes nothing.
// A failure is shown in the update part only; the send is not affected.
func (s *Service) lireMisesAJour(c *serveur.Client) {
	v, err := c.Versions()
	if err != nil {
		s.maj.erreur = true
		s.maj.cible = ""
		s.maj.message = err.Error()
		return
	}
	s.maj.versions = v
	s.maj.lu = true
}

// MettreAJourProgramme replaces this program by the published one, after a click. The member's settings are kept
// in the config folder. Nothing is replaced unless the download has the announced sha256 and size.
func (s *Service) MettreAJourProgramme() Etat {
	s.mu.Lock()
	pub := s.maj.versions.Programme[systemeCourant()]
	if s.maj.enCours {
		s.maj.message = "Une mise à jour est déjà en cours."
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	s.maj.cible = "programme"
	if !s.maj.lu || pub == nil || pub.Version == s.maj.programmeInstallee || !miseajour.PlusRecente(pub.Version, s.version) {
		s.maj.message = "Aucune nouvelle version du programme à installer."
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	s.maj.enCours = true
	s.maj.erreur = false
	s.maj.message = ""
	s.maj.etape, s.maj.pourcent = "telechargement", 0
	exe, config, voulu := s.exe, s.config, *pub
	s.mu.Unlock()

	s.signaler()

	err := installerProgramme(exe, config, voulu, s.suivre())

	s.mu.Lock()
	defer s.mu.Unlock()
	s.maj.enCours = false
	if err != nil {
		s.maj.erreur = true
		s.maj.message = err.Error()
	} else {
		s.maj.programmeInstallee = voulu.Version
		s.maj.message = "Programme mis à jour. Ferme-le puis relance-le pour utiliser la nouvelle version."
	}
	return s.etatLocked()
}

// DefinirNotifieur sets what tells the window that an update moved. Call it before the first update.
func (s *Service) DefinirNotifieur(notifier func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifier = notifier
}

// signaler calls the notifier, without the lock held: the window reads the state again at once.
func (s *Service) signaler() {
	s.mu.Lock()
	notifier := s.notifier
	s.mu.Unlock()
	if notifier != nil {
		notifier()
	}
}

// suivre keeps the step of the running update and tells the window when it changed (every 2 % for a download).
func (s *Service) suivre() func(string, int) {
	return func(etape string, pourcent int) {
		s.mu.Lock()
		change := etape != s.maj.etape || pourcent >= s.maj.pourcent+2 || (pourcent == 100 && s.maj.pourcent != 100)
		if change {
			s.maj.etape, s.maj.pourcent = etape, pourcent
		}
		s.mu.Unlock()
		if change {
			s.signaler()
		}
	}
}

// partRecue is the percentage of a download; 0 when the total is unknown.
func partRecue(recu, total int64) int {
	if total <= 0 {
		return 0
	}
	return int(min(recu*100/total, 100))
}

// installerProgramme downloads the program, checks it, and puts it in place of exe. The settings copy must be in
// the config folder before the program is replaced: the new program keeps the member's settings from it.
func installerProgramme(exe, config string, pub serveur.Publication, suivre func(string, int)) error {
	r, err := reglages.Charger(config, exe)
	if err != nil {
		return err
	}
	if err := reglages.VerifierCopie(config); err != nil {
		return err
	}
	c, err := nouveauClient(r.Serveur, r.Acces, "")
	if err != nil {
		return err
	}
	c.Suivi = func(recu int64) { suivre("telechargement", partRecue(recu, pub.Taille)) }
	donnees, err := c.Telecharger("/api/livraison/programme?systeme="+systemeCourant(), miseajour.TailleMaxProgramme)
	if err != nil {
		return err
	}
	suivre("installation", 100)
	if err := miseajour.VerifierPublication(donnees, pub); err != nil {
		return err
	}
	staged, err := miseajour.PreparerProgramme(exe, donnees)
	if err != nil {
		return err
	}
	return miseajour.RemplacerProgramme(exe, staged)
}

// InstallerAddon installs or updates the CalimeHV addon, after a click. Only the CalimeHV folder of the game is
// written. The game must be reloaded afterwards (/reload) to read the new addon.
func (s *Service) InstallerAddon() Etat {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.maj.versions.Addon
	if !s.maj.enCours {
		s.maj.cible = "addon"
	}
	switch {
	case s.maj.enCours:
		s.maj.message = "Une mise à jour est déjà en cours."
		return s.etatLocked()
	case s.occupe:
		s.maj.message = "Attends la fin de l'envoi avant d'installer l'addon."
		return s.etatLocked()
	case !s.maj.lu || a == nil:
		s.maj.message = "Aucun addon publié pour l'instant."
		return s.etatLocked()
	case s.dossier == "":
		s.maj.erreur = true
		s.maj.message = "Le dossier du jeu n'est pas encore connu."
		return s.etatLocked()
	case s.guildeEnCours:
		s.maj.message = "Attends la fin de la mise à jour des recettes de guilde."
		return s.etatLocked()
	case s.miseAJourLocked().AddonNouvelle == "":
		s.maj.message = "L'addon CalimeHV est déjà à jour."
		return s.etatLocked()
	}
	s.maj.enCours = true
	s.maj.erreur = false
	s.maj.message = ""
	s.maj.etape, s.maj.pourcent = "telechargement", 0
	dossier, config, exe, voulu := s.dossier, s.config, s.exe, *a
	acces := s.acces
	s.mu.Unlock()

	s.signaler()

	suivre := s.suivre()
	err := installerAddon(exe, config, dossier, voulu, suivre)
	// The guild recipes follow a good install. Their failure never fails the install: it is shown in the guild part.
	var errGuilde error
	if err == nil {
		suivre("guilde", 100)
		errGuilde = guildeDepuisServeur(exe, config, dossier)
	}

	s.mu.Lock()
	s.maj.enCours = false
	if err != nil {
		s.maj.erreur = true
		s.maj.message = err.Error()
	} else {
		s.maj.recharger = true
		s.maj.message = "Addon CalimeHV installé ou mis à jour."
		s.guildeMsg, s.guildeErreur = "", false
		if errGuilde != nil {
			// The new addon may have replaced Guilde.lua: the old date no longer tells the truth.
			s.noterGuildeLocked(0)
			s.guildeMsg, s.guildeErreur = masquer(errGuilde.Error(), acces)+
				" L'addon est bien installé : clique sur « Mettre à jour les recettes de guilde » pour réessayer.", true
		} else {
			s.noterGuildeLocked(time.Now().Unix())
			s.guildeMsg, s.guildeErreur = "Recettes mises à jour. Tape /reload dans le jeu.", false
		}
	}
	return s.etatLocked()
}

// MettreAJourGuilde downloads the guild recipes and writes Guilde.lua in the addon folder, after a click.
// Only that file is written, and only when the addon is installed.
func (s *Service) MettreAJourGuilde() Etat {
	s.mu.Lock()
	switch {
	case s.guildeEnCours:
		s.guildeMsg, s.guildeErreur = "Une mise à jour des recettes de guilde est déjà en cours.", true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	case s.maj.enCours:
		s.guildeMsg, s.guildeErreur = "Attends la fin de la mise à jour de l'addon.", true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	case s.occupe:
		s.guildeMsg, s.guildeErreur = "Attends la fin de l'envoi avant de mettre à jour les recettes de guilde.", true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	case s.dossier == "":
		s.guildeMsg, s.guildeErreur = "Le dossier du jeu n'est pas encore connu.", true
		e := s.etatLocked()
		s.mu.Unlock()
		return e
	}
	s.guildeEnCours = true
	s.guildeMsg, s.guildeErreur = "", false
	dossier, config, exe, acces := s.dossier, s.config, s.exe, s.acces
	s.mu.Unlock()

	err := guildeDepuisServeur(exe, config, dossier)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.guildeEnCours = false
	if err != nil {
		s.guildeMsg, s.guildeErreur = masquer(err.Error(), acces), true
	} else {
		s.noterGuildeLocked(time.Now().Unix())
		s.guildeMsg, s.guildeErreur = "Recettes mises à jour. Tape /reload dans le jeu.", false
	}
	return s.etatLocked()
}

// noterGuildeLocked remembers when the guild recipes were last written. A failed save only loses the date after a
// restart: the recipes themselves are already written. Caller holds s.mu.
func (s *Service) noterGuildeLocked(quand int64) {
	s.prefs.GuildeDernier = quand
	_ = ecrirePrefs(s.config, s.prefs)
}

// guildeDepuisServeur reads the settings, then downloads the guild recipes and writes them. Caller holds no lock.
func guildeDepuisServeur(exe, config, dossier string) error {
	r, err := reglages.Charger(config, exe)
	if err != nil {
		return err
	}
	c, err := nouveauClient(r.Serveur, r.Acces, dossier)
	if err != nil {
		return err
	}
	return guilde.Mettre(c, dossier)
}

// masquer hides the token in a message, if it is there (it never should be).
func masquer(texte, acces string) string {
	if acces == "" {
		return texte
	}
	return strings.ReplaceAll(texte, acces, "[caché]")
}

// installerAddon downloads the addon zip, checks it, and writes its files in the CalimeHV folder.
func installerAddon(exe, config, dossier string, pub serveur.Publication, suivre func(string, int)) error {
	r, err := reglages.Charger(config, exe)
	if err != nil {
		return err
	}
	c, err := nouveauClient(r.Serveur, r.Acces, dossier)
	if err != nil {
		return err
	}
	c.Suivi = func(recu int64) { suivre("telechargement", partRecue(recu, pub.Taille)) }
	zipDonnees, err := c.Telecharger("/api/livraison/addon", miseajour.TailleMaxAddon)
	if err != nil {
		return err
	}
	suivre("installation", 100)
	if err := miseajour.VerifierPublication(zipDonnees, pub); err != nil {
		return err
	}
	fichiers, err := miseajour.LireAddon(zipDonnees)
	if err != nil {
		return err
	}
	if err := miseajour.InstallerAddon(dossier, fichiers); err != nil {
		return err
	}
	return miseajour.EcrireVersionAddon(config, pub.Version, pub.Sha256)
}

// LienAuctionator returns the official Auctionator page when Auctionator is missing from the game folder, and
// "" otherwise. Nothing is downloaded or written: the window only opens this link.
func (s *Service) LienAuctionator() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dossier == "" || dossierExiste(filepath.Join(s.dossier, "Interface", "AddOns", "Auctionator")) {
		return ""
	}
	return LienAuctionator
}

// LienSite returns the server's address, which is the public address of the site, when the settings copy in the
// config folder holds a valid one, and "" otherwise. The address is never written in the program: it comes from
// the settings. The copy is only read here (reglages.Charger may write it, so it is not used). s.config never
// changes after Nouveau, so no lock is needed; etatLocked calls this with s.mu held.
func (s *Service) LienSite() string {
	donnees, err := os.ReadFile(filepath.Join(s.config, reglages.NomFichier))
	if err != nil {
		return ""
	}
	r, err := reglages.Valider(donnees)
	if err != nil {
		return ""
	}
	adresse, err := serveur.VerifierAdresse(r.Serveur)
	if err != nil {
		return ""
	}
	return adresse
}

// nomEtape gives the French name of a step; the window translates it.
func nomEtape(cle string) string {
	switch cle {
	case envoi.EtapeLecture:
		return "Réglages du serveur"
	case envoi.EtapeJeu:
		return "Dossier du jeu et compte"
	case envoi.EtapeCases:
		return "Cases"
	case envoi.EtapePersonnages:
		return "Choix des personnages"
	case envoi.EtapeAddon:
		return "CalimeHV"
	case envoi.EtapeAuctionator:
		return "Auctionator"
	}
	return cle
}

// Rapport returns the text for « Copier le rapport » in the language of the window. It never holds the token.
func (s *Service) Rapport() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var b strings.Builder
	b.WriteString(s.t("Rapport d'envoi CalimeHV") + " " + time.Now().Format("2006-01-02 15:04") + "\n")
	for _, cle := range envoi.EtapesOrdre {
		b.WriteString(s.t(nomEtape(cle)) + " : " + s.t(s.etapes[cle]))
		if l := s.lignes[cle]; l != "" {
			b.WriteString(" - " + s.t(l))
		}
		b.WriteString("\n")
	}
	if s.message != "" {
		b.WriteString(s.t(s.message) + "\n")
	}
	texte := b.String()
	if s.acces != "" {
		texte = strings.ReplaceAll(texte, s.acces, "[caché]")
	}
	return texte
}

// Erreur reports whether the last step failed (the window then offers the report).
func (s *Service) Erreur() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.erreur
}

func lirePrefs(config string) Prefs {
	var p Prefs
	donnees, err := os.ReadFile(filepath.Join(config, NomPreferences))
	if err == nil {
		_ = json.Unmarshal(donnees, &p)
	}
	return p
}

func ecrirePrefs(config string, p Prefs) error {
	if err := os.MkdirAll(config, 0o700); err != nil {
		return fmt.Errorf("préférences : %w", err)
	}
	donnees, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return fichier.EcrireAtomique(filepath.Join(config, NomPreferences), append(donnees, '\n'), 0o600)
}
