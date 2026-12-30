package bloc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeExe is a stand-in for the executable bytes.
const fakeExe = "FAKE-EXE-CONTENT"

// writeTemp writes data to a new file in a temporary directory and returns its path.
func writeTemp(t *testing.T, data []byte) string {
	t.Helper()
	chemin := filepath.Join(t.TempDir(), "essai.exe")
	if err := os.WriteFile(chemin, data, 0o755); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	return chemin
}

// withBlock returns the exe bytes followed by a block built by hand.
func withBlock(exe []byte, js []byte, longueur uint64) []byte {
	out := append([]byte{}, exe...)
	out = append(out, js...)
	var l [8]byte
	binary.LittleEndian.PutUint64(l[:], longueur)
	out = append(out, l[:]...)
	out = append(out, Magic...)
	return out
}

func TestRead(t *testing.T) {
	jsValide := []byte(`{"serveur":"exemple","dossier":"x"}`)

	tests := []struct {
		nom     string
		fichier func(t *testing.T) string
		attendu []byte
		erreur  error
	}{
		{
			nom: "none: file without block",
			fichier: func(t *testing.T) string {
				return writeTemp(t, []byte(fakeExe))
			},
			erreur: ErrAucunBloc,
		},
		{
			nom: "none: file too short for a trailer",
			fichier: func(t *testing.T) string {
				return writeTemp(t, []byte("abc"))
			},
			erreur: ErrAucunBloc,
		},
		{
			nom: "valid: block is read back",
			fichier: func(t *testing.T) string {
				return writeTemp(t, withBlock([]byte(fakeExe), jsValide, uint64(len(jsValide))))
			},
			attendu: jsValide,
		},
		{
			nom: "truncated: JSON part cut out, trailer kept",
			fichier: func(t *testing.T) string {
				complet := withBlock([]byte(fakeExe), jsValide, uint64(len(jsValide)))
				// Remove 5 bytes just before the trailer (16 bytes).
				fin := len(complet) - 16
				coupe := append(append([]byte{}, complet[:fin-5]...), complet[fin:]...)
				return writeTemp(t, coupe)
			},
			erreur: ErrBlocCorrompu, // the reader cannot tell a cut block from a damaged one
		},
		{
			nom: "oversize: length field above 64 KiB",
			fichier: func(t *testing.T) string {
				return writeTemp(t, withBlock([]byte(fakeExe), jsValide, MaxJSON+1))
			},
			erreur: ErrBlocTropGrand,
		},
		{
			nom: "corrupted length: length one byte short, JSON no longer valid",
			fichier: func(t *testing.T) string {
				return writeTemp(t, withBlock([]byte(fakeExe), jsValide, uint64(len(jsValide)-1)))
			},
			erreur: ErrBlocCorrompu,
		},
		{
			nom: "corrupted length: zero length",
			fichier: func(t *testing.T) string {
				return writeTemp(t, withBlock([]byte(fakeExe), jsValide, 0))
			},
			erreur: ErrBlocCorrompu,
		},
	}

	for _, cas := range tests {
		t.Run(cas.nom, func(t *testing.T) {
			got, err := Read(cas.fichier(t))
			if cas.erreur != nil {
				if !errors.Is(err, cas.erreur) {
					t.Fatalf("erreur = %v, attendu %v", err, cas.erreur)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue: %v", err)
			}
			if !bytes.Equal(got, cas.attendu) {
				t.Fatalf("JSON = %q, attendu %q", got, cas.attendu)
			}
		})
	}
}

func TestAppendRejectsBadInput(t *testing.T) {
	src := writeTemp(t, []byte(fakeExe))
	dst := filepath.Join(t.TempDir(), "sortie.exe")

	tests := []struct {
		nom    string
		js     []byte
		erreur error
	}{
		{"invalid JSON", []byte(`{"a":`), ErrJSONInvalide},
		{"oversize JSON", []byte(`"` + strings.Repeat("a", MaxJSON) + `"`), ErrBlocTropGrand},
	}
	for _, cas := range tests {
		t.Run(cas.nom, func(t *testing.T) {
			err := Append(src, dst, cas.js)
			if !errors.Is(err, cas.erreur) {
				t.Fatalf("erreur = %v, attendu %v", err, cas.erreur)
			}
		})
	}
}

func TestAppendReplacesExistingBlock(t *testing.T) {
	src := writeTemp(t, []byte(fakeExe))
	premier := []byte(`{"v":1}`)
	second := []byte(`{"version":2,"plus":"long"}`)

	dst := filepath.Join(t.TempDir(), "sortie.exe")
	if err := Append(src, dst, premier); err != nil {
		t.Fatalf("premier ajout: %v", err)
	}
	// Append again on top of the first output: the old block must go.
	dst2 := filepath.Join(t.TempDir(), "sortie2.exe")
	if err := Append(dst, dst2, second); err != nil {
		t.Fatalf("second ajout: %v", err)
	}

	got, err := Read(dst2)
	if err != nil {
		t.Fatalf("lecture: %v", err)
	}
	if !bytes.Equal(got, second) {
		t.Fatalf("JSON = %q, attendu %q", got, second)
	}

	data, err := os.ReadFile(dst2)
	if err != nil {
		t.Fatalf("lecture fichier: %v", err)
	}
	attendu := len(fakeExe) + len(second) + trailerSize
	if len(data) != attendu {
		t.Fatalf("taille = %d, attendu %d (un seul bloc)", len(data), attendu)
	}
	if !bytes.HasPrefix(data, []byte(fakeExe)) {
		t.Fatalf("le début de l'exécutable a changé")
	}
}

func TestAppendSameFile(t *testing.T) {
	chemin := writeTemp(t, []byte(fakeExe))
	js := []byte(`{"x":true}`)
	if err := Append(chemin, chemin, js); err != nil {
		t.Fatalf("ajout sur le même fichier: %v", err)
	}
	got, err := Read(chemin)
	if err != nil {
		t.Fatalf("lecture: %v", err)
	}
	if !bytes.Equal(got, js) {
		t.Fatalf("JSON = %q, attendu %q", got, js)
	}
}
