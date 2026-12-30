// Package lua reads and writes Lua data (SavedVariables files). Code is never run: only literal values are
// accepted (tables, strings, numbers, booleans, nil). Any other statement is refused.
package lua

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Table is a Lua table holding literal values only.
// Keys are string, int64 or float64. Values are bool, int64, float64, string or *Table.
type Table struct {
	valeurs map[any]any
}

// profondeurMax limits how deep tables may nest, so a hostile file cannot exhaust the stack.
const profondeurMax = 100

// NouvelleTable returns an empty table.
func NouvelleTable() *Table {
	return &Table{valeurs: map[any]any{}}
}

// Set stores a value. A nil value removes the key, as in Lua.
func (t *Table) Set(cle, valeur any) {
	if valeur == nil {
		delete(t.valeurs, cle)
		return
	}
	t.valeurs[cle] = valeur
}

// Get returns the value under the key, or nil. Nil-safe.
func (t *Table) Get(cle any) any {
	if t == nil {
		return nil
	}
	return t.valeurs[cle]
}

// Sous returns the sub-table under the key, or nil. Nil-safe.
func (t *Table) Sous(cle any) *Table {
	sous, _ := t.Get(cle).(*Table)
	return sous
}

// Texte returns the string under the key, or "". Nil-safe.
func (t *Table) Texte(cle any) string {
	s, _ := t.Get(cle).(string)
	return s
}

// Booleen returns true only when the key holds true. Nil-safe.
func (t *Table) Booleen(cle any) bool {
	b, _ := t.Get(cle).(bool)
	return b
}

// Entier returns a whole number under the key (a whole float is accepted). Nil-safe.
func (t *Table) Entier(cle any) (int64, bool) {
	switch v := t.Get(cle).(type) {
	case int64:
		return v, true
	case float64:
		if v == math.Trunc(v) && v >= -9e18 && v <= 9e18 {
			return int64(v), true
		}
	}
	return 0, false
}

// Len returns the number of keys. Nil-safe.
func (t *Table) Len() int {
	if t == nil {
		return 0
	}
	return len(t.valeurs)
}

// Cles returns the keys in a fixed order: whole numbers, then other numbers, then strings.
func (t *Table) Cles() []any {
	if t == nil {
		return nil
	}
	cles := make([]any, 0, len(t.valeurs))
	for cle := range t.valeurs {
		cles = append(cles, cle)
	}
	sort.Slice(cles, func(i, j int) bool { return avantCle(cles[i], cles[j]) })
	return cles
}

func rangCle(cle any) int {
	switch cle.(type) {
	case int64:
		return 0
	case float64:
		return 1
	}
	return 2
}

func avantCle(a, b any) bool {
	ra, rb := rangCle(a), rangCle(b)
	if ra != rb {
		return ra < rb
	}
	switch x := a.(type) {
	case int64:
		return x < b.(int64)
	case float64:
		return x < b.(float64)
	}
	return a.(string) < b.(string)
}

// Copie returns a deep copy of a value.
func Copie(valeur any) any {
	t, ok := valeur.(*Table)
	if !ok {
		return valeur
	}
	c := NouvelleTable()
	for cle, v := range t.valeurs {
		c.valeurs[cle] = Copie(v)
	}
	return c
}

// ---------------------------------------------------------------- reading

type analyseur struct {
	d          []byte
	p          int
	profondeur int
}

var errFin = errors.New("fin du fichier inattendue")

func (a *analyseur) erreur(msg string) error {
	return fmt.Errorf("%s (position %d)", msg, a.p)
}

func estEspace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == '\v'
}

func estChiffre(c byte) bool { return c >= '0' && c <= '9' }

