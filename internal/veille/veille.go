// Package veille opens CalimeHV when WoW starts and closes it when WoW is closed.
//
// Two parts work together:
//   - the watch (`CalimeHV.exe --veille`): a small process with no window, started with Windows. It looks at the
//     list of running programs every few seconds and starts the window when WoW goes from closed to open;
//   - the window: when the box is ticked and the window has seen WoW open, it closes itself after WoW is closed,
//     once nothing is being sent, updated or written, and only if the last send did not fail.
//
// Only the list of running programs is read. The game's memory is never read, and nothing is written in the
// game folder. This file holds the logic alone (no Windows calls), so the tests can run anywhere; the calls to
// Windows are in veille_windows.go (and veille_autre.go on other systems).
package veille

import (
	"path/filepath"
	"strings"
	"time"

	"calimehv-raccourci/internal/demarrage"
)

// NomProcessusWow is the game's program file name. Its letter case does not matter.
const NomProcessusWow = "Wow.exe"

// NomMutexVeille is the named mutex held by the running watch: only one watch runs at a time.
const NomMutexVeille = "CalimeHV-Veille"

// NomMutexFenetre is the named mutex held by a running window: the watch does not open a second one.
const NomMutexFenetre = "CalimeHV-Fenetre"

// IntervalleVeille is how often the watch looks at WoW and at its own program file.
const IntervalleVeille = 5 * time.Second

// IntervalleFermeture is how often the window looks at WoW while the box is ticked.
const IntervalleFermeture = 2 * time.Second

// DelaiFermeture is how long WoW must stay closed before the window may close. The game rewrites its saved files
// when it closes; the automatic send needs two equal checks (a few seconds) to see them, so this delay covers it.
const DelaiFermeture = 10 * time.Second

// Processus is one running program, as the system lists it.
type Processus struct {
	Nom    string // file name, for example "Wow.exe"
	Chemin string // full path of the program file; "" when it cannot be read
}

// WowDansListe tells whether WoW runs, from the list of running programs. dossierJeu is the game folder remembered
// in preferences.json ("" when none): when it is set and the path of the program is known, the program must be in
// that folder. Otherwise the file name is enough.
func WowDansListe(liste []Processus, dossierJeu string) bool {
	for _, p := range liste {
		if !strings.EqualFold(p.Nom, NomProcessusWow) {
			continue
		}
		if dossierJeu == "" || p.Chemin == "" {
			return true
		}
		if strings.EqualFold(filepath.Clean(filepath.Dir(p.Chemin)), filepath.Clean(dossierJeu)) {
			return true
		}
	}
	return false
}

// Lance tells whether the window must start now. It starts only when WoW was closed on the last check and is open
// on this one. The first check only sets the reference: a WoW that is already open then opens no window.
func Lance(premierTour, etaitOuvert, estOuvert bool) bool {
	return !premierTour && !etaitOuvert && estOuvert
}

// Empreinte is what the stats tell of the program file. The file itself is never opened.
type Empreinte struct {
	Present bool
	Taille  int64
	Date    int64 // time of the last write, in nanoseconds
}

// Remplace tells whether the program file was replaced (a new size or a new date). A missing file is not a change
// yet: during an update the file may be absent for a moment.
func Remplace(ref, now Empreinte) bool {
	return ref.Present && now.Present && (now.Taille != ref.Taille || now.Date != ref.Date)
}

// VeilleDeps are the calls the watch makes. The real ones are in veille_windows.go; tests replace them.
type VeilleDeps struct {
	Actif          func() bool      // the value is still in the Run key
	Empreinte      func() Empreinte // stats of the program file now
	WowOuvert      func() bool      // WoW runs now
	FenetreOuverte func() bool      // a window of CalimeHV is open
	Lancer         func()           // starts the window (no argument)
	Liberer        func()           // gives back the single-watch mutex
	Relancer       func()           // starts the new watch (with --veille), after Liberer
	Attendre       func(time.Duration)
}

// BoucleVeille runs the watch until the value leaves the Run key (then it returns), or until the program file is
// replaced by an update: then it gives back its mutex, starts the new watch and returns.
func BoucleVeille(d VeilleDeps, ref Empreinte) {
	premier := true
	etaitOuvert := false
	for {
		if !d.Actif() {
			return
		}
		if Remplace(ref, d.Empreinte()) {
			d.Liberer()
			d.Relancer()
			return
		}
		ouvert := d.WowOuvert()
		if Lance(premier, etaitOuvert, ouvert) && !d.FenetreOuverte() {
			d.Lancer()
		}
		premier = false
		etaitOuvert = ouvert
		d.Attendre(IntervalleVeille)
	}
}

// EtatFermeture is what the window knows when it decides whether to close.
type EtatFermeture struct {
	CaseCochee     bool          // the box « Ouvrir et fermer avec WoW » is ticked
	VuOuvert       bool          // this window has seen WoW open
	WowOuvert      bool          // WoW is open now
	Ferme          time.Duration // how long WoW has been closed (0 while open)
	PretPourFermer bool          // no send, update or guild step running, no change waiting to be sent
	EchecEnvoi     bool          // the last send failed: the member must see the error
}

// DoitFermer tells whether the window closes now. Every condition is needed: a window that never saw WoW open
// stays (for example one opened by hand), and so does one whose last send failed.
func DoitFermer(e EtatFermeture) bool {
	return e.CaseCochee && e.VuOuvert && !e.WowOuvert && e.Ferme >= DelaiFermeture &&
		e.PretPourFermer && !e.EchecEnvoi
}

// FermetureDeps are the calls the window's watch makes. The real ones are wired in main.go; tests replace them.
type FermetureDeps struct {
	Case           func() bool // the box is ticked (the value is in the Run key)
	WowOuvert      func() bool
	PretPourFermer func() bool
	EchecEnvoi     func() bool
	Quitter        func() // closes the window
	Attendre       func(time.Duration)
	Maintenant     func() time.Time
}

// SurveillerFermeture runs in the window, in its own goroutine. It checks WoW every IntervalleFermeture and calls
// Quitter once DoitFermer says so, then returns. It never closes the window on its own otherwise.
func SurveillerFermeture(d FermetureDeps) {
	vuOuvert := false
	var fermeDepuis time.Time
	for {
		ouvert := d.WowOuvert()
		now := d.Maintenant()
		var ferme time.Duration
		if ouvert {
			vuOuvert = true
			fermeDepuis = time.Time{}
		} else {
			if fermeDepuis.IsZero() {
				fermeDepuis = now
			}
			ferme = now.Sub(fermeDepuis)
		}
		if DoitFermer(EtatFermeture{
			CaseCochee:     d.Case(),
			VuOuvert:       vuOuvert,
			WowOuvert:      ouvert,
			Ferme:          ferme,
			PretPourFermer: d.PretPourFermer(),
			EchecEnvoi:     d.EchecEnvoi(),
		}) {
			d.Quitter()
			return
		}
		d.Attendre(IntervalleFermeture)
	}
}

// ArgumentVeille is the argument that starts the watch. It is the same text as in the Run key.
const ArgumentVeille = demarrage.ArgumentVeille
