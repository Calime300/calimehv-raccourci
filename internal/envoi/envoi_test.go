package envoi

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"calimehv-raccourci/internal/choix"
	"calimehv-raccourci/internal/filtre"
	"calimehv-raccourci/internal/lua"
	"calimehv-raccourci/internal/serveur"
)

// jetonTest is a fake token, used only in tests.
const jetonTest = "jeton-de-test-0123456789"

// fauxServeur answers like the server, in memory. It keeps what it receives.
type fauxServeur struct {
	mu        sync.Mutex
	reglages  serveur.Reglages
	echecPOST bool
	requetes  []string
	fichiers  map[string][]byte
}

func (f *fauxServeur) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer "+jetonTest {
		http.Error(w, `{"error":"Jeton absent."}`, http.StatusUnauthorized)
		return
	}
	f.requetes = append(f.requetes, r.Method+" "+r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/envoi/reglages":
		json.NewEncoder(w).Encode(f.reglages)
	case r.Method == http.MethodPut && r.URL.Path == "/api/envoi/reglages":
		var recu struct {
			Personnages []serveur.Personnage `json:"personnages"`
		}
		json.NewDecoder(r.Body).Decode(&recu)
		for _, p := range recu.Personnages {
			f.enregistrer(p)
		}
		json.NewEncoder(w).Encode(f.reglages)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/envoi/"):
		if f.echecPOST {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"Panne simulée."}`))
			return
		}
		gz, err := gzip.NewReader(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		donnees, _ := io.ReadAll(gz)
		f.fichiers[strings.TrimPrefix(r.URL.Path, "/api/envoi/")] = donnees
		w.Write([]byte(`{"ok":true,"changed":true,"summary":{}}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// enregistrer stores a character sent by the program (the newest date is the program's job, not the fake's).
func (f *fauxServeur) enregistrer(p serveur.Personnage) {
	for i, existant := range f.reglages.Personnages {
		if choix.Cle(existant.Royaume, existant.Nom) == choix.Cle(p.Royaume, p.Nom) {
			f.reglages.Personnages[i] = p
			return
		}
	}
	f.reglages.Personnages = append(f.reglages.Personnages, p)
}

// luaAlina and luaBruno are invented saved data of two characters.
const luaAlina = `		["Alina Exemple"] = {
				["identite"] = { ["date"] = 1767000000, ["contenu"] = { ["nom"] = "Alina Exemple", ["royaume"] = "", ["faction"] = "Alliance", ["classe"] = "MAGE", ["niveau"] = 80 } },
				["or"] = { ["date"] = 1767000000, ["contenu"] = { ["cuivre"] = 12345 } },
				["sacs"] = { ["date"] = 1767000000, ["contenu"] = { { ["sac"] = 0, ["case"] = 1, ["objet"] = 6948, ["nombre"] = 1, ["lien"] = "|cff9d9d9d|Hitem:6948|h[Pierre \"test\"]|h|r" } } },
				["ventes"] = { ["date"] = 1767000000, ["contenu"] = { { ["objet"] = 6948, ["nombre"] = 1, ["prix"] = 5000, ["finEstimee"] = 1767100000, ["statut"] = 1 } } },
			},
`

const luaBruno = `		["Bruno Test"] = {
				["identite"] = { ["date"] = 1767000000, ["contenu"] = { ["nom"] = "Bruno Test", ["royaume"] = "", ["faction"] = "Horde", ["classe"] = "WARRIOR", ["niveau"] = 70 } },
				["or"] = { ["date"] = 1767000000, ["contenu"] = { ["cuivre"] = 999 } },
			},
`

// fichierAddon returns an invented CalimeHV.lua. choixBruno is an entry of Bruno in the old "choix" table ("" for
// none). The program ignores that table: the choices come from the server only.
func fichierAddon(choixBruno string) string {
	choixTexte := `["Alina Exemple"] = { ["coche"] = true, ["date"] = 1767000100 }`
	if choixBruno != "" {
		choixTexte += ",\n\t\t" + choixBruno
	}
	return "CalimeHVDB = {\n\t[\"format\"] = 1,\n\t[\"personnages\"] = {\n" + luaAlina + luaBruno +
		"\t},\n\t[\"choix\"] = { " + choixTexte + " },\n}\n"
}

// faireJeu creates an invented game folder: an account holding Alina, its saved data and the addon's folder.
// The old Choix.lua is there on purpose: the program must never touch it.
func faireJeu(t *testing.T) string {
	t.Helper()
	jeuDir := t.TempDir()
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "Alina-Exemple", "fichier.txt"), "x")
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"), fichierAddon(`["Bruno Test"] = { ["coche"] = false, ["date"] = 1767000150 }`))
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "Auctionator.lua"),
		"AUCTIONATOR_PRICE_DATABASE = {\n\t[\"version\"] = 1,\n}\n")
	ecrire(t, filepath.Join(jeuDir, "Interface", "AddOns", "CalimeHV", "Choix.lua"),
		"CalimeHVChoixProgramme = { [\"format\"] = 1, [\"personnages\"] = {} }\n")
	return jeuDir
}

