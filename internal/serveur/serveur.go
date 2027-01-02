// Package serveur talks to the CalimeHV server: the settings, the characters' choices and the game files.
//
// Every request carries the access token in the Authorization header. The token is never put in an error
// message, and redirects are never followed (the token must not go to another address).
package serveur

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DelaiSecondes is the time allowed for one request.
	DelaiSecondes = 60
	// TailleMaxCompressee is the largest gzip body sent, in bytes (8 MB).
	TailleMaxCompressee = 8 * 1024 * 1024
	// TailleMaxLue is the largest file read, once unzipped (40 MB, as the server accepts).
	TailleMaxLue = 40 * 1024 * 1024
)

// Boites are the five checkboxes of the settings. Each one is one group of saved parts.
type Boites struct {
	Stock   bool `json:"stock"`
	Ventes  bool `json:"ventes"`
	Or      bool `json:"or"`
	Metiers bool `json:"metiers"`
	Scans   bool `json:"scans"`
}

// Personnage is one character choice kept on the server.
type Personnage struct {
	Royaume string `json:"royaume"`
	Nom     string `json:"nom"`
	Coche   bool   `json:"coche"`
	Date    int64  `json:"date"`
}

// Reglages is the answer of GET /api/envoi/reglages.
type Reglages struct {
	Format      int              `json:"format"`
	Boites      Boites           `json:"boites"`
	BoitesDates map[string]int64 `json:"boites_dates"` // date of the last choice of each box, 0 = never chosen
	Personnages []Personnage     `json:"personnages"`
	NomBnet     string           `json:"nom_battlenet"` // the BattleTag without its #1234 part
	Efface      int64            `json:"efface"`        // last erasure on the server, 0 if never
}

// DateBoite returns the date of the last choice of one box ("stock", "ventes", "or", "metiers", "scans"),
// 0 when never chosen or when the server did not send the dates. Nil-safe.
func (r Reglages) DateBoite(nom string) int64 {
	return r.BoitesDates[nom]
}

// Bilan is the answer of a file upload.
type Bilan struct {
	Changed bool
	Summary map[string]any
}

// Identite is what the program tells the server about itself on every request, as headers: its own version, its
// system ("windows" or "mac") and the version of the addon installed on this PC. An empty field is not sent (the
// server then keeps what it knows, or counts the version as unknown).
type Identite struct {
	Programme string
	Systeme   string
	Addon     string
}

// Client sends requests to one server with one access token.
type Client struct {
	Serveur  string // address without a trailing slash
	Acces    string // never printed
	HTTP     *http.Client
	Identite Identite // sent on every request (see Identite)
	// Suivi, when set, is told the bytes received while an answer is read (progress of a download).
	Suivi func(recu int64)
}

// VerifierAdresse returns the server address without a trailing slash, or an error.
// Plain http is allowed only for localhost and private LAN addresses. Anything else must use https.
func VerifierAdresse(adresse string) (string, error) {
	adresse = strings.TrimSpace(adresse)
	u, err := url.Parse(adresse)
	if err != nil {
		return "", errors.New("Adresse du serveur invalide.")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", errors.New("Adresse du serveur invalide. Exemple : https://serveur.exemple.fr")
	}
	if u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || u.User != nil {
		return "", errors.New("Adresse du serveur invalide : pas de ?, de # ni de mot de passe dans l'adresse.")
	}
	if u.Scheme == "http" && !HoteLocalOuPrive(u.Hostname()) {
		return "", errors.New("Adresse en http refusée : seuls localhost et le réseau local sont permis. " +
			"Utilise https.")
	}
	return strings.TrimRight(adresse, "/"), nil
}

// HoteLocalOuPrive reports whether the host is localhost, a loopback address or a private LAN address.
func HoteLocalOuPrive(hote string) bool {
	if hote == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(hote)
	if err != nil {
		return false
	}
	return ip.IsLoopback() || (ip.IsPrivate() && !ip.IsUnspecified())
}

