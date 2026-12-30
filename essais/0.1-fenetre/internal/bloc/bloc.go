// Package bloc adds and reads a small settings block at the end of an executable.
//
// Layout appended after the executable bytes:
//
//	[JSON bytes][8-byte little-endian JSON length][8-byte magic "CHVCONF1"]
package bloc

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
)

const (
	// Magic marks the end of the file. It is 8 bytes long.
	Magic = "CHVCONF1"
	// MaxJSON is the largest JSON size accepted, in bytes (64 KiB).
	MaxJSON = 64 * 1024

	lengthSize  = 8
	trailerSize = lengthSize + len(Magic)
)

// Errors with short French messages, shown to the user as they are.
var (
	ErrAucunBloc     = errors.New("aucun bloc de réglages")
	ErrBlocTropGrand = errors.New("bloc de réglages trop grand (plus de 64 Kio)")
	ErrBlocTronque   = errors.New("bloc de réglages tronqué")
	ErrBlocCorrompu  = errors.New("bloc de réglages abîmé (longueur ou JSON invalide)")
	ErrJSONInvalide  = errors.New("réglages : le JSON n'est pas valide")
)

// lireBloc looks at the end of a file of the given size.
// It returns the offset where the block starts (the executable length)
// and the JSON bytes. It returns ErrAucunBloc when there is no magic at the end.
func lireBloc(r io.ReaderAt, size int64) (int64, []byte, error) {
	if size < int64(trailerSize) {
		return 0, nil, ErrAucunBloc
	}
	trailer := make([]byte, trailerSize)
	if _, err := r.ReadAt(trailer, size-int64(trailerSize)); err != nil {
		return 0, nil, err
	}
	if string(trailer[lengthSize:]) != Magic {
		return 0, nil, ErrAucunBloc
	}

	// The length is stored as an unsigned 64-bit little-endian number.
	n := binary.LittleEndian.Uint64(trailer[:lengthSize])
	if n > MaxJSON {
		return 0, nil, ErrBlocTropGrand
	}
	available := size - int64(trailerSize)
	if int64(n) > available {
		return 0, nil, ErrBlocTronque
	}
	if n == 0 {
		return 0, nil, ErrBlocCorrompu
	}

	start := available - int64(n)
	js := make([]byte, n)
	if _, err := r.ReadAt(js, start); err != nil {
		return 0, nil, err
	}
	if !json.Valid(js) {
		return 0, nil, ErrBlocCorrompu
	}
	return start, js, nil
}

// Read returns the JSON of the settings block at the end of the file at path.
// It returns ErrAucunBloc when the file has no block.
func Read(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	_, js, err := lireBloc(f, info.Size())
	if err != nil {
		return nil, err
	}
	return js, nil
}

// Append copies the file src to dst and adds the settings block json at the end.
// If src already has a block, the old block is removed first (re-append replaces).
// src and dst may be the same file. The write goes through a temporary file.
func Append(src, dst string, js []byte) error {
	if !json.Valid(js) {
		return ErrJSONInvalide
	}
	if len(js) > MaxJSON {
		return ErrBlocTropGrand
	}

	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	// Keep only the executable part: drop any block already present.
	exeFin := int64(len(data))
	start, _, err := lireBloc(bytes.NewReader(data), int64(len(data)))
	switch {
	case err == nil:
		exeFin = start
	case errors.Is(err, ErrAucunBloc):
		// No block yet: the whole file is the executable.
	default:
		return err
	}

	out := make([]byte, 0, exeFin+int64(len(js))+int64(trailerSize))
	out = append(out, data[:exeFin]...)
	out = append(out, js...)
	var longueur [lengthSize]byte
	binary.LittleEndian.PutUint64(longueur[:], uint64(len(js)))
	out = append(out, longueur[:]...)
	out = append(out, Magic...)

	// Write a temporary file first, so an interrupted write keeps the old file.
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, out, 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
