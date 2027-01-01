//go:build windows

package veille

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"calimehv-raccourci/internal/demarrage"
)

// synchroniser is the access right needed to ask whether a named mutex exists.
const synchroniser = 0x00100000

// Existe tells whether a named mutex exists, so whether its owner (the watch or a window) still runs.
func Existe(nom string) bool {
	p, err := windows.UTF16PtrFromString(nom)
	if err != nil {
		return false
	}
	h, err := windows.OpenMutex(synchroniser, false, p)
	if err != nil {
		return false
	}
	_ = windows.CloseHandle(h)
	return true
}

// prendreMutex creates a named mutex and keeps it. ok is false when another one already holds that name.
func prendreMutex(nom string) (windows.Handle, bool) {
	p, err := windows.UTF16PtrFromString(nom)
	if err != nil {
		return 0, false
	}
	h, err := windows.CreateMutex(nil, false, p)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return h, false
	}
	if err != nil {
		return 0, false
	}
	return h, true
}

// Lancer starts the program detached (it keeps running when the watch ends) and does not wait for it.
func Lancer(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Assurer starts the watch if none runs. Called when the box is ticked and at each start with the box ticked.
func Assurer(exe string) {
	if !Existe(NomMutexVeille) {
		_ = Lancer(exe, ArgumentVeille)
	}
}

// TenirFenetre marks the window as open, so the watch opens no second one. The mutex is kept until the program
// closes. Called once, at the start of the window.
func TenirFenetre() {
	_, _ = prendreMutex(NomMutexFenetre)
}

// ExecuterVeille runs the watch (CalimeHV.exe --veille). It returns at once when another watch runs, when the value
// leaves the Run key, or after it started the new program file following an update. dossierJeu gives the game
// folder remembered in preferences.json; it is read again at each check.
func ExecuterVeille(exe string, dossierJeu func() string) {
	h, ok := prendreMutex(NomMutexVeille)
	if !ok {
		_ = windows.CloseHandle(h)
		return
	}
	libere := false
	liberer := func() {
		if !libere {
			libere = true
			_ = windows.CloseHandle(h)
		}
	}
	defer liberer()

	BoucleVeille(VeilleDeps{
		Actif: func() bool {
			actif, err := demarrage.Actif()
			return err != nil || actif // a read error keeps the watch running
		},
		Empreinte:      func() Empreinte { return empreinteFichier(exe) },
		WowOuvert:      func() bool { return WowOuvert(dossierJeu()) },
		FenetreOuverte: func() bool { return Existe(NomMutexFenetre) },
		Lancer:         func() { _ = Lancer(exe) },
		Liberer:        liberer,
		Relancer:       func() { _ = Lancer(exe, ArgumentVeille) },
		Attendre:       time.Sleep,
	}, empreinteFichier(exe))
}

// empreinteFichier reads the stats of the program file. The file is not opened.
func empreinteFichier(exe string) Empreinte {
	info, err := os.Stat(exe)
	if err != nil {
		return Empreinte{}
	}
	return Empreinte{Present: true, Taille: info.Size(), Date: info.ModTime().UnixNano()}
}

// WowOuvert tells whether WoW runs, from the list of running programs (see WowDansListe).
func WowOuvert(dossierJeu string) bool {
	return WowDansListe(listeProcessusWow(), dossierJeu)
}

// listeProcessusWow lists the running programs named like WoW, with their paths when they can be read.
func listeProcessusWow() []Processus {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)

	var liste []Processus
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	err = windows.Process32First(snap, &e)
	for err == nil {
		nom := windows.UTF16ToString(e.ExeFile[:])
		if strings.EqualFold(nom, NomProcessusWow) {
			liste = append(liste, Processus{Nom: nom, Chemin: cheminProcessus(e.ProcessID)})
		}
		err = windows.Process32Next(snap, &e)
	}
	return liste
}

// cheminProcessus returns the full path of a program, or "" when it cannot be read.
func cheminProcessus(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_PATH*4)
	taille := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &taille); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:taille])
}
