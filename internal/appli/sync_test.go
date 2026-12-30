package appli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The boxes and characters must read the same on the site and in the program. The expected text is the file
// testdata/reception-attendu.json, the same file as in the site's repository (web/tests/fixtures). The window's copy
// is the block between "// RECEPTION-DEBUT" and "// RECEPTION-FIN" in frontend/dist/app.js.
func TestCasesEtPersonnagesComme(t *testing.T) {
	attenduBrut, err := os.ReadFile(filepath.Join("testdata", "reception-attendu.json"))
	if err != nil {
		t.Fatal(err)
	}
	var attendu map[string]any
	if err := json.Unmarshal(attenduBrut, &attendu); err != nil {
		t.Fatal(err)
	}
	delete(attendu, "commentaire")

	app, err := os.ReadFile(filepath.Join("..", "..", "frontend", "dist", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	texte := string(app)
	debut := strings.Index(texte, "// RECEPTION-DEBUT\nvar RECEPTION = ")
	fin := strings.Index(texte, "\n// RECEPTION-FIN")
	if debut < 0 || fin < 0 || fin < debut {
		t.Fatal("bloc RECEPTION absent de app.js")
	}
	bloc := texte[debut+len("// RECEPTION-DEBUT\nvar RECEPTION = ") : fin]
	bloc = strings.TrimSuffix(strings.TrimSpace(bloc), ";")

	var fenetre map[string]any
	if err := json.Unmarshal([]byte(bloc), &fenetre); err != nil {
		t.Fatalf("bloc RECEPTION illisible : %v", err)
	}
	if !reflect.DeepEqual(fenetre, attendu) {
		t.Errorf("cases ou personnages différents du site.\nprogramme : %v\nsite :     %v", fenetre, attendu)
	}
}
