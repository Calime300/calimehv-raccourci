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
	mu          sync.Mutex
	reglages    serveur.Reglages
	echecPOST   bool
	echecBoites bool // the boxes_datees call fails
	datees      int  // boxes_datees calls accepted
	requetes    []string
	fichiers    map[string][]byte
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
			Personnages  []serveur.Personnage          `json:"personnages"`
			BoitesDatees map[string]serveur.BoiteDatee `json:"boites_datees"`
		}
		json.NewDecoder(r.Body).Decode(&recu)
		if recu.BoitesDatees != nil {
			if f.echecBoites {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error":"Panne simulée."}`))
				return
			}
			f.datees++
			f.appliquerBoites(recu.BoitesDatees)
		}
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

// appliquerBoites keeps each box only when it is newer than the server's (on the same date, unchecked wins).
func (f *fauxServeur) appliquerBoites(recues map[string]serveur.BoiteDatee) {
	if f.reglages.BoitesDates == nil {
		f.reglages.BoitesDates = map[string]int64{}
	}
	for _, nom := range nomsBoites {
		b, ok := recues[nom]
		if !ok {
			continue
		}
		if date := f.reglages.DateBoite(nom); b.Date > date || (b.Date == date && !b.Coche) {
			poserBoite(&f.reglages.Boites, nom, b.Coche)
			f.reglages.BoitesDates[nom] = b.Date
		}
	}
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

// fichierAddon returns an invented CalimeHV.lua. choixBruno is the entry of Bruno in "choix" ("" for none).
func fichierAddon(choixBruno string) string {
	choixTexte := `["Alina Exemple"] = { ["coche"] = true, ["date"] = 1767000100 }`
	if choixBruno != "" {
		choixTexte += ",\n\t\t" + choixBruno
	}
	return "CalimeHVDB = {\n\t[\"format\"] = 1,\n\t[\"personnages\"] = {\n" + luaAlina + luaBruno +
		"\t},\n\t[\"choix\"] = { " + choixTexte + " },\n}\n"
}

// faireJeu creates an invented game folder: an account holding Alina, its saved data and the addon's folder.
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

// hashDossier returns the hash of every file under dossier, by relative path.
// fichierAddonAvec is fichierAddon with the game's boxes ("boites") added: boites is the Lua text of the entries.
func fichierAddonAvec(choixBruno, boites string) string {
	return strings.TrimSuffix(fichierAddon(choixBruno), "}\n") + "\t[\"boites\"] = { " + boites + " },\n}\n"
}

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
			Format: 1,
			Boites: serveur.Boites{Stock: true, Or: true},
		},
		fichiers: map[string][]byte{},
	}
	c := clientPour(t, f)
	jeuDir := faireJeu(t)
	dossierEtat := t.TempDir()
	options := Options{DossierJeu: jeuDir, DossierEtat: dossierEtat}
	wtfAvant := hashDossier(t, filepath.Join(jeuDir, "WTF"))

	// 1. First send: choices sent, addon data sent, Auctionator not sent (scans not checked).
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
	choixLua, err := os.ReadFile(filepath.Join(jeuDir, "Interface", "AddOns", "CalimeHV", "Choix.lua"))
	if err != nil || !strings.Contains(string(choixLua), `["coche"] = true`) {
		t.Errorf("Choix.lua non écrit correctement : %s, %v", choixLua, err)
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

	// 3. Bruno checked in the game, Auctionator scans checked: choice and both files are sent.
	f.reglages.Boites.Scans = true
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"),
		fichierAddon(`["Bruno Test"] = { ["coche"] = true, ["date"] = 1767000200 }`))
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
		fichierAddon(`["Bruno Test"] = { ["coche"] = false, ["date"] = 1767000300 }`))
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

