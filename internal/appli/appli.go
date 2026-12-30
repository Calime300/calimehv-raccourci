// Package appli holds what the program window shows and does, without the window itself (so it can be tested).
// The window (main package) only calls these methods and shows the state they return.
//
// Nothing here writes into the game folder or sends anything, except Envoyer, which is started by a click.
package appli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"calimehv-raccourci/internal/envoi"
	"calimehv-raccourci/internal/fichier"
	"calimehv-raccourci/internal/i18n"
	"calimehv-raccourci/internal/jeu"
	"calimehv-raccourci/internal/reglages"
	"calimehv-raccourci/internal/serveur"
)

// NomPreferences is the file, in the config folder, that keeps the language and the game folder.
const NomPreferences = "preferences.json"

// VariableConfig is the environment variable that replaces the config folder (for tests and the demo only).
const VariableConfig = "CALIMEHV_CONFIG_DIR"

// Prefs are the choices the member made in the window. They hold no token.
type Prefs struct {
	Langue     string `json:"langue"`
	DossierJeu string `json:"dossier_jeu"`
}

// PersonneVue is one character line of the window.
type PersonneVue struct {
	Cle        string `json:"cle"`
	Nom        string `json:"nom"`
	Royaume    string `json:"royaume"`
	Coche      bool   `json:"coche"`
	DansCompte bool   `json:"dansCompte"`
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
	Rechargement  bool           `json:"rechargement"`
	DernierEnvoi  int64          `json:"dernierEnvoi"`
	Boites        serveur.Boites `json:"boites"`
	Personnages   []PersonneVue  `json:"personnages"`
	Etapes        []EtapeVue     `json:"etapes"`
}

// Service keeps the state of the window between two calls.
type Service struct {
	mu           sync.Mutex
	exe          string
	config       string
	prefs        Prefs
	lu           bool
	apercu       envoi.Apercu
	acces        string // kept to hide it from the report; never shown
	dossier      string // game folder found or chosen; never shown in the report
	etapes       map[string]string
	lignes       map[string]string
	occupe       bool
	erreur       bool
	message      string // French, translated on output
	rechargement bool
	rapport      []string
	dernier      int64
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
	s := &Service{exe: exe, config: config, etapes: map[string]string{}, lignes: map[string]string{}}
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
	s.rechargement = false
	s.message = ""
	s.etapes = map[string]string{}
	s.lignes = map[string]string{}
	s.rapport = nil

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
	if s.dossier == "" {
		s.message = "Le programme ne sait pas trouver le dossier du jeu."
		return s.etatLocked()
	}
	ap, err := envoi.Preparer(c, envoi.Options{DossierJeu: s.dossier, DossierEtat: s.config})
	s.apercu = ap
	s.etapes = ap.Etapes
	s.lignes = ap.Lignes
	if err != nil {
		s.erreur = true
		if s.etapes[envoi.EtapeLecture] == envoi.EtatEchec {
			s.message = err.Error() // the server, not the game folder
			return s.etatLocked()
		}
		s.message = "Ce programme n'a pas pu lire le dossier du jeu. Choisis-le à la main."
		s.lignes[envoi.EtapeJeu] = err.Error()
		return s.etatLocked()
	}
	s.lu = true
	s.dernier = ap.DernierEnvoi
	s.message = "Réglages du programme et dossier du jeu lus. Rien n'a été écrit ni envoyé."
	return s.etatLocked()
}

// trouverDossier returns the game folder: the one remembered, else the one found in the usual places.
// It returns "" when none is found. Nothing is written.
func (s *Service) trouverDossier() string {
	if s.prefs.DossierJeu != "" {
		if _, err := jeu.ChercherDossier([]string{s.prefs.DossierJeu}); err == nil {
			return s.prefs.DossierJeu
		}
	}
	trouve, err := jeu.ChercherDossier(jeu.CheminsParDefaut())
	if err != nil {
		return ""
	}
	return trouve
}

// ChoisirDossier remembers the folder the member picked (the one that holds WTF, or its parent) and reads again.
func (s *Service) ChoisirDossier(chemin string) Etat {
	trouve, err := jeu.ChercherDossier([]string{chemin})
	if err != nil {
		s.mu.Lock()
		s.message = "Choisis le dossier du jeu (celui qui contient WTF)."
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

// Envoyer starts one send in the background after a click. boites and coches are the window's values; a
// character is listed only when its checkbox changed. notifier is called at each change of state. It returns
// false (and a message) when a send is already running or the game folder is not known.
func (s *Service) Envoyer(boites serveur.Boites, coches map[string]bool, notifier func()) (bool, Etat) {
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
	s.rechargement = false
	s.message = ""
	s.rapport = nil
	s.etapes = map[string]string{}
	s.lignes = map[string]string{}
	dossier, config, acces := s.dossier, s.config, s.acces
	s.mu.Unlock()

	go func() {
		rap, err := s.executer(boites, coches, dossier, config, acces, notifier)
		s.mu.Lock()
		s.occupe = false
		s.rapport = rap.Lignes
		s.rechargement = rap.ChoixLuaEcrit
		if err != nil {
			s.erreur = true
			s.message = "Rien n'a été envoyé. Corrige le problème, puis clique sur « Envoyer » pour recommencer."
		} else {
			s.dernier = time.Now().Unix()
			s.message = "Envoi terminé."
		}
		s.mu.Unlock()
		notifier()
	}()
	return true, s.Etat()
}

// executer runs envoi.Envoyer with the progress sent to the window.
func (s *Service) executer(boites serveur.Boites, coches map[string]bool, dossier, config, acces string,
	notifier func()) (envoi.Rapport, error) {
	r, err := reglages.Charger(config, s.exe)
	if err != nil {
		return envoi.Rapport{}, err
	}
	c, err := serveur.Nouveau(r.Serveur, r.Acces)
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
	opts := envoi.Options{DossierJeu: dossier, DossierEtat: config, BoitesVoulues: &boites, ChoixVoulus: coches}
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
		Rechargement:  s.rechargement,
		DernierEnvoi:  s.dernier,
		Message:       s.t(s.message),
	}
	if s.lu {
		e.Boites = s.apercu.Boites
		for _, p := range s.apercu.Personnages {
			e.Personnages = append(e.Personnages, PersonneVue{
				Cle: p.Cle, Nom: p.Nom, Royaume: p.Royaume, Coche: p.Coche, DansCompte: p.DansCompte,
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
	return e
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
	case envoi.EtapeChoixLua:
		return "Choix.lua"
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
