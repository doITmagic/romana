package baza

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Valorile din tabelul de flexiuni dexonline. Neutrul e trecut masculin la singular și feminin la plural.
const (
	Masculin, Feminin = 1, 2
	Singular, Plural  = 1, 2
	NomAc             = 1
	Nearticulat       = 1
	Articulat         = 2
)

type Flexiune struct {
	ID                       int
	Descriere, Tip           string
	Gen, Numar, Caz, Articol int
}

func (f *Flexiune) Substantiv() bool { return strings.HasPrefix(f.Descriere, "Substantiv") }
func (f *Flexiune) Propriu() bool    { return f.Tip == "SP" }
func (f *Flexiune) Adjectiv() bool   { return strings.HasPrefix(f.Descriere, "Adjectiv") }
func (f *Flexiune) Verb() bool       { return strings.HasPrefix(f.Descriere, "Verb") }
func (f *Flexiune) Pers3() bool      { return strings.Contains(f.Descriere, "persoana a III-a") }

// Citire e un fel în care se poate citi o formă: cuvântul de bază și ce formă a lui este.
type Citire struct {
	Forma, Lema string
	Lexem       int
	F           *Flexiune
	Recomandat  bool
	Adjectival  bool // adjectiv, chiar dacă dexonline îl declină ca substantiv („gravidă”)
	Lipit       bool // există doar legat cu cratimă de alt cuvânt
}

type Baza struct {
	db       *sql.DB
	flexiuni map[int]*Flexiune
	Doom     *Doom

	mu     sync.Mutex
	forme  map[string][]Citire
	lexeme map[int][]Citire
}

const maxCache = 100_000

func Deschide(cale string) (*Baza, error) {
	db, err := sql.Open("sqlite", "file:"+cale+"?mode=ro&immutable=1")
	if err != nil {
		return nil, err
	}
	b := &Baza{db: db, flexiuni: map[int]*Flexiune{}, forme: map[string][]Citire{}, lexeme: map[int][]Citire{}}
	if err := b.incarca(); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return b, nil
}

func (b *Baza) Inchide() error { return b.db.Close() }

func (b *Baza) incarca() (err error) {
	r, err := b.db.Query(`SELECT id, descriere, tip, gen, numar, caz, articol FROM flexiune`)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	for r.Next() {
		f := &Flexiune{}
		if err := r.Scan(&f.ID, &f.Descriere, &f.Tip, &f.Gen, &f.Numar, &f.Caz, &f.Articol); err != nil {
			return err
		}
		b.flexiuni[f.ID] = f
	}
	if err := r.Err(); err != nil {
		return err
	}
	b.Doom, err = incarcaDoom(b.db)
	return err
}

func (b *Cititor) cauta(conditie string, arg any) []Citire {
	var out []Citire
	b.randuri(func(r *sql.Rows) error {
		var x Citire
		var fl int
		if err := r.Scan(&x.Forma, &x.Lema, &x.Lexem, &fl, &x.Recomandat, &x.Lipit, &x.Adjectival); err != nil {
			return err
		}
		if x.F = b.flexiuni[fl]; x.F != nil {
			x.Adjectival = x.Adjectival || x.F.Adjectiv()
			out = append(out, x)
		}
		return nil
	}, `SELECT f.forma, l.lema, l.id, f.flexiune, f.recomandat, f.lipit, l.tip IN ('AF', 'AM', 'AN')
		FROM forma f JOIN lexem l ON l.id = f.lexem WHERE `+conditie, arg)
	return out
}

// Cititor caută în bază pentru o singură verificare. Ține minte prima eroare, ca bufio.Scanner: după căutări se
// întreabă Err, pentru că o bază care nu se poate citi nu are voie să arate ca „nicio greșeală”.
type Cititor struct {
	*Baza
	ctx context.Context
	err error
}

func (b *Baza) Cititor(ctx context.Context) *Cititor { return &Cititor{Baza: b, ctx: ctx} }

func (b *Cititor) Err() error { return b.err }

func (b *Cititor) eroare(err error) {
	if b.err == nil && err != nil {
		b.err = fmt.Errorf("citirea bazei: %w", err)
	}
}

