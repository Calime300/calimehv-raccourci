package appli

// Automatic send: while the program is open, a rewrite of the game's saved files (/reload or logout) sends the
// data by itself. Only the stats of the two files are read (size and time of the last write); the files are
// never opened for writing, and nothing is written in the game folder.
//
// The rules, for one account folder:
//   - the first observation is the baseline: nothing is sent;
//   - a change is sent once the files read the same on two consecutive checks (the game may still be writing);
//   - a change met while a send or an update runs is kept, and sent on a later check;
//   - a failed send is not retried in a loop: the next rewrite or the « Envoyer » button retries;
//   - with the automatic send off, the baseline follows the files, so turning it on later sends nothing old.

import (
	"os"
	"path/filepath"
	"time"

	"calimehv-raccourci/internal/jeu"
)

// IntervalleSurveillance is how often the game's saved files are looked at while the program is open.
const IntervalleSurveillance = 2 * time.Second

// fichiersSurveilles are the SavedVariables files of the account that the program watches.
var fichiersSurveilles = [2]string{"CalimeHV.lua", "Auctionator.lua"}

// empreinte is what the stats tell of one file. The file itself is never opened.
type empreinte struct {
	present bool
	taille  int64
	mtime   int64 // time of the last write, in nanoseconds
}

// empreintes holds the stats of all watched files, in the order of fichiersSurveilles.
type empreintes [2]empreinte

// surveillance is the state kept between two checks. It is protected by Service.mu.
type surveillance struct {
	cle     string     // account folder watched ("" when none yet)
	connue  bool       // the baseline was taken
	ref     empreintes // files as last sent, or as the baseline
	prev    empreintes // files as the previous check saw them
	attente bool       // a change is confirmed and waits for a free moment to be sent
}

// lireEmpreintes reads the stats of the watched files of one SavedVariables folder.
func lireEmpreintes(dossierSV string) empreintes {
	var e empreintes
	for i, nom := range fichiersSurveilles {
		info, err := os.Stat(filepath.Join(dossierSV, nom))
		if err != nil {
			continue // absent: present stays false
		}
		e[i] = empreinte{present: true, taille: info.Size(), mtime: info.ModTime().UnixNano()}
	}
	return e
}

// VerifierSurveillance does ONE check of the game's saved files, without waiting. notifier is given to Envoyer
// when a send starts. It returns true when this check started a send. Nothing happens when no game folder or no
// account is known yet.
func (s *Service) VerifierSurveillance(notifier func()) bool {
	s.mu.Lock()
	dossier, compte, choisi := s.dossier, s.apercu.Compte, s.prefs.Compte
	s.mu.Unlock()
	if dossier == "" {
		return false
	}
	if compte == "" {
		// The first read did not get as far as the account (server unreachable, CalimeHV.lua not created yet):
		// watch the account the member chose, or the only one. Nothing inside an unchosen account is looked at.
		nom, _, err := jeu.ChoisirCompte(dossier, "", choisi)
		if err != nil {
			return false
		}
		compte = nom
	}
	cle := dossier + "\x00" + compte
	now := lireEmpreintes(jeu.DossierSavedVariables(jeu.DossierCompte(dossier, compte)))

	s.mu.Lock()
	lancer, ancien := s.decider(cle, now)
	s.mu.Unlock()
	if !lancer {
		return false
	}
	return s.lancerEnvoiAuto(ancien, notifier)
}

// decider decides, from the stats of this check, whether a send must start now. It returns the baseline the send
// replaces. Caller holds s.mu.
func (s *Service) decider(cle string, now empreintes) (bool, empreintes) {
	v := &s.surveillance
	if v.cle != cle {
		*v = surveillance{cle: cle}
	}
	prev := v.prev
	v.prev = now

	if !s.envoiAutoLocked() {
		// Off: nothing is sent, and the baseline follows the files so that turning it on sends nothing old.
		v.connue = true
		v.ref = now
		v.attente = false
		return false, empreintes{}
	}
	if !v.connue {
		// First observation of this account: the baseline.
		v.connue = true
		v.ref = now
		return false, empreintes{}
	}
	if now == v.ref {
		v.attente = false // same as the last send or the baseline
		return false, empreintes{}
	}
	if now != prev {
		return false, empreintes{} // still changing: look again on the next check
	}
	// Changed, and the same on two consecutive checks.
	v.attente = true
	if s.occupe || s.maj.enCours {
		return false, empreintes{} // keep the change pending
	}
	ancien := v.ref
	v.ref = now
	v.attente = false
	return true, ancien
}

// lancerEnvoiAuto starts the send for a confirmed change. The state is read again first when the first read
// failed. Nothing is held while calling Rafraichir or Envoyer, since both lock s.mu.
func (s *Service) lancerEnvoiAuto(ancien empreintes, notifier func()) bool {
	s.mu.Lock()
	lu := s.lu
	s.mu.Unlock()
	if !lu {
		s.Rafraichir()
		notifier()
		s.mu.Lock()
		lu = s.lu
		s.mu.Unlock()
		if !lu {
			// Nothing was sent: the window must not close by itself, so the member sees why.
			s.mu.Lock()
			s.echecEnvoi = true
			s.mu.Unlock()
			return false // the window keeps the real reason; the next rewrite or « Réessayer » tries again
		}
	}
	if ok, _ := s.Envoyer(notifier); ok {
		return true
	}
	// Refused. If a send is running (a click started it meanwhile), keep the change for a later check.
	// Otherwise (the game folder is still unknown) it is dropped: the « Envoyer » button retries.
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.occupe {
		s.surveillance.ref = ancien
		s.surveillance.attente = true
	}
	return false
}

// Surveiller checks the game's saved files every IntervalleSurveillance, for as long as the program runs.
// main.go starts it once, in its own goroutine.
func (s *Service) Surveiller(notifier func()) {
	t := time.NewTicker(IntervalleSurveillance)
	defer t.Stop()
	for range t.C {
		s.VerifierSurveillance(notifier)
	}
}

// envoiAutoLocked tells whether the automatic send is on. No saved choice means on. Caller holds s.mu.
func (s *Service) envoiAutoLocked() bool {
	return s.prefs.EnvoiAuto == nil || *s.prefs.EnvoiAuto
}

// ChangerEnvoiAuto turns the automatic send on or off and remembers the choice on this PC. Nothing is sent by this
// call, and no game data is read or written.
func (s *Service) ChangerEnvoiAuto(actif bool) Etat {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefs := s.prefs
	prefs.EnvoiAuto = &actif
	if err := ecrirePrefs(s.config, prefs); err != nil {
		s.message = "Impossible de mémoriser le réglage de l'envoi automatique."
		s.erreur = true
		return s.etatLocked()
	}
	s.prefs = prefs
	return s.etatLocked()
}