func ecrire(t *testing.T, chemin, texte string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chemin, []byte(texte), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fichierAddonAvec is fichierAddon with the game's boxes ("boites") added: boites is the Lua text of the entries.
func fichierAddonAvec(choixBruno, boites string) string {
	return strings.TrimSuffix(fichierAddon(choixBruno), "}\n") + "\t[\"boites\"] = { " + boites + " },\n}\n"
}

// hashDossier returns the hash of every file under dossier, by relative path.
func hashDossier(t *testing.T, dossier string) map[string]string {
	t.Helper()
	res := map[string]string{}
	err := filepath.WalkDir(dossier, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		donnees, err := os.ReadFile(chemin)
		if err != nil {
			return err
		}
		somme := sha256.Sum256(donnees)
		rel, _ := filepath.Rel(dossier, chemin)
		res[rel] = hex.EncodeToString(somme[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// clientPour starts the fake server and returns a client for it.
func clientPour(t *testing.T, f *fauxServeur) *serveur.Client {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c, err := serveur.Nouveau(srv.URL, jetonTest)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// etatSha returns the hash kept in etat.json for one file ("" when none).
func etatSha(t *testing.T, dossierEtat, genre string) string {
	t.Helper()
	etat, err := lireEtat(dossierEtat)
	if err != nil {
		t.Fatal(err)
	}
	return etat[genre].Sha256
}

func TestExecuterEnvoieLesSeulesPartiesChangees(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{
			Format:      1,
			Boites:      serveur.Boites{Stock: true, Or: true},
			Personnages: []serveur.Personnage{{Nom: "Bruno Test", Coche: false, Date: 1767000150}},
		},
		fichiers: map[string][]byte{},
	}
	c := clientPour(t, f)
	jeuDir := faireJeu(t)
	dossierEtat := t.TempDir()
	options := Options{DossierJeu: jeuDir, DossierEtat: dossierEtat}
	interfaceAvant := hashDossier(t, filepath.Join(jeuDir, "Interface"))
	wtfAvant := hashDossier(t, filepath.Join(jeuDir, "WTF"))

	// 1. First send: choices and addon data. Bruno is unchecked on the server, so his data is not sent.
	if _, err := Executer(c, options); err != nil {
		t.Fatalf("premier envoi : %v", err)
	}
	attendu := "GET /api/envoi/reglages|PUT /api/envoi/reglages|POST /api/envoi/addon"
	if got := strings.Join(f.requetes, "|"); got != attendu {
		t.Errorf("requêtes = %s ; attendu %s", got, attendu)
	}
	addon := string(f.fichiers["addon"])
	if !strings.Contains(addon, `["Alina Exemple"]`) || !strings.Contains(addon, `["sacs"]`) ||
		!strings.Contains(addon, `["or"]`) {
		t.Errorf("données Alina absentes de l'envoi : %s", addon)
	}
	if strings.Contains(addon, "Bruno Test") || strings.Contains(addon, "ventes") {
		t.Errorf("l'envoi contient des données non autorisées : %s", addon)
	}
	if apres := hashDossier(t, filepath.Join(jeuDir, "Interface")); !mapsEgales(interfaceAvant, apres) {
		t.Errorf("le dossier de l'addon a changé : le programme n'écrit rien dans le jeu")
	}
	if apres := hashDossier(t, filepath.Join(jeuDir, "WTF")); !mapsEgales(wtfAvant, apres) {
		t.Errorf("un fichier de WTF a changé")
	}

	// 2. Nothing changed: the settings are read and the whole list of choices is sent again (every send); no file.
	f.requetes = nil
	if _, err := Executer(c, options); err != nil {
		t.Fatalf("second envoi : %v", err)
	}
	if got := strings.Join(f.requetes, "|"); got != "GET /api/envoi/reglages|PUT /api/envoi/reglages" {
		t.Errorf("sans changement, requêtes = %s", got)
	}

	// 3. Bruno checked on the server, Auctionator scans checked: his data and both files are sent.
	f.reglages.Boites.Scans = true
	f.reglages.Personnages[0].Coche = true
	f.reglages.Personnages[0].Date = 1767000200
	f.requetes = nil
	if _, err := Executer(c, options); err != nil {
		t.Fatalf("troisième envoi : %v", err)
	}
	attendu = "GET /api/envoi/reglages|PUT /api/envoi/reglages|POST /api/envoi/addon|POST /api/envoi/auctionator"
	if got := strings.Join(f.requetes, "|"); got != attendu {
		t.Errorf("requêtes = %s ; attendu %s", got, attendu)
	}
	if !strings.Contains(string(f.fichiers["addon"]), "Bruno Test") {
		t.Errorf("Bruno absent de l'envoi après son choix")
	}
	auctionator, _ := os.ReadFile(filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "Auctionator.lua"))
	if !bytes.Equal(f.fichiers["auctionator"], auctionator) {
		t.Errorf("le fichier Auctionator envoyé n'est pas le fichier du jeu")
	}

	// 4. The server fails: the old record is kept.
	avant := etatSha(t, dossierEtat, "addon")
	f.echecPOST = true
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"),
		strings.Replace(fichierAddon(""), `["niveau"] = 80`, `["niveau"] = 81`, 1))
	if _, err := Executer(c, options); err == nil {
		t.Fatalf("erreur attendue quand le serveur échoue")
	}
	if etatSha(t, dossierEtat, "addon") != avant {
		t.Errorf("l'état a changé malgré l'échec")
	}

	// 5. The server works again: the addon data is sent.
	f.echecPOST = false
	if _, err := Executer(c, options); err != nil {
		t.Fatalf("cinquième envoi : %v", err)
	}
	if etatSha(t, dossierEtat, "addon") == avant {
		t.Errorf("l'état n'a pas été mis à jour après un envoi réussi")
	}
}

// A character nobody has chosen is sent (checked by default), and a later erasure on the server resends it.
func TestExecuterSansChoixEtApresEffacement(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{
			Format: 1,
			Boites: serveur.Boites{Stock: true},
		},
		fichiers: map[string][]byte{},
	}
	c := clientPour(t, f)
	jeuDir := faireJeu(t)
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"), fichierAddon(""))
	options := Options{DossierJeu: jeuDir, DossierEtat: t.TempDir()}
	if _, err := Executer(c, options); err != nil {
		t.Fatalf("premier envoi : %v", err)
	}
	if !strings.Contains(string(f.fichiers["addon"]), `["Alina Exemple"]`) {
		t.Errorf("personnage sans choix non envoyé : %s", f.fichiers["addon"])
	}
	f.reglages.Efface = 12 // any new value, even far in this PC's past
	f.requetes = nil
	if _, err := Executer(c, options); err != nil {
		t.Fatalf("après effacement : %v", err)
	}
	if !strings.Contains(strings.Join(f.requetes, "|"), "POST /api/envoi/addon") {
		t.Errorf("pas de renvoi après effacement : %v", f.requetes)
	}
}

// The old choices in the game's saved data are ignored: a character marked unchecked there is checked by default,
// and his choice is sent to the server so the website lists him.
func TestChoixDuJeuSontIgnores(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{Format: 1, Boites: serveur.Boites{Stock: true}},
		fichiers: map[string][]byte{},
	}
	jeuDir := faireJeu(t) // its saved data marks Bruno unchecked in "choix"
	if _, err := Executer(clientPour(t, f), Options{DossierJeu: jeuDir, DossierEtat: t.TempDir()}); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if !strings.Contains(string(f.fichiers["addon"]), "Bruno Test") {
		t.Errorf("Bruno absent de l'envoi alors qu'il est coché par défaut")
	}
	var bruno *serveur.Personnage
	for i := range f.reglages.Personnages {
		if f.reglages.Personnages[i].Nom == "Bruno Test" {
			bruno = &f.reglages.Personnages[i]
		}
	}
	if bruno == nil || !bruno.Coche {
		t.Errorf("Bruno n'est pas envoyé coché au serveur : %+v", bruno)
	}
}

// Before any upload the server gives the account's realm: an unchecked character still never leaves the PC.
func TestExecuterDecocheAvecRoyaumeDuCompte(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{
			Format:      1,
			Boites:      serveur.Boites{Stock: true},
			Personnages: []serveur.Personnage{{Royaume: "royaume-test", Nom: "Bruno Test", Coche: false, Date: 1767000900}},
		},
		fichiers: map[string][]byte{},
	}
	jeuDir := faireJeu(t)
	if _, err := Executer(clientPour(t, f), Options{DossierJeu: jeuDir, DossierEtat: t.TempDir()}); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if addon := string(f.fichiers["addon"]); !strings.Contains(addon, "Alina Exemple") || strings.Contains(addon, "Bruno Test") {
		t.Errorf("personnage décoché envoyé, ou coché absent : %s", addon)
	}
}