// randuri rulează o interogare și cheamă ia pentru fiecare rând.
func (b *Cititor) randuri(ia func(*sql.Rows) error, q string, arg ...any) {
	if b.err != nil {
		return
	}
	r, err := b.db.QueryContext(b.ctx, q, arg...)
	if err != nil {
		b.eroare(err)
		return
	}
	defer func() { b.eroare(r.Close()) }()
	for r.Next() {
		if err := ia(r); err != nil {
			b.eroare(err)
			return
		}
	}
	b.eroare(r.Err())
}

func dinCache[K comparable](c *Cititor, m *map[K][]Citire, k K, conditie string) []Citire {
	c.mu.Lock()
	out, ok := (*m)[k]
	c.mu.Unlock()
	if ok {
		return out
	}
	if out = c.cauta(conditie, k); c.err != nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(*m) >= maxCache {
		*m = map[K][]Citire{}
	}
	(*m)[k] = out
	return out
}

func Capitala(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + strings.ToLower(s[n:])
}

// Citiri dă toate citirile formei: cum e scrisă, cu literă mică și cu inițială mare.
func (b *Cititor) Citiri(forma string) []Citire {
	var out []Citire
	vazute := map[string]bool{}
	for _, f := range []string{forma, strings.ToLower(forma), Capitala(forma)} {
		if !vazute[f] {
			vazute[f] = true
			out = append(out, dinCache(b, &b.forme, f, "f.forma = ?")...)
		}
	}
	return out
}

// Intregi lasă deoparte formele care există doar legate cu cratimă.
func (b *Cititor) Intregi(forma string) []Citire {
	var out []Citire
	for _, c := range b.Citiri(forma) {
		if !c.Lipit {
			out = append(out, c)
		}
	}
	return out
}

// Forme dă formele unui lexem care îndeplinesc condiția, fiecare o dată.
func (b *Cititor) Forme(lexem int, bun func(Citire) bool) []string {
	var out []string
	vazute := map[string]bool{}
	for _, c := range dinCache(b, &b.lexeme, lexem, "f.lexem = ?") {
		if bun(c) && !vazute[c.Forma] {
			vazute[c.Forma] = true
			out = append(out, c.Forma)
		}
	}
	return out
}

func (b *Cititor) Lexeme(lema string) []int {
	var out []int
	b.randuri(func(r *sql.Rows) error {
		var id int
		err := r.Scan(&id)
		out = append(out, id)
		return err
	}, `SELECT id FROM lexem WHERE lema = ?`, lema)
	return out
}

type Definitie struct {
	Text  string `json:"text"`
	Sursa string `json:"sursa"`
}

// Definitii dă sensurile unui cuvânt de bază: întâi cele ordonate pe sensuri de dexonline, apoi, dacă lipsesc,
// definițiile din dicționare, de la cel mai important.
func (b *Cititor) Definitii(lema string, cate int) []Definitie {
	out := b.definitii(`SELECT DISTINCT s.text, 'dexonline', s.ordine FROM lexem l JOIN intrare_lexem il ON il.lexem = l.id
		JOIN sens s ON s.intrare = il.intrare WHERE l.lema = ? AND s.tip = 0 ORDER BY il.rang, s.intrare, s.ordine LIMIT ?`, lema, cate)
	if len(out) == 0 {
		out = b.definitii(`SELECT DISTINCT d.text, s.nume, s.ordine FROM lexem l JOIN intrare_lexem il ON il.lexem = l.id
			JOIN intrare_definitie i ON i.intrare = il.intrare JOIN definitie d ON d.id = i.definitie
			JOIN sursa s ON s.id = d.sursa WHERE l.lema = ? AND s.nume NOT LIKE 'DOOM%' AND s.nume NOT LIKE 'Ortografic%'
			ORDER BY s.ordine, i.rang LIMIT ?`, lema, cate)
	}
	return out
}

func (b *Cititor) definitii(q string, arg ...any) []Definitie {
	var out []Definitie
	b.randuri(func(r *sql.Rows) error {
		var d Definitie
		var ordine int
		if err := r.Scan(&d.Text, &d.Sursa, &ordine); err != nil {
			return err
		}
		if d.Text = faraMarcaje(d.Text); d.Text != "" {
			out = append(out, d)
		}
		return nil
	}, q, arg...)
	return out
}

