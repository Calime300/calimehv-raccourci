package veille

import (
	"path/filepath"
	"testing"
	"time"
)

// The tests never read the registry, never list real processes and never start a program.

// pick returns the value of a turn; past the end of the list, the last value repeats.
func pick[T any](liste []T, i int) T {
	if i >= len(liste) {
		return liste[len(liste)-1]
	}
	return liste[i]
}

// arret is the panic used by the fake clocks to stop a loop that would never end.
type arret struct{}

// lancer runs f and reports whether it stopped on its own (false: it hit the limit).
func lancer(f func()) (finie bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(arret); !ok {
				panic(r)
			}
			finie = false
		}
	}()
	f()
	return true
}

func TestWowDansListe(t *testing.T) {
	dossier := filepath.Join("C:", "Jeux", "_forever_")
	exe := filepath.Join(dossier, "Wow.exe")
	autre := filepath.Join("C:", "Autre")
	cas := []struct {
		nom     string
		liste   []Processus
		dossier string
		voulu   bool
	}{
		{"liste vide", nil, dossier, false},
		{"autre programme", []Processus{{Nom: "notepad.exe", Chemin: exe}}, dossier, false},
		{"même dossier", []Processus{{Nom: "Wow.exe", Chemin: exe}}, dossier, true},
		{"casse du nom libre", []Processus{{Nom: "WOW.EXE", Chemin: exe}}, dossier, true},
		{"autre dossier", []Processus{{Nom: "Wow.exe", Chemin: filepath.Join(autre, "Wow.exe")}}, dossier, false},
		{"chemin illisible : le nom suffit", []Processus{{Nom: "Wow.exe", Chemin: ""}}, dossier, true},
		{"aucun dossier mémorisé : le nom suffit", []Processus{{Nom: "Wow.exe", Chemin: filepath.Join(autre, "Wow.exe")}}, "", true},
		{"deux processus, le second est le bon", []Processus{
			{Nom: "Wow.exe", Chemin: filepath.Join(autre, "Wow.exe")},
			{Nom: "Wow.exe", Chemin: exe},
		}, dossier, true},
	}
	for _, c := range cas {
		if got := WowDansListe(c.liste, c.dossier); got != c.voulu {
			t.Errorf("%s : %v, attendu %v", c.nom, got, c.voulu)
		}
	}
}

func TestLance(t *testing.T) {
	cas := []struct {
		premier, avant, maintenant, voulu bool
	}{
		{true, false, true, false},  // first check: reference only
		{false, false, true, true},  // closed, then open: start
		{false, true, true, false},  // still open: no new start
		{false, true, false, false}, // closing: nothing
		{false, false, false, false},
	}
	for _, c := range cas {
		if got := Lance(c.premier, c.avant, c.maintenant); got != c.voulu {
			t.Errorf("Lance(%v,%v,%v) = %v, attendu %v", c.premier, c.avant, c.maintenant, got, c.voulu)
		}
	}
}

func TestRemplace(t *testing.T) {
	ref := Empreinte{Present: true, Taille: 100, Date: 1}
	cas := []struct {
		nom   string
		now   Empreinte
		voulu bool
	}{
		{"identique", Empreinte{Present: true, Taille: 100, Date: 1}, false},
		{"taille changée", Empreinte{Present: true, Taille: 120, Date: 1}, true},
		{"date changée", Empreinte{Present: true, Taille: 100, Date: 2}, true},
		{"fichier absent un instant", Empreinte{}, false},
	}
	for _, c := range cas {
		if got := Remplace(ref, c.now); got != c.voulu {
			t.Errorf("%s : %v, attendu %v", c.nom, got, c.voulu)
		}
	}
	if Remplace(Empreinte{}, Empreinte{Present: true, Taille: 5, Date: 5}) {
		t.Error("sans référence, rien n'est considéré comme remplacé")
	}
}

// fauxVeille is a watch whose calls are all fake. Each turn is one Attendre call.
type fauxVeille struct {
	actif                             []bool // value of Actif at each turn; the last one repeats
	wow                               []bool // WoW open at each turn; the last one repeats
	empreinte                         []Empreinte
	fenetre                           bool
	tours                             int
	lancements, liberations, relances int
	limite                            int // turns before the fake clock stops the loop
}