// Nouveau checks the address and returns a client. No request is sent here.
func Nouveau(adresse, acces string) (*Client, error) {
	base, err := VerifierAdresse(adresse)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(acces) == "" {
		return nil, errors.New("Accès absent dans les réglages du programme.")
	}
	return &Client{
		Serveur: base,
		Acces:   acces,
		HTTP: &http.Client{
			Timeout: DelaiSecondes * time.Second,
			// Keep the first answer: a redirect is then seen and refused, never followed.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// demander sends one request and returns its status and body (at most 1 MB read).
func (c *Client) demander(methode, chemin, typeCorps string, corps []byte, entetes map[string]string) (int, []byte, error) {
	return c.demanderLimite(methode, chemin, typeCorps, corps, entetes, 1<<20)
}

// demanderLimite is demander with a limit on the body read (limite bytes at most).
func (c *Client) demanderLimite(methode, chemin, typeCorps string, corps []byte, entetes map[string]string,
	limite int64) (int, []byte, error) {
	var lecteur io.Reader
	if corps != nil {
		lecteur = bytes.NewReader(corps)
	}
	req, err := http.NewRequest(methode, c.Serveur+chemin, lecteur)
	if err != nil {
		return 0, nil, errors.New("Adresse du serveur invalide.")
	}
	req.Header.Set("Authorization", "Bearer "+c.Acces)
	req.Header.Set("User-Agent", "CalimeHV-raccourci")
	// The program's identity (see Identite): only the fields that are known.
	if c.Identite.Programme != "" {
		req.Header.Set("X-CalimeHV-Programme", c.Identite.Programme)
	}
	if c.Identite.Systeme != "" {
		req.Header.Set("X-CalimeHV-Systeme", c.Identite.Systeme)
	}
	if c.Identite.Addon != "" {
		req.Header.Set("X-CalimeHV-Addon", c.Identite.Addon)
	}
	if typeCorps != "" {
		req.Header.Set("Content-Type", typeCorps)
	}
	for cle, valeur := range entetes {
		req.Header.Set(cle, valeur)
	}
	rep, err := c.HTTP.Do(req)
	if err != nil {
		return 0, nil, errors.New("Serveur injoignable ou délai dépassé. Vérifie l'adresse et que le serveur tourne.")
	}
	defer rep.Body.Close()
	var corpsRecu io.Reader = rep.Body
	if c.Suivi != nil {
		corpsRecu = &compteur{source: rep.Body, suivi: c.Suivi}
	}
	donnees, err := io.ReadAll(io.LimitReader(corpsRecu, limite))
	if err != nil {
		return 0, nil, errors.New("Connexion coupée pendant la réponse du serveur.")
	}
	if rep.StatusCode >= 300 && rep.StatusCode < 400 {
		return 0, nil, fmt.Errorf("Le serveur répond par une redirection (%d). Envoi arrêté, "+
			"l'accès n'a pas été renvoyé.", rep.StatusCode)
	}
	return rep.StatusCode, donnees, nil
}

// compteur tells suivi how many bytes have been read so far.
type compteur struct {
	source io.Reader
	recu   int64
	suivi  func(recu int64)
}

func (c *compteur) Read(p []byte) (int, error) {
	n, err := c.source.Read(p)
	c.recu += int64(n)
	c.suivi(c.recu)
	return n, err
}

// erreurHTTP turns a refused answer into a short French message.
func erreurHTTP(code int, corps []byte) error {
	var reponse struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(corps, &reponse) == nil && strings.TrimSpace(reponse.Error) != "" {
		return fmt.Errorf("%s (%d)", strings.TrimSpace(reponse.Error), code)
	}
	switch code {
	case 401:
		return errors.New("Accès refusé par le serveur (401). Demande au responsable un nouveau programme.")
	case 403:
		return errors.New("Accès refusé par le serveur (403).")
	case 413:
		return errors.New("Fichier trop gros pour le serveur (413).")
	case 422:
		return errors.New("Contenu refusé par le serveur (422).")
	}
	return fmt.Errorf("Erreur %d du serveur.", code)
}

// lireReglages reads the answer of a settings request.
func lireReglages(code int, corps []byte) (Reglages, error) {
	if code != 200 {
		return Reglages{}, erreurHTTP(code, corps)
	}
	var r Reglages
	if err := json.Unmarshal(corps, &r); err != nil || r.Format != 1 {
		return Reglages{}, errors.New("Réponse inattendue du serveur (réglages).")
	}
	return r, nil
}

// Reglages reads the boxes, the characters' choices and the member's account characters.
func (c *Client) Reglages() (Reglages, error) {
	code, corps, err := c.demander("GET", "/api/envoi/reglages", "", nil, nil)
	if err != nil {
		return Reglages{}, err
	}
	return lireReglages(code, corps)
}

// EnvoyerPersonnages sends the characters whose choice changed. The server keeps the newest date.
func (c *Client) EnvoyerPersonnages(liste []Personnage) (Reglages, error) {
	if liste == nil {
		liste = []Personnage{}
	}
	corps, err := json.Marshal(map[string]any{"personnages": liste})
	if err != nil {
		return Reglages{}, errors.New("Choix impossibles à préparer pour l'envoi.")
	}
	code, rep, err := c.demander("PUT", "/api/envoi/reglages", "application/json", corps, nil)
	if err != nil {
		return Reglages{}, err
	}
	return lireReglages(code, rep)
}

// EnvoyerBoites sends the five boxes. The server keeps them as the reference value for the member.
func (c *Client) EnvoyerBoites(b Boites) (Reglages, error) {
	corps, err := json.Marshal(map[string]any{"boites": b})
	if err != nil {
		return Reglages{}, errors.New("Cases impossibles à préparer pour l'envoi.")
	}
	code, rep, err := c.demander("PUT", "/api/envoi/reglages", "application/json", corps, nil)
	if err != nil {
		return Reglages{}, err
	}
	return lireReglages(code, rep)
}

// EnvoyerFichier sends one file (genre "addon" or "auctionator"), gzipped. mtime is the file's time in seconds.
func (c *Client) EnvoyerFichier(genre string, donnees []byte, mtime int64) (Bilan, error) {
	if genre != "addon" && genre != "auctionator" {
		return Bilan{}, errors.New("Genre de fichier inconnu.")
	}
	if int64(len(donnees)) > TailleMaxLue {
		return Bilan{}, errors.New("Fichier trop gros une fois lu : 40 Mo au plus. Rien n'a été envoyé.")
	}
	var gz bytes.Buffer
	w, err := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if err != nil {
		return Bilan{}, errors.New("Compression impossible.")
	}
	if _, err := w.Write(donnees); err != nil {
		return Bilan{}, errors.New("Compression impossible.")
	}
	if err := w.Close(); err != nil {
		return Bilan{}, errors.New("Compression impossible.")
	}
	if gz.Len() > TailleMaxCompressee {
		return Bilan{}, errors.New("Fichier trop gros (plus de 8 Mo compressé). Rien n'a été envoyé.")
	}
	code, corps, err := c.demander("POST", "/api/envoi/"+genre, "application/octet-stream", gz.Bytes(),
		map[string]string{
			"Content-Encoding":  "gzip",
			"X-Fichier-Modifie": strconv.FormatInt(mtime, 10),
		})
	if err != nil {
		return Bilan{}, err
	}
	if code != 200 {
		return Bilan{}, erreurHTTP(code, corps)
	}
	var rep struct {
		Ok      bool           `json:"ok"`
		Changed bool           `json:"changed"`
		Summary map[string]any `json:"summary"`
	}
	if err := json.Unmarshal(corps, &rep); err != nil || !rep.Ok {
		return Bilan{}, errors.New("Réponse inattendue du serveur.")
	}
	return Bilan{Changed: rep.Changed, Summary: rep.Summary}, nil
}

// Publication is one published file (the program for one system, or the addon), as the server describes it.
type Publication struct {
	Version string `json:"version"`
	Sha256  string `json:"sha256"`
	Taille  int64  `json:"taille"`
}

// Versions is the answer of GET /api/livraison/versions. A system or the addon that is not published has no
// entry (nil here).
type Versions struct {
	Programme map[string]*Publication `json:"programme"`
	Addon     *Publication            `json:"addon"`
}

// Versions reads the published versions. Nothing is written.
func (c *Client) Versions() (Versions, error) {
	code, corps, err := c.demander("GET", "/api/livraison/versions", "", nil, nil)
	if err != nil {
		return Versions{}, err
	}
	if code != 200 {
		return Versions{}, erreurHTTP(code, corps)
	}
	var v Versions
	if err := json.Unmarshal(corps, &v); err != nil {
		return Versions{}, errors.New("Réponse inattendue du serveur (versions).")
	}
	return v, nil
}

// Telecharger reads one file the server serves (the program or the addon zip). It refuses a file bigger than
// limite bytes. The token is sent as on every call, and no redirect is followed.
func (c *Client) Telecharger(chemin string, limite int64) ([]byte, error) {
	code, corps, err := c.demanderLimite("GET", chemin, "", nil, nil, limite+1)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, erreurHTTP(code, corps)
	}
	if int64(len(corps)) > limite {
		return nil, errors.New("Fichier trop gros pour le programme : téléchargement arrêté.")
	}
	return corps, nil
}

// EnvoyerCase sends one box (name as in Boites: "stock", "ventes", "or", "metiers", "scans") with its new state.
// The server answers with all the settings; the other boxes are not sent, so a change made on the site is kept.
func (c *Client) EnvoyerCase(nom string, coche bool) (Reglages, error) {
	corps, err := json.Marshal(map[string]any{"boites": map[string]bool{nom: coche}})
	if err != nil {
		return Reglages{}, errors.New("Case impossible à préparer pour l'envoi.")
	}
	code, rep, err := c.demander("PUT", "/api/envoi/reglages", "application/json", corps, nil)
	if err != nil {
		return Reglages{}, err
	}
	return lireReglages(code, rep)
}

// TailleMaxRecettesGuilde is the largest guild recipes answer accepted, in bytes (10 MB).
const TailleMaxRecettesGuilde = 10 * 1024 * 1024

// RecettesGuilde reads the guild recipes (GET /api/livraison/guilde). Nothing is written. At most 10 MB are
// read; a bigger answer is refused, and no redirect is followed.
func (c *Client) RecettesGuilde() ([]byte, error) {
	code, corps, err := c.demanderLimite("GET", "/api/livraison/guilde", "", nil, nil, TailleMaxRecettesGuilde+1)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, erreurHTTP(code, corps)
	}
	if int64(len(corps)) > TailleMaxRecettesGuilde {
		return nil, errors.New("Recettes de guilde trop grosses (plus de 10 Mo). Rien n'a été écrit.")
	}
	return corps, nil
}