var (
	reNota    = regexp.MustCompile(`\{\{.*?\}\}|\[\d+\]`) // note și trimiteri la alte sensuri: „mină[98493]”
	reLegat   = regexp.MustCompile(`\[\[?\d+\|([^\]]*)\]\]?|\|([^|]*)\|[^|]*\|`)
	reAccent  = regexp.MustCompile(`\\?'`)
	reMarcaje = regexp.MustCompile(`[@$#%_^{}\\]`)
	reSpatii  = regexp.MustCompile(`\s+`)
)

// faraMarcaje scoate semnele de formatare ale dexonline (@gros@, $cursiv$, #abreviere#).
func faraMarcaje(s string) string {
	s = reNota.ReplaceAllString(s, "")
	s = reLegat.ReplaceAllString(s, "$1$2")
	s = reAccent.ReplaceAllString(s, "")
	s = reMarcaje.ReplaceAllString(s, "")
	return strings.TrimSpace(reSpatii.ReplaceAllString(s, " "))
}

var familii = []string{"aăâ", "iî", "sș", "tț"}

// DoarDiacritice caută cuvintele din dicționar scrise cu exact aceleași litere, dar cu alte diacritice:
// „defineșc” dă „definesc”. Nu e o apropiere: orice altă literă diferită înseamnă alt cuvânt.
func (b *Cititor) DoarDiacritice(forma string) []string {
	variante := []string{""}
	for _, r := range strings.ToLower(forma) {
		litere := string(r)
		for _, f := range familii {
			if strings.ContainsRune(f, r) {
				litere = f
			}
		}
		var noi []string
		for _, v := range variante {
			for _, l := range litere {
				noi = append(noi, v+string(l))
			}
		}
		if variante = noi; len(variante) > 4096 {
			return nil
		}
	}
	gasite := map[string]bool{}
	for len(variante) > 0 {
		n := min(500, len(variante))
		arg := make([]any, n)
		for i, v := range variante[:n] {
			arg[i] = v
		}
		variante = variante[n:]
		b.randuri(func(r *sql.Rows) error {
			var f string
			err := r.Scan(&f)
			gasite[f] = true
			return err
		}, `SELECT DISTINCT forma FROM forma WHERE recomandat = 1 AND lipit = 0 AND forma IN (?`+strings.Repeat(",?", n-1)+`)`, arg...)
	}
	out := make([]string, 0, len(gasite))
	for f := range gasite {
		out = append(out, f)
	}
	slices.Sort(out)
	return out
}