func estLettre(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func estHex(c byte) bool {
	return estChiffre(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func (a *analyseur) fin() bool { return a.p >= len(a.d) }

// sauter skips spaces and comments.
func (a *analyseur) sauter() error {
	for !a.fin() {
		c := a.d[a.p]
		if estEspace(c) {
			a.p++
			continue
		}
		if c == '-' && a.p+1 < len(a.d) && a.d[a.p+1] == '-' {
			a.p += 2
			if niveau, apres, ok := a.ouvertureLongue(a.p); ok {
				a.p = apres
				if _, err := a.longue(niveau); err != nil {
					return err
				}
				continue
			}
			for !a.fin() && a.d[a.p] != '\n' {
				a.p++
			}
			continue
		}
		return nil
	}
	return nil
}

// ouvertureLongue checks for a long bracket ([[ or [==[) at pos. It returns its level and the position after it.
func (a *analyseur) ouvertureLongue(pos int) (int, int, bool) {
	if pos >= len(a.d) || a.d[pos] != '[' {
		return 0, 0, false
	}
	q, niveau := pos+1, 0
	for q < len(a.d) && a.d[q] == '=' {
		niveau++
		q++
	}
	if q < len(a.d) && a.d[q] == '[' {
		return niveau, q + 1, true
	}
	return 0, 0, false
}

// longue reads a long string. The position must be just after the opening bracket.
func (a *analyseur) longue(niveau int) (string, error) {
	// Lua skips one line break right after the opening bracket.
	if !a.fin() && (a.d[a.p] == '\r' || a.d[a.p] == '\n') {
		premier := a.d[a.p]
		a.p++
		if !a.fin() && (a.d[a.p] == '\r' || a.d[a.p] == '\n') && a.d[a.p] != premier {
			a.p++
		}
	}
	fermeture := []byte("]" + strings.Repeat("=", niveau) + "]")
	i := bytes.Index(a.d[a.p:], fermeture)
	if i < 0 {
		return "", a.erreur("chaîne longue non terminée")
	}
	texte := string(a.d[a.p : a.p+i])
	a.p += i + len(fermeture)
	return texte, nil
}

func (a *analyseur) identifiant() string {
	debut := a.p
	for !a.fin() && (estLettre(a.d[a.p]) || estChiffre(a.d[a.p])) {
		a.p++
	}
	return string(a.d[debut:a.p])
}

// nomSuivi reports whether the name at the current position is followed by "=" (and not "==").
func (a *analyseur) nomSuivi() bool {
	q := a.p
	for q < len(a.d) && (estLettre(a.d[q]) || estChiffre(a.d[q])) {
		q++
	}
	for q < len(a.d) && estEspace(a.d[q]) {
		q++
	}
	return q < len(a.d) && a.d[q] == '=' && (q+1 >= len(a.d) || a.d[q+1] != '=')
}

func (a *analyseur) attendre(c byte) error {
	if err := a.sauter(); err != nil {
		return err
	}
	if a.fin() || a.d[a.p] != c {
		return a.erreur(fmt.Sprintf("« %c » attendu", c))
	}
	a.p++
	return nil
}

// valeur reads one literal value. It returns nil (and no error) for the literal nil.
func (a *analyseur) valeur() (any, error) {
	if err := a.sauter(); err != nil {
		return nil, err
	}
	if a.fin() {
		return nil, errFin
	}
	c := a.d[a.p]
	switch {
	case c == '{':
		t, err := a.table()
		if err != nil {
			return nil, err
		}
		return t, nil
	case c == '"' || c == '\'':
		s, err := a.chaine()
		return s, err
	case c == '[':
		niveau, apres, ok := a.ouvertureLongue(a.p)
		if !ok {
			return nil, a.erreur("valeur non prise en charge")
		}
		a.p = apres
		s, err := a.longue(niveau)
		return s, err
	case estChiffre(c) || c == '-' || (c == '.' && a.p+1 < len(a.d) && estChiffre(a.d[a.p+1])):
		return a.nombre()
	case estLettre(c):
		mot := a.identifiant()
		switch mot {
		case "true":
			return true, nil
		case "false":
			return false, nil
		case "nil":
			return nil, nil
		}
		return nil, a.erreur("valeur non prise en charge : " + mot)
	}
	return nil, a.erreur("valeur non prise en charge")
}

// estLongue reports whether a "[" at the current position starts a long string (not a table key).
func (a *analyseur) estLongue() bool {
	_, _, ok := a.ouvertureLongue(a.p)
	return ok
}

// normaliserCle makes a number key with a whole value an integer key, as Lua does.
func normaliserCle(v any) (any, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case int64:
		return x, nil
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 9e18 {
			return int64(x), nil
		}
		return x, nil
	}
	return nil, errors.New("clé de table non prise en charge")
}

// table reads a table. The position must be on the opening brace.
func (a *analyseur) table() (*Table, error) {
	a.profondeur++
	defer func() { a.profondeur-- }()
	if a.profondeur > profondeurMax {
		return nil, a.erreur("tables trop imbriquées")
	}
	a.p++ // the opening brace
	t := NouvelleTable()
	var position int64
	for {
		if err := a.sauter(); err != nil {
			return nil, err
		}
		if a.fin() {
			return nil, errFin
		}
		if a.d[a.p] == '}' {
			a.p++
			return t, nil
		}
		var cle any
		switch {
		case a.d[a.p] == '[' && !a.estLongue():
			a.p++
			k, err := a.valeur()
			if err != nil {
				return nil, err
			}
			if err := a.attendre(']'); err != nil {
				return nil, err
			}
			if err := a.attendre('='); err != nil {
				return nil, err
			}
			if cle, err = normaliserCle(k); err != nil {
				return nil, a.erreur(err.Error())
			}
		case estLettre(a.d[a.p]) && a.nomSuivi():
			cle = a.identifiant()
			if err := a.attendre('='); err != nil {
				return nil, err
			}
		default:
			// A positional item. Lua counts it even when its value is nil.
			position++
			cle = position
		}
		valeur, err := a.valeur()
		if err != nil {
			return nil, err
		}
		t.Set(cle, valeur)
		if err := a.sauter(); err != nil {
			return nil, err
		}
		if a.fin() {
			return nil, errFin
		}
		switch a.d[a.p] {
		case ',', ';':
			a.p++
		case '}':
		default:
			return nil, a.erreur("« , » ou « } » attendu dans une table")
		}
	}
}

// chaine reads a quoted string with its escapes. The bytes are kept as they are (UTF-8 or any other bytes).
func (a *analyseur) chaine() (string, error) {
	q := a.d[a.p]
	a.p++
	var b []byte
	for {
		if a.fin() {
			return "", a.erreur("chaîne non terminée")
		}
		c := a.d[a.p]
		if c == q {
			a.p++
			return string(b), nil
		}
		if c == '\n' || c == '\r' {
			return "", a.erreur("chaîne non terminée (retour à la ligne)")
		}
		if c != '\\' {
			b = append(b, c)
			a.p++
			continue
		}
		a.p++
		if a.fin() {
			return "", errFin
		}
		e := a.d[a.p]
		a.p++
		switch e {
		case 'a':
			b = append(b, '\a')
		case 'b':
			b = append(b, '\b')
		case 'f':
			b = append(b, '\f')
		case 'n':
			b = append(b, '\n')
		case 'r':
			b = append(b, '\r')
		case 't':
			b = append(b, '\t')
		case 'v':
			b = append(b, '\v')
		case '\\', '"', '\'':
			b = append(b, e)
		case '\n', '\r':
			// Backslash before a line break: a line break in the string.
			b = append(b, '\n')
			if !a.fin() && (a.d[a.p] == '\n' || a.d[a.p] == '\r') && a.d[a.p] != e {
				a.p++
			}
		case 'x':
			if a.p+2 > len(a.d) || !estHex(a.d[a.p]) || !estHex(a.d[a.p+1]) {
				return "", a.erreur("échappement \\x incorrect")
			}
			v, _ := strconv.ParseUint(string(a.d[a.p:a.p+2]), 16, 8)
			b = append(b, byte(v))
			a.p += 2
		case 'z':
			for !a.fin() && estEspace(a.d[a.p]) {
				a.p++
			}
		case 'u':
			if a.fin() || a.d[a.p] != '{' {
				return "", a.erreur("échappement \\u incorrect")
			}
			a.p++
			debut := a.p
			for !a.fin() && estHex(a.d[a.p]) {
				a.p++
			}
			if a.p == debut || a.fin() || a.d[a.p] != '}' {
				return "", a.erreur("échappement \\u incorrect")
			}
			v, err := strconv.ParseUint(string(a.d[debut:a.p]), 16, 32)
			if err != nil || !utf8.ValidRune(rune(v)) {
				return "", a.erreur("caractère \\u incorrect")
			}
			a.p++
			b = utf8.AppendRune(b, rune(v))
		default:
			if !estChiffre(e) {
				return "", a.erreur("échappement inconnu")
			}
			v := int(e - '0')
			for n := 1; n < 3 && !a.fin() && estChiffre(a.d[a.p]); n++ {
				v = v*10 + int(a.d[a.p]-'0')
				a.p++
			}
			if v > 255 {
				return "", a.erreur("échappement décimal trop grand")
			}
			b = append(b, byte(v))
		}
	}
}

// nombre reads an integer, a float or a hexadecimal integer.
func (a *analyseur) nombre() (any, error) {
	debut := a.p
	negatif := false
	if a.d[a.p] == '-' {
		negatif = true
		a.p++
	}
	if a.p+1 < len(a.d) && a.d[a.p] == '0' && (a.d[a.p+1] == 'x' || a.d[a.p+1] == 'X') {
		a.p += 2
		hdebut := a.p
		for !a.fin() && estHex(a.d[a.p]) {
			a.p++
		}
		if a.p == hdebut {
			return nil, a.erreur("nombre hexadécimal incorrect")
		}
		v, err := strconv.ParseUint(string(a.d[hdebut:a.p]), 16, 64)
		if err != nil {
			return nil, a.erreur("nombre trop grand")
		}
		if negatif {
			return -int64(v), nil
		}
		return int64(v), nil
	}
	entier := true
	for !a.fin() && estChiffre(a.d[a.p]) {
		a.p++
	}
	if !a.fin() && a.d[a.p] == '.' {
		entier = false
		a.p++
		for !a.fin() && estChiffre(a.d[a.p]) {
			a.p++
		}
	}
	if !a.fin() && (a.d[a.p] == 'e' || a.d[a.p] == 'E') {
		entier = false
		a.p++
		if !a.fin() && (a.d[a.p] == '+' || a.d[a.p] == '-') {
			a.p++
		}
		cdebut := a.p
		for !a.fin() && estChiffre(a.d[a.p]) {
			a.p++
		}
		if a.p == cdebut {
			return nil, a.erreur("exposant incorrect")
		}
	}
	texte := string(a.d[debut:a.p])
	if entier {
		if v, err := strconv.ParseInt(texte, 10, 64); err == nil {
			return v, nil
		}
	}
	f, err := strconv.ParseFloat(texte, 64)
	if err != nil {
		return nil, a.erreur("nombre incorrect")
	}
	return f, nil
}

// Lire reads the statements `Name = literal` of a file and returns them by name.
// Any other code (a call, a loop, a local...) is refused.
func Lire(donnees []byte) (map[string]any, error) {
	a := &analyseur{d: donnees}
	res := map[string]any{}
	for {
		if err := a.sauter(); err != nil {
			return nil, err
		}
		if a.fin() {
			return res, nil
		}
		if a.d[a.p] == ';' {
			a.p++
			continue
		}
		if !estLettre(a.d[a.p]) {
			return nil, a.erreur("instruction attendue")
		}
		nom := a.identifiant()
		if err := a.attendre('='); err != nil {
			return nil, err
		}
		v, err := a.valeur()
		if err != nil {
			return nil, err
		}
		if v == nil {
			delete(res, nom)
		} else {
			res[nom] = v
		}
	}
}

// ---------------------------------------------------------------- writing

// Ecrire returns the Lua code `nom = valeur` (with a final line break). Reading it back gives the same data.
func Ecrire(nom string, valeur any) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(nom + " = ")
	if err := ecrireValeur(&b, valeur, 0); err != nil {
		return nil, err
	}
	b.WriteString("\n")
	return b.Bytes(), nil
}

func ecrireValeur(b *bytes.Buffer, valeur any, niveau int) error {
	switch x := valeur.(type) {
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case int:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return errors.New("nombre non prévu dans les données")
		}
		s := strconv.FormatFloat(x, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		b.WriteString(s)
	case string:
		ecrireChaine(b, x)
	case *Table:
		return ecrireTable(b, x, niveau)
	default:
		return errors.New("valeur non prise en charge à écrire")
	}
	return nil
}

func ecrireChaine(b *bytes.Buffer, s string) {
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(b, "\\%03d", c)
		default:
			// Other bytes (UTF-8 included) are written as they are.
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
}

func ecrireTable(b *bytes.Buffer, t *Table, niveau int) error {
	if t.Len() == 0 {
		b.WriteString("{}")
		return nil
	}
	b.WriteString("{\n")
	for _, cle := range t.Cles() {
		b.WriteString(strings.Repeat("\t", niveau+1))
		b.WriteString("[")
		switch k := cle.(type) {
		case string:
			ecrireChaine(b, k)
		case int64:
			b.WriteString(strconv.FormatInt(k, 10))
		default:
			if err := ecrireValeur(b, k, niveau+1); err != nil {
				return err
			}
		}
		b.WriteString("] = ")
		if err := ecrireValeur(b, t.valeurs[cle], niveau+1); err != nil {
			return err
		}
		b.WriteString(",\n")
	}
	b.WriteString(strings.Repeat("\t", niveau))
	b.WriteString("}")
	return nil
}