func (f *fauxVeille) deps() VeilleDeps {
	return VeilleDeps{
		Actif:          func() bool { return pick(f.actif, f.tours) },
		Empreinte:      func() Empreinte { return pick(f.empreinte, f.tours) },
		WowOuvert:      func() bool { return pick(f.wow, f.tours) },
		FenetreOuverte: func() bool { return f.fenetre },
		Lancer:         func() { f.lancements++ },
		Liberer:        func() { f.liberations++ },
		Relancer:       func() { f.relances++ },
		Attendre: func(time.Duration) {
			f.tours++
			if f.tours >= f.limite {
				panic(arret{})
			}
		},
	}
}

var refExe = Empreinte{Present: true, Taille: 10, Date: 1}

func TestBoucleOuvreALOuvertureDeWow(t *testing.T) {
	// closed (first check), closed, open (start), open, closed, open (start again).
	f := &fauxVeille{
		actif:     []bool{true, true, true, true, true, true, false},
		empreinte: []Empreinte{refExe},
		wow:       []bool{false, false, true, true, false, true},
		limite:    20,
	}
	lance := lancer(func() { BoucleVeille(f.deps(), refExe) })
	if !lance {
		t.Fatal("la boucle aurait dû s'arrêter quand la valeur disparaît")
	}
	if f.lancements != 2 {
		t.Errorf("lancements = %d, attendu 2", f.lancements)
	}
}

func TestBoucleNeLanceRienSiWowDejaOuvertAuDepart(t *testing.T) {
	f := &fauxVeille{
		actif:     []bool{true, true, true, false},
		empreinte: []Empreinte{refExe},
		wow:       []bool{true, true, true, true},
		limite:    20,
	}
	lancer(func() { BoucleVeille(f.deps(), refExe) })
	if f.lancements != 0 {
		t.Errorf("WoW déjà ouvert au premier tour : %d fenêtre(s) lancée(s), attendu 0", f.lancements)
	}
}

func TestBoucleNeLanceRienSiFenetreOuverte(t *testing.T) {
	f := &fauxVeille{
		actif:     []bool{true, true, true, false},
		empreinte: []Empreinte{refExe},
		wow:       []bool{false, true, true, true},
		fenetre:   true,
		limite:    20,
	}
	lancer(func() { BoucleVeille(f.deps(), refExe) })
	if f.lancements != 0 {
		t.Errorf("fenêtre déjà ouverte : %d lancement(s), attendu 0", f.lancements)
	}
}

func TestBoucleSArreteQuandLaValeurDisparait(t *testing.T) {
	f := &fauxVeille{
		actif:     []bool{true, true, false},
		empreinte: []Empreinte{refExe},
		wow:       []bool{false},
		limite:    20,
	}
	lancer(func() { BoucleVeille(f.deps(), refExe) })
	if f.tours != 2 || f.relances != 0 || f.liberations != 0 {
		t.Errorf("tours=%d relances=%d liberations=%d, attendu 2, 0, 0", f.tours, f.relances, f.liberations)
	}
}

func TestBoucleRelanceLaNouvelleVersion(t *testing.T) {
	nouveau := Empreinte{Present: true, Taille: 99, Date: 7}
	f := &fauxVeille{
		actif:     []bool{true},
		empreinte: []Empreinte{refExe, {}, nouveau}, // the file is absent for one turn, then replaced
		wow:       []bool{false},
		limite:    20,
	}
	lancer(func() { BoucleVeille(f.deps(), refExe) })
	if f.liberations != 1 || f.relances != 1 {
		t.Errorf("liberations=%d relances=%d, attendu 1 et 1", f.liberations, f.relances)
	}
	if f.tours != 2 {
		t.Errorf("tours = %d, attendu 2 (fichier absent un instant : pas d'arrêt)", f.tours)
	}
}

// fauxFermeture is a window's watch with a fake clock and fake state.
type fauxFermeture struct {
	wow        []bool
	cocheCase  bool
	pret       bool
	echec      bool
	maintenant time.Time
	quitte     int
	tours      int
	limite     int
}

func (f *fauxFermeture) deps() FermetureDeps {
	return FermetureDeps{
		Case:           func() bool { return f.cocheCase },
		WowOuvert:      func() bool { return pick(f.wow, f.tours) },
		PretPourFermer: func() bool { return f.pret },
		EchecEnvoi:     func() bool { return f.echec },
		Quitter:        func() { f.quitte++ },
		Attendre: func(d time.Duration) {
			f.tours++
			f.maintenant = f.maintenant.Add(d)
			if f.tours >= f.limite {
				panic(arret{})
			}
		},
		Maintenant: func() time.Time { return f.maintenant },
	}
}