// Apropiate dă cel mult „cate” cuvinte din dicționar care seamănă la scriere cu un cuvânt necunoscut. E o ghicire după scriere,
// nu după sens: cine o primește alege. Intră, în ordine:
//   - formele aflate la o singură literă distanță (schimbată, lipsă, în plus sau inversată), oriunde ar fi ea;
//   - formele cu același început lung, adică ale aceluiași cuvânt de bază, chiar dacă terminația diferă mult („exploatarei” → „exploatării”);
//   - formele cu aceleași prime litere, la două litere distanță; la trei, numai dacă e un cuvânt des folosit.
//
// În fiecare grupă vin întâi formele din care cuvântul scris a pierdut litere, apoi cuvintele mai des folosite.
// Din același cuvânt de bază se dau cel mult trei forme.
//
// „aproape” spune dacă vreuna dintre forme e la o singură literă distanță; fără așa ceva, potrivirea e slabă.
func (b *Cititor) Apropiate(forma string, cate int) (forme []string, baze []Lexem, aproape bool) {
	litere := []rune(strings.ToLower(forma))
	departe, inceput := 2, 3
	switch {
	case len(litere) < 4:
		return nil, nil, false
	case len(litere) < 6:
		departe, inceput = 1, 2
	}
	larg, prag := departe, frecventaMare // până unde se caută la cuvintele des folosite și cât de des
	if departe == 2 {
		larg = 3
	}
	if len(litere) >= 10 {
		prag = frecventaBuna
	}
	radacina := max(5, len(litere)*6/10) // câte litere de la început trebuie să se potrivească pentru „același cuvânt de bază”
	const (
		laOLitera = iota
		aceeasiRadacina
		cuLitereSarite
		altele
	)
	type gasit struct {
		forma, lema                string
		lexem, inceput             int
		grupa, distanta, potrivire int
		lipsa                      bool
		frecventa                  float64
	}
	var toate []gasit
	vazute := map[[2]string]bool{}
	ia := func(r *sql.Rows) error {
		var f, lema string
		var lexem int
		var frecventa float64
		if err := r.Scan(&f, &lema, &frecventa, &lexem); err != nil {
			return err
		}
		if vazute[[2]string{f, lema}] {
			return nil
		}
		vazute[[2]string{f, lema}] = true
		alt := []rune(f)
		n := min(len(alt), len(litere))
		la, sf := 0, 0
		for la < n && alt[la] == litere[la] {
			la++
		}
		for sf < n-la && alt[len(alt)-1-sf] == litere[len(litere)-1-sf] {
			sf++
		}
		g := gasit{forma: f, lema: lema, lexem: lexem, inceput: la, potrivire: la + sf, frecventa: frecventa, grupa: -1}
		g.distanta = distanta(litere, alt, larg)
		g.lipsa = len(alt)-len(litere) == g.distanta
		switch {
		case g.distanta == 0:
			return nil
		case g.distanta == 1:
			g.grupa = laOLitera
		case la >= radacina:
			if g.distanta = distanta(litere, alt, 6); g.distanta <= 6 {
				g.grupa = aceeasiRadacina
			}
		case g.distanta <= departe || g.distanta <= larg && frecventa >= prag:
			g.grupa = altele
			if g.lipsa {
				g.grupa = cuLitereSarite
			}
		}
		if g.grupa >= 0 {
			toate = append(toate, g)
		}
		return nil
	}
	const q = `SELECT DISTINCT f.forma, l.lema, l.frecventa, l.id FROM forma f JOIN lexem l ON l.id = f.lexem WHERE f.recomandat = 1 AND f.lipit = 0 AND `
	prefix := string(litere[:inceput])
	b.randuri(ia, q+`f.forma >= ? AND f.forma < ? AND length(f.forma) BETWEEN ? AND ?`, prefix, prefix+"\U0010FFFF", len(litere)-larg, len(litere)+larg+1)
	// Greșeala poate fi și în primele litere: acolo se încearcă toate cuvintele aflate la o singură literă distanță.
	variante := laOLiteraDe(litere, inceput)
	for len(variante) > 0 {
		n := min(500, len(variante))
		b.randuri(ia, q+`f.forma IN (?`+strings.Repeat(",?", n-1)+`)`, variante[:n]...)
		variante = variante[n:]
	}
	nr := func(da bool) int {
		if da {
			return 0
		}
		return 1
	}
	slices.SortFunc(toate, func(x, y gasit) int {
		if x.grupa != y.grupa {
			return cmp.Compare(x.grupa, y.grupa)
		}
		if x.grupa == aceeasiRadacina { // aici contează întâi cât de mult seamănă
			return cmp.Or(cmp.Compare(x.distanta, y.distanta), cmp.Compare(y.potrivire, x.potrivire), cmp.Compare(y.frecventa, x.frecventa), strings.Compare(x.forma, y.forma))
		}
		return cmp.Or(cmp.Compare(nr(x.lipsa), nr(y.lipsa)), cmp.Compare(y.frecventa, x.frecventa), cmp.Compare(x.distanta, y.distanta),
			cmp.Compare(y.potrivire, x.potrivire), strings.Compare(x.forma, y.forma))
	})
	// Fiecare grupă are un număr de locuri, ca una să nu le ia pe toate; ce rămâne liber se dă celor lăsate pe dinafară.
	locuri := [...]int{laOLitera: cate / 2, aceeasiRadacina: 2, cuLitereSarite: cate, altele: cate}
	var out, rest []string
	dinLema := map[string]int{}
	for _, g := range toate {
		switch {
		case slices.Contains(out, g.forma) || slices.Contains(rest, g.forma) || dinLema[g.lema] == 3:
		case locuri[g.grupa] == 0:
			rest = append(rest, g.forma)
		default:
			out = append(out, g.forma)
			locuri[g.grupa]--
			dinLema[g.lema]++
		}
	}
	if len(out) > cate {
		out = out[:cate]
	}
	// Cuvintele de bază ale primelor potriviri care încep ca forma scrisă: din ele se pot da apoi toate formele apropiate.
	for _, g := range toate {
		if len(baze) < 2 && g.inceput >= 3 && !slices.ContainsFunc(baze, func(l Lexem) bool { return l.ID == g.lexem }) {
			baze = append(baze, Lexem{g.lexem, g.lema})
		}
	}
	aproape = len(toate) > 0 && toate[0].grupa == laOLitera // sunt în ordine, cu cele la o literă întâi
	return append(out, rest[:min(len(rest), cate-len(out))]...), baze, aproape
}

