package guilde

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"calimehv-raccourci/internal/lua"
	"calimehv-raccourci/internal/serveur"
)

const jetonTest = "jeton-de-test"

func i64(n int64) *int64 { return &n }

// faireJeu makes a game folder in a temp dir. addon=true also creates Interface/AddOns/CalimeHV.
func faireJeu(t *testing.T, addon bool) string {
	t.Helper()
	jeu := t.TempDir()
	if err := os.MkdirAll(filepath.Join(jeu, "Interface", "AddOns"), 0o755); err != nil {
		t.Fatal(err)
	}
	if addon {
		if err := os.MkdirAll(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return jeu
}

// faireServeur answers like the server for GET /api/livraison/guilde. It refuses a missing or wrong key.
func faireServeur(t *testing.T, corps []byte) (*httptest.Server, *[]string) {
	t.Helper()
	var chemins []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+jetonTest {
			http.Error(w, `{"error":"Jeton absent."}`, http.StatusUnauthorized)
			return
		}
		chemins = append(chemins, r.URL.Path)
		if r.URL.Path != "/api/livraison/guilde" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(corps)
	}))
	t.Cleanup(srv.Close)
	return srv, &chemins
}

func clientPour(t *testing.T, srv *httptest.Server) *serveur.Client {
	t.Helper()
	c, err := serveur.Nouveau(srv.URL, jetonTest)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// reponseExemple is a server answer with hostile names (quotes, backslash, newline, control byte, NUL).
func reponseExemple(t *testing.T) []byte {
	t.Helper()
	v := map[string]any{
		"format":      1,
		"generatedAt": 1798736000,
		"share":       true,
		"professions": []any{
			map[string]any{
				"id": "171", "name": "Alchimie", "address": "x", "icon": 12,
				"crafters": []any{
					map[string]any{"name": "X", "class": "MAGE", "level": 225, "max": 300},
					map[string]any{"name": "Pi\"ege\\\nLigne\x01\x7f", "class": nil, "level": nil, "max": nil},
				},
				"recipes": []any{
					map[string]any{"spell": "2329", "item": "118", "name": "Potion \"rouge\"", "skill": 1,
						"who": []any{"X", "Pi\"ege\\\nLigne\x01\x7f"}, "other": "ignored"},
					map[string]any{"spell": "3000", "item": nil, "name": "Sans qui", "skill": nil, "who": []any{}},
				},
			},
			map[string]any{
				"id": "202", "name": "Ingenierie", "crafters": []any{},
				"recipes": []any{map[string]any{"spell": "4000", "item": "5", "name": "Jamais", "who": []any{"Z"}}},
			},
		},
	}
	donnees, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return donnees
}

func TestChaineLuaEchappe(t *testing.T) {
	cas := map[string]string{
		`abc`:        `"abc"`,
		`a"b`:        `"a\"b"`,
		`a\b`:        `"a\\b"`,
		"a\nb":       `"a\010b"`,
		"a\rb\tc":    `"a\013b\009c"`,
		"\x00\x7f":   `"\000\127"`,
		`"]]--`:      `"\"]]--"`,
		"é":          "\"é\"",
		"fin\\\"x\n": `"fin\\\"x\010"`,
	}
	for entree, attendu := range cas {
		if got := ChaineLua(entree); got != attendu {
			t.Errorf("ChaineLua(%q) = %s ; attendu %s", entree, got, attendu)
		}
	}
}

func TestLuaFormatExact(t *testing.T) {
	d := Donnees{Date: 1798736000, Metiers: []Metier{{
		Nom:      "Alchimie",
		Artisans: []Artisan{{Nom: "X", Niveau: i64(225)}, {Nom: "Y"}},
		Recettes: []Recette{{Sort: 2329, Objet: i64(118), Nom: "Potion", Niveau: i64(1), Qui: []string{"X"}},
			{Sort: 3000, Nom: "Sans objet", Qui: []string{"X", "Y"}}},
	}}}
	attendu := `-- Data by CalimeHV. Do not edit.
local _, ns = ...
ns.guilde = {
 format = 1, date = 1798736000,
 metiers = {
  { nom = "Alchimie", artisans = { { nom = "X", niveau = 225 }, { nom = "Y" } },
    recettes = {
      { sort = 2329, objet = 118, nom = "Potion", niveau = 1, qui = { "X" } },
      { sort = 3000, nom = "Sans objet", qui = { "X", "Y" } }
    } },
 },
}
`
	if got := string(Lua(d)); got != attendu {
		t.Errorf("Lua :\n%s\nattendu :\n%s", got, attendu)
	}
}

// Hostile names must stay data: the table reads back with the exact names, nothing runs.
func TestLuaNomsPiegesRestentDesDonnees(t *testing.T) {
	d, err := Lire(reponseExemple(t))
	if err != nil {
		t.Fatal(err)
	}
	sortie := string(Lua(d))
	// Keep the part after "ns.guilde = " and read it back as Lua data.
	debut := strings.Index(sortie, "ns.guilde = ")
	if debut < 0 {
		t.Fatal("ns.guilde missing")
	}
	relu, err := lua.Lire([]byte("guilde = " + sortie[debut+len("ns.guilde = "):]))
	if err != nil {
		t.Fatalf("Lua illisible : %v\n%s", err, sortie)
	}
	guilde, ok := relu["guilde"].(*lua.Table)
	if !ok {
		t.Fatalf("table guilde absente : %v", relu)
	}
	metiers := guilde.Sous("metiers")
	if metiers == nil || metiers.Len() != 2 {
		t.Fatalf("deux métiers attendus, reçu %d", metiers.Len())
	}
	m := metiers.Sous(int64(1))
	if m.Texte("nom") != "Alchimie" {
		t.Errorf("nom du métier : %q", m.Texte("nom"))
	}
	piege := "Pi\"ege\\\nLigne\x01\x7f"
	artisans := m.Sous("artisans")
	if artisans.Sous(int64(2)).Texte("nom") != piege {
		t.Errorf("artisan piégé mal relu : %q", artisans.Sous(int64(2)).Texte("nom"))
	}
	recettes := m.Sous("recettes")
	if recettes.Sous(int64(1)).Texte("nom") != "Potion \"rouge\"" {
		t.Errorf("recette : %q", recettes.Sous(int64(1)).Texte("nom"))
	}
	if qui := recettes.Sous(int64(1)).Sous("qui"); qui.Texte(int64(2)) != piege {
		t.Errorf("qui piégé : %q", qui.Texte(int64(2)))
	}
	if recettes.Len() != 2 {
		t.Errorf("la recette sans « who » doit être gardée : %d recettes", recettes.Len())
	}
}

func TestLireRefuseFormatEtIdentifiants(t *testing.T) {
	cas := map[string]string{
		"format 2":        `{"format":2,"professions":[]}`,
		"format absent":   `{"professions":[]}`,
		"id métier texte": `{"format":1,"professions":[{"id":"17a","crafters":[{"name":"X"}]}]}`,
		"id sort négatif": `{"format":1,"professions":[{"id":"1","crafters":[{"name":"X"}],"recipes":[{"spell":"-1","who":["X"]}]}]}`,
		"objet injecté":   `{"format":1,"professions":[{"id":"1","crafters":[{"name":"X"}],"recipes":[{"spell":"2","item":"1]]--","who":["X"]}]}]}`,
		"pas du JSON":     `pas du json`,
	}
	for nom, corps := range cas {
		if _, err := Lire([]byte(corps)); err == nil {
			t.Errorf("%s : refusé attendu", nom)
		}
	}
}

func TestLireGardeMetiersEtRecettesSansArtisan(t *testing.T) {
	d, err := Lire([]byte(`{"format":1,"generatedAt":null,"professions":[{"id":"1","name":"Vide","crafters":[],"recipes":[{"spell":"5","name":"Seule","who":[]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if d.Date != 0 || len(d.Metiers) != 1 || len(d.Metiers[0].Recettes) != 1 {
		t.Errorf("attendu la recette sans artisan : %+v", d)
	}
}

func TestMettreEcritLeFichier(t *testing.T) {
	srv, chemins := faireServeur(t, reponseExemple(t))
	jeu := faireJeu(t, true)
	if err := Mettre(clientPour(t, srv), jeu); err != nil {
		t.Fatal(err)
	}
	if len(*chemins) != 1 || (*chemins)[0] != "/api/livraison/guilde" {
		t.Errorf("chemins demandés : %v", *chemins)
	}
	ecrit, err := os.ReadFile(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV", NomFichier))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ecrit, []byte("-- Data by CalimeHV. Do not edit.\n")) {
		t.Errorf("entête absente")
	}
	if _, err := os.Stat(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV", NomFichier+".tmp")); err == nil {
		t.Errorf("fichier temporaire resté")
	}
	// Only the addon folder receives a file.
	entrees, _ := os.ReadDir(filepath.Join(jeu, "Interface", "AddOns"))
	if len(entrees) != 1 {
		t.Errorf("autres fichiers écrits dans AddOns : %d", len(entrees))
	}
}

func TestMettreRemplaceUnAncienFichier(t *testing.T) {
	srv, _ := faireServeur(t, []byte(`{"format":1,"generatedAt":5,"professions":[]}`))
	jeu := faireJeu(t, true)
	cible := filepath.Join(jeu, "Interface", "AddOns", "CalimeHV", NomFichier)
	if err := os.WriteFile(cible, []byte("ancien"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Mettre(clientPour(t, srv), jeu); err != nil {
		t.Fatal(err)
	}
	ecrit, _ := os.ReadFile(cible)
	if !strings.Contains(string(ecrit), "date = 5") {
		t.Errorf("ancien fichier non remplacé : %q", ecrit)
	}
}

func TestMettreSansAddonNeTelechargeNiNEcritRien(t *testing.T) {
	srv, chemins := faireServeur(t, reponseExemple(t))
	jeu := faireJeu(t, false)
	err := Mettre(clientPour(t, srv), jeu)
	if err == nil || !strings.Contains(err.Error(), "n'est pas installé") {
		t.Fatalf("message attendu, reçu %v", err)
	}
	if len(*chemins) != 0 {
		t.Errorf("téléchargement fait alors que l'addon manque : %v", *chemins)
	}
	if _, err := os.Stat(filepath.Join(jeu, "Interface", "AddOns", "CalimeHV")); err == nil {
		t.Errorf("dossier de l'addon créé")
	}
}

func TestMettreSansDossierAddOnsRefuse(t *testing.T) {
	jeu := t.TempDir()
	if err := VerifierAddon(jeu); err == nil {
		t.Fatal("refus attendu")
	}
}

func TestEcrireRefuseFichierNonOrdinaire(t *testing.T) {
	jeu := faireJeu(t, true)
	cible := filepath.Join(jeu, "Interface", "AddOns", "CalimeHV", NomFichier)
	if err := os.Mkdir(cible, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Ecrire(jeu, []byte("x")); err == nil {
		t.Fatal("refus attendu pour un dossier à la place du fichier")
	}
}

func TestTelechargementRefuseTropGrosEtMauvaiseCle(t *testing.T) {
	trop := make([]byte, serveur.TailleMaxRecettesGuilde+10)
	for i := range trop {
		trop[i] = ' '
	}
	srv, _ := faireServeur(t, trop)
	if _, err := clientPour(t, srv).RecettesGuilde(); err == nil || !strings.Contains(err.Error(), "10 Mo") {
		t.Errorf("refus de taille attendu : %v", err)
	}

	srv2, _ := faireServeur(t, nil)
	c, err := serveur.Nouveau(srv2.URL, "mauvais")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.RecettesGuilde(); err == nil || strings.Contains(err.Error(), "mauvais") {
		t.Errorf("accès refusé attendu sans la clé dans le message : %v", err)
	}
}