// The boxes written in the game's saved data are ignored: the server's boxes stay as they are, and no box is sent.
func TestBoitesDuJeuSontIgnorees(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{
			Format: 1,
			Boites: serveur.Boites{Stock: false, Ventes: true},
		},
		fichiers: map[string][]byte{},
	}
	c := clientPour(t, f)
	jeuDir := faireJeu(t)
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"),
		fichierAddonAvec("", `["stock"] = { ["coche"] = true, ["date"] = 1767000200 }`))
	options := Options{DossierJeu: jeuDir, DossierEtat: t.TempDir()}

	ap, err := Preparer(c, options)
	if err != nil {
		t.Fatalf("Preparer : %v", err)
	}
	if ap.Boites.Stock || !ap.Boites.Ventes {
		t.Errorf("l'aperçu montre les cases du jeu au lieu de celles du serveur : %+v", ap.Boites)
	}

	f.requetes = nil
	if _, err := Executer(c, options); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	if got := strings.Join(f.requetes, "|"); got != "GET /api/envoi/reglages|PUT /api/envoi/reglages|POST /api/envoi/addon" {
		t.Errorf("requêtes = %s ; aucune case ne devait partir", got)
	}
	if f.reglages.Boites.Stock {
		t.Errorf("la case « stock » du jeu a changé le serveur")
	}
}