// Lexem e un cuvânt de bază din dicționar.
type Lexem struct {
	ID   int
	Lema string
}

// FormaCe e o formă a unui cuvânt și ce formă este: „remedieze”, „Verb, Conjunctiv, prezent, persoana a III-a, singular”.
type FormaCe struct {
	Forma string `json:"forma"`
	Ce    string `json:"ce"`
}

// FormeApropiate dă formele unui cuvânt de bază cele mai apropiate la scriere de cuvântul dat, cu ce este fiecare.
func (b *Cititor) FormeApropiate(lexem int, scris string, cate int) []FormaCe {
	litere := []rune(strings.ToLower(scris))
	type gasit struct {
		FormaCe
		distanta int
	}
	var toate []gasit
	for _, c := range dinCache(b, &b.lexeme, lexem, "f.lexem = ?") {
		if !c.Recomandat || c.Lipit {
			continue
		}
		if i := slices.IndexFunc(toate, func(g gasit) bool { return g.Forma == c.Forma }); i >= 0 {
			if !strings.Contains(toate[i].Ce, " / ") { // aceeași formă poate fi două lucruri: se spun primele două
				toate[i].Ce += " / " + c.F.Descriere
			}
			continue
		}
		toate = append(toate, gasit{FormaCe{c.Forma, c.F.Descriere}, distanta(litere, []rune(c.Forma), 10)})
	}
	slices.SortStableFunc(toate, func(x, y gasit) int {
		return cmp.Or(cmp.Compare(x.distanta, y.distanta), strings.Compare(x.Forma, y.Forma))
	})
	out := make([]FormaCe, 0, cate)
	for _, g := range toate[:min(cate, len(toate))] {
		out = append(out, g.FormaCe)
	}
	return out
}

const alfabet = "aăâbcdefghiîjklmnopqrsștțuvwxyz"

// laOLiteraDe dă cuvintele care diferă de cel dat printr-o singură literă, aflată între primele „pana”.
func laOLiteraDe(w []rune, pana int) []any {
	var out []any
	pune := func(r []rune) { out = append(out, string(r)) }
	for i := range pana {
		pune(slices.Concat(w[:i], w[i+1:])) // o literă în plus
		if i+1 < len(w) {                   // două litere inversate
			v := slices.Clone(w)
			v[i], v[i+1] = v[i+1], v[i]
			pune(v)
		}
		for _, l := range alfabet {
			if l != w[i] {
				v := slices.Clone(w)
				v[i] = l
				pune(v) // o literă schimbată
			}
			pune(slices.Concat(w[:i], []rune{l}, w[i:])) // o literă lipsă
		}
	}
	return out
}

// De la ce frecvență în sus un cuvânt e socotit foarte des folosit, respectiv des folosit.
const (
	frecventaMare = 0.97
	frecventaBuna = 0.9
)

// distanta numără literele schimbate, lipsă, în plus sau inversate între două cuvinte; peste „maxim” se oprește.
func distanta(a, b []rune, maxim int) int {
	if len(a)-len(b) > maxim || len(b)-len(a) > maxim {
		return maxim + 1
	}
	doua, una, acum := make([]int, len(b)+1), make([]int, len(b)+1), make([]int, len(b)+1)
	for j := range una {
		una[j] = j
	}
	for i := 1; i <= len(a); i++ {
		acum[0] = i
		mic := i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			acum[j] = min(una[j]+1, acum[j-1]+1, una[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				acum[j] = min(acum[j], doua[j-2]+1)
			}
			mic = min(mic, acum[j])
		}
		if mic > maxim {
			return maxim + 1
		}
		doua, una, acum = una, acum, doua
	}
	return una[len(b)]
}
