// Program window of CalimeHV. The window is a Wails v2 app with a static page (frontend/dist, plain HTML and
// JavaScript). The logic lives in internal/appli; this file only connects the page to it. The data is sent by a
// click on « Envoyer », or by itself while the window is open and the automatic send is on (a /reload or logout).
package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"calimehv-raccourci/internal/appli"
	"calimehv-raccourci/internal/demarrage"
	"calimehv-raccourci/internal/i18n"
	"calimehv-raccourci/internal/veille"
)

// frontendFiles holds the static page (HTML, CSS and JS: no npm, no external resource).
//
//go:embed frontend/dist
var frontendFiles embed.FS

// Version is the program's version. build.sh and build-mac.sh set it at build time with
// -ldflags "-X main.Version=...". A program built without it says "dev".
var Version = "dev"

// App is the object the page calls. Each method is a thin call to internal/appli.
type App struct {
	ctx    context.Context
	svc    *appli.Service
	config string // config folder: holds preferences.json (the game folder the watch looks for)
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// While the window is open, a rewrite of the game's saved files sends the data by itself (see
	// internal/appli/surveillance.go). Started once; it stops when the program closes.
	go a.svc.Surveiller(a.notifier)
	// With the box "open and close with WoW" ticked, the window closes after WoW is closed (see internal/veille).
	go veille.SurveillerFermeture(a.fermeture())
}

// fermeture gives the window's close watch the calls it needs. Each one only reads.
func (a *App) fermeture() veille.FermetureDeps {
	return veille.FermetureDeps{
		Case: a.svc.WowCoche,
		WowOuvert: func() bool {
			return veille.WowOuvert(appli.DossierJeuMemorise(a.config))
		},
		PretPourFermer: a.svc.PretPourFermer,
		EchecEnvoi:     a.svc.EchecEnvoi,
		Quitter: func() {
			if a.ctx != nil {
				runtime.Quit(a.ctx)
			}
		},
		Attendre:   time.Sleep,
		Maintenant: time.Now,
	}
}

// notifier tells the page that the state changed (a step moved, the send ended).
func (a *App) notifier() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "maj")
	}
}

// Etat returns the state of the window.
func (a *App) Etat() appli.Etat {
	return a.svc.Etat()
}

// Rafraichir reads the settings, the game folder and the account again. It sends and writes nothing.
func (a *App) Rafraichir() appli.Etat {
	return a.svc.Rafraichir()
}

// ChoisirDossier asks for the game folder with the system dialog, then remembers it.
func (a *App) ChoisirDossier() appli.Etat {
	titre := i18n.Traduire("Choisis le dossier _forever_ de World of Warcraft.", a.svc.Etat().Langue)
	dossier, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: titre})
	if err != nil || dossier == "" {
		return a.svc.Etat()
	}
	return a.svc.ChoisirDossier(dossier)
}

// ChoisirCompte remembers the game account folder the member picked from the list shown in the window.
func (a *App) ChoisirCompte(nom string) appli.Etat {
	return a.svc.ChoisirCompte(nom)
}

// DefinirLangue changes the language of the window and remembers it.
func (a *App) DefinirLangue(langue string) appli.Etat {
	e, err := a.svc.DefinirLangue(langue)
	if err != nil {
		log.Printf("langue non enregistrée")
	}
	return e
}

// Envoyer starts one send after the main click. Only the game data is sent.
func (a *App) Envoyer() appli.Etat {
	_, e := a.svc.Envoyer(a.notifier)
	return e
}

// ChangerEnvoiAuto turns the automatic send on or off (a choice of this PC, remembered). Nothing is sent by it.
func (a *App) ChangerEnvoiAuto(actif bool) appli.Etat {
	return a.svc.ChangerEnvoiAuto(actif)
}

// ChangerWow turns "open and close with WoW" on or off (off by default). Only the registry value of this program
// changes, and the watch starts when it is turned on; nothing is sent.
func (a *App) ChangerWow(actif bool) appli.Etat {
	return a.svc.ChangerWow(actif)
}

// ActualiserReglages reads the boxes and characters again (focus, every 30 s). Nothing is written.
func (a *App) ActualiserReglages() appli.Etat {
	return a.svc.ActualiserReglages()
}

// ChangerCase saves one box at once after a click on it. nom is the box's name.
func (a *App) ChangerCase(nom string, coche bool) appli.Etat {
	return a.svc.ChangerCase(nom, coche)
}

// ChangerPersonnage saves one character's checkbox at once after a click on it. cle is its key.
func (a *App) ChangerPersonnage(cle string, coche bool) appli.Etat {
	return a.svc.ChangerPersonnage(cle, coche)
}

// MettreAJourProgramme replaces this program by the published one. Called after the member's click.
func (a *App) MettreAJourProgramme() appli.Etat {
	return a.svc.MettreAJourProgramme()
}

// InstallerAddon installs or updates the CalimeHV addon. Called after the member's click.
func (a *App) InstallerAddon() appli.Etat {
	return a.svc.InstallerAddon()
}

// MettreAJourGuilde writes the guild recipes into the addon folder. Called after the member's click only.
func (a *App) MettreAJourGuilde() appli.Etat {
	return a.svc.MettreAJourGuilde()
}

// OuvrirAuctionator opens the official Auctionator page in the browser, only when Auctionator is missing.
// Nothing is downloaded. It returns false when there is no link to open.
func (a *App) OuvrirAuctionator() bool {
	lien := a.svc.LienAuctionator()
	if lien == "" || a.ctx == nil {
		return false
	}
	runtime.BrowserOpenURL(a.ctx, lien)
	return true
}

// CopierRapport copies the report (never the token) to the clipboard.
func (a *App) CopierRapport() bool {
	err := runtime.ClipboardSetText(a.ctx, a.svc.Rapport())
	return err == nil
}

// modeVeille tells whether the program was started as the watch (CalimeHV.exe --veille).
func modeVeille() bool {
	for _, a := range os.Args[1:] {
		if a == demarrage.ArgumentVeille {
			return true
		}
	}
	return false
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal("chemin du programme introuvable")
	}
	config, err := appli.DossierConfig()
	if err != nil {
		log.Fatal("dossier de configuration introuvable")
	}
	// The watch has no window and reads nothing but the Run key and the list of running programs. It is handled
	// before anything else: no settings are read, nothing is sent, and the game is not touched.
	if modeVeille() {
		veille.ExecuterVeille(exe, func() string { return appli.DossierJeuMemorise(config) })
		return
	}
	page, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}

	app := &App{svc: appli.Nouveau(exe, config, langueSysteme()), config: config}
	app.svc.DefinirVersion(Version)
	// A program that is set to open with WoW may have been moved, downloaded again or be an older version: its value
	// is written again, and the watch starts if it does not run.
	if err := app.svc.RafraichirDemarrage(); err != nil {
		log.Printf("ouverture avec WoW non mise à jour")
	}
	// This window marks itself open, so the watch does not open a second one.
	veille.TenirFenetre()
	err = wails.Run(&options.App{
		Title:     "CalimeHV",
		Width:     760,
		Height:    820,
		MinWidth:  560,
		MinHeight: 520,
		AssetServer: &assetserver.Options{
			Assets: page,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