func mapsEgales(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// TestEchantillonFiltre writes testdata/envoi_filtre.lua (invented data) the first time it runs, and checks it after.
func TestEchantillonFiltre(t *testing.T) {
	valeurs, err := lua.Lire([]byte(fichierAddon(`["Bruno Test"] = { ["coche"] = false, ["date"] = 1767000300 }`)))
	if err != nil {
		t.Fatal(err)
	}
	coches := map[string]bool{"Alina Exemple": true}
	boites := serveur.Boites{Stock: true, Or: true, Metiers: true}
	texte, err := lua.Ecrire("CalimeHVDB", filtre.Filtrer(valeurs["CalimeHVDB"].(*lua.Table), coches, boites))
	if err != nil {
		t.Fatal(err)
	}
	chemin := filepath.Join("..", "..", "testdata", "envoi_filtre.lua")
	if deja, err := os.ReadFile(chemin); err == nil {
		if !bytes.Equal(deja, texte) {
			t.Fatalf("testdata/envoi_filtre.lua ne correspond plus au filtre : supprime-le pour le refaire")
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chemin, texte, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Log("testdata/envoi_filtre.lua écrit")
}

// Preparer reads and says what it would send: it writes nothing in the game folder and sends no file.
func TestPreparerNeEcritRien(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{
			Format: 1,
			Boites: serveur.Boites{Stock: true, Or: true},
		},
		fichiers: map[string][]byte{},
	}
	jeuDir := faireJeu(t)
	avant := hashDossier(t, jeuDir)

	ap, err := Preparer(clientPour(t, f), Options{DossierJeu: jeuDir, DossierEtat: t.TempDir()})
	if err != nil {
		t.Fatalf("Preparer : %v", err)
	}
	if apres := hashDossier(t, jeuDir); !mapsEgales(avant, apres) {
		t.Errorf("le dossier du jeu a changé pendant la lecture")
	}
	if got := strings.Join(f.requetes, "|"); got != "GET /api/envoi/reglages" {
		t.Errorf("requêtes = %s ; attendu seulement la lecture des réglages", got)
	}
	if len(f.fichiers) != 0 {
		t.Errorf("un fichier a été envoyé pendant la lecture")
	}
	if !ap.EnvoiAddon || ap.Compte == "" || len(ap.Personnages) == 0 {
		t.Errorf("aperçu incomplet : %+v", ap)
	}
	if ap.Etapes[EtapeAddon] != EtatAttente || ap.Lignes[EtapeAddon] == "" {
		t.Errorf("étape addon : état %q, ligne %q", ap.Etapes[EtapeAddon], ap.Lignes[EtapeAddon])
	}
}