// Each check is 2 s after the one before: check k happens at 1000 s + 2k s.
func TestSurveillerFermetureApresDelaiApresWow(t *testing.T) {
	// open at checks 0 to 2, closed from check 3 (1006 s) on.
	f := &fauxFermeture{
		wow:        []bool{true, true, true, false},
		cocheCase:  true,
		pret:       true,
		maintenant: time.Unix(1000, 0),
		limite:     100,
	}
	if !lancer(func() { SurveillerFermeture(f.deps()) }) {
		t.Fatal("la fenêtre aurait dû se fermer")
	}
	if f.quitte != 1 {
		t.Fatalf("quitte = %d, attendu 1", f.quitte)
	}
	// 1006 s + 10 s = 1016 s, which is check 8.
	if f.tours != 8 {
		t.Errorf("fermée au tour %d, attendu 8 (10 s après la fermeture de WoW)", f.tours)
	}
}

func TestSurveillerFermetureCompteDepuisLaDerniereFermeture(t *testing.T) {
	// closed at check 1 (1002 s), open again at check 4, closed for good from check 6 (1012 s).
	f := &fauxFermeture{
		wow:        []bool{true, false, false, false, true, true, false},
		cocheCase:  true,
		pret:       true,
		maintenant: time.Unix(1000, 0),
		limite:     100,
	}
	if !lancer(func() { SurveillerFermeture(f.deps()) }) {
		t.Fatal("la fenêtre aurait dû se fermer")
	}
	// 1012 s + 10 s = 1022 s, which is check 11.
	if f.tours != 11 {
		t.Errorf("fermée au tour %d, attendu 11 : le compte doit repartir à la réouverture de WoW", f.tours)
	}
}

func TestSurveillerFermetureNeFermePasSiEchecOuCaseDecochee(t *testing.T) {
	f := &fauxFermeture{
		wow:        []bool{true, false},
		cocheCase:  true,
		pret:       true,
		echec:      true,
		maintenant: time.Unix(1000, 0),
		limite:     40,
	}
	if lancer(func() { SurveillerFermeture(f.deps()) }) {
		t.Fatal("après un échec d'envoi la surveillance devrait rester en attente")
	}
	if f.quitte != 0 {
		t.Errorf("échec d'envoi : la fenêtre s'est fermée (%d fois)", f.quitte)
	}

	g := &fauxFermeture{
		wow:        []bool{true, false},
		cocheCase:  false,
		pret:       true,
		maintenant: time.Unix(1000, 0),
		limite:     40,
	}
	lancer(func() { SurveillerFermeture(g.deps()) })
	if g.quitte != 0 {
		t.Errorf("case décochée : la fenêtre s'est fermée (%d fois)", g.quitte)
	}
}

func TestDoitFermer(t *testing.T) {
	ok := EtatFermeture{CaseCochee: true, VuOuvert: true, Ferme: DelaiFermeture, PretPourFermer: true}
	if !DoitFermer(ok) {
		t.Fatal("cas complet : la fenêtre doit se fermer")
	}
	cas := []struct {
		nom string
		e   EtatFermeture
	}{
		{"case décochée", EtatFermeture{CaseCochee: false, VuOuvert: true, Ferme: DelaiFermeture, PretPourFermer: true}},
		{"WoW jamais vu ouvert", EtatFermeture{CaseCochee: true, Ferme: DelaiFermeture, PretPourFermer: true}},
		{"WoW encore ouvert", EtatFermeture{CaseCochee: true, VuOuvert: true, WowOuvert: true, PretPourFermer: true}},
		{"trop tôt", EtatFermeture{CaseCochee: true, VuOuvert: true, Ferme: DelaiFermeture - time.Second, PretPourFermer: true}},
		{"envoi ou mise à jour en cours", EtatFermeture{CaseCochee: true, VuOuvert: true, Ferme: DelaiFermeture}},
		{"dernier envoi en échec", EtatFermeture{CaseCochee: true, VuOuvert: true, Ferme: DelaiFermeture, PretPourFermer: true, EchecEnvoi: true}},
	}
	for _, c := range cas {
		if DoitFermer(c.e) {
			t.Errorf("%s : la fenêtre ne doit pas se fermer", c.nom)
		}
	}
}