// Boxes chosen in the game that are newer than the server's are sent first, before the characters and the
// addon data; the addon data is filtered with the merged boxes, and Choix.lua holds the server's values.
func TestBoitesDuJeuPlusRecentesEnvoyeesEnPremier(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{
			Format:      1,
			Boites:      serveur.Boites{Stock: false, Ventes: true},
			BoitesDates: map[string]int64{"stock": 1767000100, "ventes": 1767000300},
		},
		fichiers: map[string][]byte{},
	}
	c := clientPour(t, f)
	jeuDir := faireJeu(t)
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"),
		fichierAddonAvec("", `["stock"] = { ["coche"] = true, ["date"] = 1767000200 }, `+
			`["ventes"] = { ["coche"] = false, ["date"] = 1767000050 }`))
	options := Options{DossierJeu: jeuDir, DossierEtat: t.TempDir()}

	if _, err := Executer(c, options); err != nil {
		t.Fatalf("envoi : %v", err)
	}
	attendu := "GET /api/envoi/reglages|PUT /api/envoi/reglages|PUT /api/envoi/reglages|POST /api/envoi/addon"
	if got := strings.Join(f.requetes, "|"); got != attendu {
		t.Errorf("requêtes = %s ; attendu %s", got, attendu)
	}
	if f.datees != 1 || !f.reglages.Boites.Stock || f.reglages.DateBoite("stock") != 1767000200 {
		t.Errorf("case du jeu non appliquée : %+v, envois %d", f.reglages, f.datees)
	}
	if !f.reglages.Boites.Ventes || f.reglages.DateBoite("ventes") != 1767000300 {
		t.Errorf("une case plus ancienne du jeu a écrasé le serveur : %+v", f.reglages)
	}
	if !strings.Contains(string(f.fichiers["addon"]), `["sacs"]`) {
		t.Errorf("l'envoi ne suit pas la case « stock » venue du jeu : %s", f.fichiers["addon"])
	}

	choixLua, err := os.ReadFile(filepath.Join(jeuDir, "Interface", "AddOns", "CalimeHV", "Choix.lua"))
	if err != nil {
		t.Fatal(err)
	}
	valeurs, err := lua.Lire(choixLua)
	if err != nil {
		t.Fatalf("Choix.lua illisible : %v", err)
	}
	boites := valeurs["CalimeHVChoixProgramme"].(*lua.Table).Sous("boites")
	if !boites.Sous("stock").Booleen("coche") || !boites.Sous("ventes").Booleen("coche") {
		t.Errorf("Choix.lua : boîtes incorrectes : %s", choixLua)
	}
	if d, _ := boites.Sous("stock").Entier("date"); d != 1767000200 {
		t.Errorf("Choix.lua : date de « stock » = %d", d)
	}
	if boites.Len() != 5 {
		t.Errorf("Choix.lua : %d cases au lieu de 5", boites.Len())
	}
}

// When the server refuses the boxes sent first, nothing else is sent and Choix.lua is not written.
func TestBoitesDuJeuEchecNetRienDAutre(t *testing.T) {
	f := &fauxServeur{
		reglages:    serveur.Reglages{Format: 1, Boites: serveur.Boites{Stock: true}},
		fichiers:    map[string][]byte{},
		echecBoites: true,
	}
	c := clientPour(t, f)
	jeuDir := faireJeu(t)
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"),
		fichierAddonAvec("", `["or"] = { ["coche"] = true, ["date"] = 1767000200 }`))
	avant := hashDossier(t, filepath.Join(jeuDir, "Interface"))
	dossierEtat := t.TempDir()

	_, err := Executer(c, Options{DossierJeu: jeuDir, DossierEtat: dossierEtat})
	if err == nil || !strings.Contains(err.Error(), "Cases non envoyées") {
		t.Fatalf("erreur attendue (cases non envoyées), reçue : %v", err)
	}
	if got := strings.Join(f.requetes, "|"); got != "GET /api/envoi/reglages|PUT /api/envoi/reglages" {
		t.Errorf("requêtes = %s ; rien d'autre ne devait partir", got)
	}
	if apres := hashDossier(t, filepath.Join(jeuDir, "Interface")); !mapsEgales(avant, apres) {
		t.Errorf("Choix.lua a changé malgré l'échec")
	}
	if len(f.fichiers) != 0 {
		t.Errorf("un fichier est parti malgré l'échec")
	}
}

// Preview: the window shows the game's box when it is newer, and sends nothing.
func TestPreparerMontreLesCasesFusionnees(t *testing.T) {
	f := &fauxServeur{
		reglages: serveur.Reglages{
			Format:      1,
			Boites:      serveur.Boites{Stock: false},
			BoitesDates: map[string]int64{"stock": 100},
		},
		fichiers: map[string][]byte{},
	}
	jeuDir := faireJeu(t)
	ecrire(t, filepath.Join(jeuDir, "WTF", "Account", "COMPTE-TEST", "SavedVariables", "CalimeHV.lua"),
		fichierAddonAvec("", `["stock"] = { ["coche"] = true, ["date"] = 200 }`))
	ap, err := Preparer(clientPour(t, f), Options{DossierJeu: jeuDir, DossierEtat: t.TempDir()})
	if err != nil {
		t.Fatalf("Preparer : %v", err)
	}
	if !ap.Boites.Stock {
		t.Errorf("la case « stock » du jeu (plus récente) n'est pas montrée")
	}
	if got := strings.Join(f.requetes, "|"); got != "GET /api/envoi/reglages" {
		t.Errorf("requêtes = %s ; la lecture seule ne doit rien envoyer", got)
	}
}
