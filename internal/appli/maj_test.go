package appli

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"calimehv-raccourci/internal/reglages"
	"calimehv-raccourci/internal/serveur"
)

// faireServeurMaj answers like the server for the updates: versions, the program and the addon zip.
// It records the paths it was asked for (never the token).
func faireServeurMaj(t *testing.T, versions string, programme, addon []byte, demandes *[]string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+jetonTest {
			http.Error(w, `{"error":"Jeton absent."}`, http.StatusUnauthorized)
			return
		}
		*demandes = append(*demandes, r.URL.Path)
		switch r.URL.Path {
		case "/api/envoi/reglages":
			_ = json.NewEncoder(w).Encode(serveur.Reglages{Format: 1, NomBnet: "Alina"})
		case "/api/livraison/versions":
			_, _ = w.Write([]byte(versions))
		case "/api/livraison/programme":
			_, _ = w.Write(programme)
		case "/api/livraison/addon":
			_, _ = w.Write(addon)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func sommeHex(donnees []byte) string {
	s := sha256.Sum256(donnees)
	return hex.EncodeToString(s[:])
}

// versionsJSON builds the server's answer of /api/livraison/versions. A nil program or addon is left out.
func versionsJSON(programme []byte, versionProgramme string, addon []byte, versionAddon string) string {
	v := map[string]any{"programme": map[string]any{}}
	if programme != nil {
		v["programme"] = map[string]any{"windows": map[string]any{
			"version": versionProgramme, "sha256": sommeHex(programme), "taille": len(programme)}}
	}
	if addon != nil {
		v["addon"] = map[string]any{"version": versionAddon, "sha256": sommeHex(addon), "taille": len(addon)}
	}
	donnees, _ := json.Marshal(v)
	return string(donnees)
}

// zipAddon makes an addon zip from name/content pairs (names as written in the zip).
func zipAddon(t *testing.T, fichiers map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for nom, contenu := range fichiers {
		f, err := w.Create(nom)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(contenu)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// faireExe writes the running program (exe) in a temp folder, and returns its path.
func faireExe(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "CalimeHV.exe")
	if err := os.WriteFile(exe, []byte("ancien programme"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

// contenuJeu lists every file of the game folder with its content, to check what an update wrote.
func contenuJeu(t *testing.T, jeu string) map[string]string {
	t.Helper()
	res := map[string]string{}
	err := filepath.WalkDir(jeu, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		donnees, err := os.ReadFile(chemin)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(jeu, chemin)
		res[filepath.ToSlash(rel)] = string(donnees)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestMiseAJourProgrammeVersionEgaleRienNeSeTelecharge(t *testing.T) {
	var demandes []string
	srv := faireServeurMaj(t, versionsJSON([]byte("NOUVEAU"), "1.2.0", nil, ""), []byte("NOUVEAU"), nil, &demandes)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	exe := faireExe(t)

	s := Nouveau(exe, config, "fr-FR")
	s.DefinirVersion("1.2.0")
	s.prefs.DossierJeu = faireJeu(t)
	e := s.Rafraichir()
	if e.MiseAJour.ProgrammeNouvelle != "" {
		t.Errorf("version égale : aucune mise à jour ne doit être proposée")
	}
	e = s.MettreAJourProgramme()
	for _, p := range demandes {
		if p == "/api/livraison/programme" {
			t.Errorf("le programme a été téléchargé alors que la version est la même")
		}
	}
	if got, _ := os.ReadFile(exe); string(got) != "ancien programme" {
		t.Errorf("le programme a été remplacé")
	}
	if e.MiseAJour.Erreur {
		t.Errorf("pas d'erreur attendue : %q", e.MiseAJour.Message)
	}
}

// The window is told each step of an update, and which of the two updates the message is about.
func TestMiseAJourProgrammeAnnonceSesEtapes(t *testing.T) {
	var demandes []string
	nouveau := []byte("NOUVEAU PROGRAMME")
	srv := faireServeurMaj(t, versionsJSON(nouveau, "1.3.0", nil, ""), nouveau, nil, &demandes)
	defer srv.Close()

	s := Nouveau(faireExe(t), faireConfig(t, srv.URL), "fr-FR")
	s.DefinirVersion("1.2.0")
	s.prefs.DossierJeu = faireJeu(t)
	s.Rafraichir()
	var etapes []string
	s.DefinirNotifieur(func() {
		v := s.Etat().MiseAJour
		if v.Occupe && v.Cible == "programme" && (len(etapes) == 0 || etapes[len(etapes)-1] != v.Etape) {
			etapes = append(etapes, v.Etape)
		}
	})
	v := s.MettreAJourProgramme().MiseAJour
	if v.Cible != "programme" || v.ProgrammeInstalle != "1.3.0" || v.Erreur {
		t.Errorf("fin inattendue : %+v", v)
	}
	if got := strings.Join(etapes, " "); got != "telechargement installation" {
		t.Errorf("étapes annoncées : %q", got)
	}
}

func TestMiseAJourProgrammeGardeLesReglages(t *testing.T) {
	var demandes []string
	nouveau := []byte("NOUVEAU PROGRAMME")
	srv := faireServeurMaj(t, versionsJSON(nouveau, "1.3.0", nil, ""), nouveau, nil, &demandes)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	exe := faireExe(t)

	s := Nouveau(exe, config, "fr-FR")
	s.DefinirVersion("1.2.0")
	s.prefs.DossierJeu = faireJeu(t)
	if e := s.Rafraichir(); e.MiseAJour.ProgrammeNouvelle != "1.3.0" {
		t.Fatalf("mise à jour attendue : %+v", e.MiseAJour)
	}
	e := s.MettreAJourProgramme()
	if e.MiseAJour.Erreur {
		t.Fatalf("erreur : %q", e.MiseAJour.Message)
	}
	// The installed program is the published file, byte for byte (same sha256).
	got, err := os.ReadFile(exe)
	if err != nil || !bytes.Equal(got, nouveau) || sommeHex(got) != sommeHex(nouveau) {
		t.Fatalf("le nouveau programme n'est pas en place, ou pas identique au publié : %v", err)
	}
	// Its settings come from the copy in the config folder, which the update kept.
	r, err := reglages.Charger(config, exe)
	if err != nil || r.Acces != jetonTest || r.Serveur != srv.URL {
		t.Errorf("réglages du membre non gardés : %v %+v", err, r)
	}
	if ancien, err := os.ReadFile(exe + ".ancien"); err != nil || string(ancien) != "ancien programme" {
		t.Errorf("l'ancien programme n'est pas gardé pour le retour arrière")
	}
	if e.MiseAJour.ProgrammeNouvelle != "" {
		t.Errorf("la mise à jour ne doit plus être proposée après l'installation")
	}
}

func TestMiseAJourProgrammeEmpreinteFausseRefusee(t *testing.T) {
	var demandes []string
	annonce := []byte("NOUVEAU PROGRAMME")
	srv := faireServeurMaj(t, versionsJSON(annonce, "1.3.0", nil, ""), []byte("AUTRE CHOSE"), nil, &demandes)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	exe := faireExe(t)

	s := Nouveau(exe, config, "fr-FR")
	s.DefinirVersion("1.2.0")
	s.prefs.DossierJeu = faireJeu(t)
	s.Rafraichir()
	e := s.MettreAJourProgramme()
	if !e.MiseAJour.Erreur {
		t.Errorf("un fichier différent de l'annonce doit être refusé")
	}
	if got, _ := os.ReadFile(exe); string(got) != "ancien programme" {
		t.Errorf("le programme a été remplacé malgré l'empreinte fausse")
	}
	if _, err := os.Stat(exe + ".nouveau"); !os.IsNotExist(err) {
		t.Errorf("un fichier « nouveau » est resté")
	}
}

// A zip with a path outside CalimeHV is refused: the game folder does not change at all.
func TestInstallerAddonZipRefuseNeRienEcrit(t *testing.T) {
	var demandes []string
	zipMauvais := zipAddon(t, map[string]string{
		"CalimeHV/CalimeHV.toc": "## Title: CalimeHV",
		"CalimeHV/../evil.lua":  "print('x')",
	})
	srv := faireServeurMaj(t, versionsJSON(nil, "", zipMauvais, "1.0"), nil, zipMauvais, &demandes)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	jeu := faireJeu(t)

	s := Nouveau(faireExe(t), config, "fr-FR")
	s.prefs.DossierJeu = jeu
	s.Rafraichir()
	avant := contenuJeu(t, jeu)
	e := s.InstallerAddon()
	if !e.MiseAJour.Erreur {
		t.Errorf("un zip refusé doit être signalé")
	}
	if apres := contenuJeu(t, jeu); !reflect.DeepEqual(apres, avant) {
		t.Errorf("le dossier du jeu a changé après un zip refusé")
	}
	if e.MiseAJour.Recharger {
		t.Errorf("pas de /reload demandé quand rien n'a été installé")
	}
}

func TestInstallerAddonEcritSeulDansCalimeHV(t *testing.T) {
	var demandes []string
	zipBon := zipAddon(t, map[string]string{
		"CalimeHV/CalimeHV.toc": "## Title: CalimeHV",
		"CalimeHV/Core/a.lua":   "print('a')",
	})
	srv := faireServeurMaj(t, versionsJSON(nil, "", zipBon, "1.0"), nil, zipBon, &demandes)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	jeu := faireJeu(t)
	// An old Choix.lua left in the folder is not touched by the install.
	if err := os.WriteFile(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV", "Choix.lua"), []byte("choix"), 0o644); err != nil {
		t.Fatal(err)
	}
	avant := contenuJeu(t, jeu)

	s := Nouveau(faireExe(t), config, "fr-FR")
	s.prefs.DossierJeu = jeu
	if e := s.Rafraichir(); e.MiseAJour.AddonNouvelle != "1.0" {
		t.Fatalf("mise à jour de l'addon attendue : %+v", e.MiseAJour)
	}
	e := s.InstallerAddon()
	if e.MiseAJour.Erreur {
		t.Fatalf("erreur : %q", e.MiseAJour.Message)
	}
	if !e.MiseAJour.Recharger {
		t.Errorf("après un addon mis à jour, /reload doit être demandé")
	}
	apres := contenuJeu(t, jeu)
	if apres["Interface/AddOns/CalimeHV/Choix.lua"] != "choix" {
		t.Errorf("Choix.lua du membre remplacé")
	}
	for chemin := range apres {
		if _, etait := avant[chemin]; !etait && !strings.HasPrefix(chemin, "Interface/AddOns/CalimeHV/") {
			t.Errorf("fichier écrit hors de l'addon : %s", chemin)
		}
	}
	if apres["Interface/AddOns/CalimeHV/Core/a.lua"] != "print('a')" {
		t.Errorf("Core/a.lua non écrit")
	}
	if e.MiseAJour.AddonNouvelle != "" {
		t.Errorf("l'addon ne doit plus être proposé après l'installation")
	}
}

// Auctionator: only the link is given when it is missing. Nothing is downloaded or written.
func TestLienAuctionatorSeulementSiAbsent(t *testing.T) {
	var demandes []string
	srv := faireServeurMaj(t, versionsJSON(nil, "", nil, ""), nil, nil, &demandes)
	defer srv.Close()
	config := faireConfig(t, srv.URL)
	jeu := faireJeu(t)

	s := Nouveau(faireExe(t), config, "fr-FR")
	s.prefs.DossierJeu = jeu
	s.Rafraichir()
	avant := contenuJeu(t, jeu)
	if s.LienAuctionator() != LienAuctionator || LienAuctionator == "" {
		t.Errorf("le lien doit être donné quand Auctionator manque")
	}
	if apres := contenuJeu(t, jeu); !reflect.DeepEqual(apres, avant) {
		t.Errorf("le dossier du jeu a changé")
	}

	if err := os.MkdirAll(filepath.Join(jeu, "Interface", "AddOns", "Auctionator"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := s.LienAuctionator(); got != "" {
		t.Errorf("Auctionator présent : aucun lien attendu, reçu %q", got)
	}
}

// The window never reads a token into its state, even after an update.
func TestMiseAJourSansJeton(t *testing.T) {
	var demandes []string
	srv := faireServeurMaj(t, versionsJSON(nil, "", nil, ""), nil, nil, &demandes)
	defer srv.Close()
	s := Nouveau(faireExe(t), faireConfig(t, srv.URL), "fr-FR")
	s.prefs.DossierJeu = faireJeu(t)
	e := s.Rafraichir()
	if texte, _ := json.Marshal(e); strings.Contains(string(texte), jetonTest) {
		t.Errorf("le jeton apparaît dans l'état : %s", fmt.Sprint(e.MiseAJour))
	}
}
