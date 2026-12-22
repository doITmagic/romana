package verifica

import (
	"regexp"
	"slices"
	"strings"

	"github.com/doITmagic/romana/v2/internal/baza"
)

// Acordul se judecă numai între cuvinte lipite unul de altul și numai când dicționarul nu lasă nicio citire bună.
// La orice îndoială se tace: un semnal fals strică o frază bună.

type genNumar struct{ gen, numar int }

// Determinanții: o clasă închisă a gramaticii, cu perechea de gen a fiecăruia.
var determinanti = map[string]struct {
	genNumar
	pereche string
}{
	"un": {genNumar{1, 1}, "o"}, "o": {genNumar{2, 1}, "un"},
	"vreun": {genNumar{1, 1}, "vreo"}, "vreo": {genNumar{2, 1}, "vreun"},
	"niciun": {genNumar{1, 1}, "nicio"}, "nicio": {genNumar{2, 1}, "niciun"},
	"acest": {genNumar{1, 1}, "această"}, "această": {genNumar{2, 1}, "acest"},
	"acel": {genNumar{1, 1}, "acea"}, "acea": {genNumar{2, 1}, "acel"},
	"alt": {genNumar{1, 1}, "altă"}, "altă": {genNumar{2, 1}, "alt"},
	"acești": {genNumar{1, 2}, "aceste"}, "aceste": {genNumar{2, 2}, "acești"},
	"acei": {genNumar{1, 2}, "acele"}, "acele": {genNumar{2, 2}, "acei"},
	"alți": {genNumar{1, 2}, "alte"}, "alte": {genNumar{2, 2}, "alți"},
	"doi": {genNumar{1, 2}, "două"}, "două": {genNumar{2, 2}, "doi"},
}

var (
	reLegat = regexp.MustCompile(`^((?:într|dintr|printr)-)(un|o)$`)
	reParte = regexp.MustCompile(`\b(?:adv|prep|conjcț|interj|num|pr|loc|vb)\.`)
)

func nominal(x baza.Citire) bool { return x.F.Substantiv() || x.F.Adjectiv() }
func verb(x baza.Citire) bool {
	return x.F.Verb() && !strings.Contains(x.F.Descriere, "Participiu") && !strings.Contains(x.F.Descriere, "Infinitiv lung")
}
func nomAc(x baza.Citire) bool { return x.F.Caz == baza.NomAc }

func potrivit(x baza.Citire, g genNumar) bool {
	return (x.F.Gen == 0 || x.F.Gen == g.gen) && (x.F.Numar == 0 || x.F.Numar == g.numar)
}

// cuGramatica lasă deoparte citirile care nu spun nimic despre gen, număr sau persoană.
func cuGramatica(cuv []cuvant) []cuvant {
	out := slices.Clone(cuv)
	for i := range out {
		out[i].citiri = slices.DeleteFunc(slices.Clone(out[i].citiri), func(x baza.Citire) bool {
			// Un cuvânt scris cu literă mică nu e numele care se scrie la fel, dar cu majusculă.
			return x.F.Descriere == "Formă unică" || out[i].w == out[i].mic && x.Forma != out[i].w
		})
	}
	return out
}

func (v *trecere) acord(text string, cuv []cuvant) []Semnal {
	cuv = cuGramatica(cuv)
	var out []Semnal
	pune := func(i, j int, motiv string, recomandat ...string) {
		s := Semnal{Gasit: text[cuv[i].a:cuv[j].b], a: cuv[i].a, b: cuv[j].b, Fel: FelAcord, Motiv: motiv}
		for _, r := range recomandat {
			if r != "" {
				s.Recomandat = append(s.Recomandat, caLa(cuv[i].text, r))
			}
		}
		out = append(out, s)
	}
	for i := range cuv {
		if i+1 >= len(cuv) || !cuv[i].lipitDupa {
			continue
		}
		if m, r := v.determinant(cuv, i); m != "" {
			pune(i, i+1, m, r)
		}
		if m, r := v.substantivAdjectiv(cuv, i); m != "" {
			pune(i, i+1, m, r)
		}
		if j, m, r := v.subiectVerb(cuv, i); m != "" {
			pune(i, j, m, r)
		}
	}
	return out
}

func numeGen(g genNumar) string {
	return []string{"", "masculin", "feminin"}[g.gen] + " " + []string{"", "singular", "plural"}[g.numar]
}

// potFiVerb: „o ajută” și „doi vin” sunt fraze bune, în care determinantul e pronume. După „doi” și „două”
// conjunctivul nu poate veni fără „să”.
func potFiVerb(det string, x baza.Citire) bool {
	switch det {
	case "o", "vreo", "acei", "acele":
		return verb(x)
	case "doi", "două":
		return verb(x) && x.F.Numar == baza.Plural && !strings.Contains(x.F.Descriere, "Conjunctiv")
	}
	return false
}

// determinant: „o medic”, „un fată”, „acest cărți”, „o onoarea”.
func (v *trecere) determinant(cuv []cuvant, i int) (motiv, recomandat string) {
	baz, prefix := cuv[i].mic, ""
	if m := reLegat.FindStringSubmatch(baz); m != nil {
		prefix, baz = m[1], m[2]
	}
	d, ok := determinanti[baz]
	c := cuv[i+1]
	if !ok || c.w != c.mic || strings.Contains(c.w, "-") || !vreuna(c.citiri, func(x baza.Citire) bool { return x.F.Substantiv() && nomAc(x) }) {
		return "", ""
	}
	if prefix == "" && vreuna(c.citiri, func(x baza.Citire) bool { return potFiVerb(baz, x) }) {
		return "", ""
	}
	potriviri := 0
	nearticulat := false
	var altfel []genNumar
	for _, x := range c.citiri {
		if !nomAc(x) || !nominal(x) {
			continue
		}
		if potrivit(x, d.genNumar) {
			potriviri++
			nearticulat = nearticulat || x.F.Articol != baza.Articulat
		} else if x.F.Substantiv() && x.F.Articol == baza.Nearticulat {
			altfel = append(altfel, genNumar{x.F.Gen, x.F.Numar})
		}
	}
	if potriviri > 0 || len(altfel) == 0 {
		return "", ""
	}
	// Cuvântul mai are și alte citiri decât cele de verb, judecate mai sus („bine”, „mult”): se merge mai departe numai dacă DOOM 3 îl știe doar ca substantiv.
	altceva := vreuna(c.citiri, func(x baza.Citire) bool { return !nominal(x) && !x.F.Verb() })
	art := v.Baza.Doom.Articole(c.w)
	if len(art) == 0 && altceva || slices.ContainsFunc(art, func(a string) bool { return reParte.MatchString(a) }) {
		return "", ""
	}
	altfel = unice(altfel)
	motiv = "acord: „" + baz + "” cere " + numeGen(d.genNumar) + ", iar „" + c.mic + "” e " + numeGen(altfel[0])
	if len(altfel) == 1 && altfel[0].numar == d.numar {
		recomandat = prefix + d.pereche + " " + c.w
	}
	return motiv, recomandat
}

// substantivAdjectiv: „femeie gravida”. După un substantiv nearticulat, adjectivul e tot nearticulat.
// Se cere un determinant în față („o femeie gravida”), ca substantivul să nu încheie alt grup („pune în pericol mediul”).
func (v *trecere) substantivAdjectiv(cuv []cuvant, i int) (motiv, recomandat string) {
	if i == 0 || !cuv[i-1].lipitDupa {
		return "", ""
	}
	det := cuv[i-1].mic
	if m := reLegat.FindStringSubmatch(det); m != nil {
		det = m[2]
	}
	if _, ok := determinanti[det]; !ok {
		return "", ""
	}
	s, a := cuv[i], cuv[i+1]
	if s.w != s.mic || a.w != a.mic || !toate(s.citiri, func(x baza.Citire) bool { return x.F.Substantiv() }) ||
		vreuna(s.citiri, func(x baza.Citire) bool { return x.F.Articol == baza.Articulat }) ||
		!toate(a.citiri, func(x baza.Citire) bool { return nominal(x) && x.F.Articol == baza.Articulat }) {
		return "", ""
	}
	for _, x := range a.citiri {
		if !x.Adjectival || !nomAc(x) {
			continue
		}
		for _, y := range s.citiri {
			if !nomAc(y) || y.F.Gen != x.F.Gen || y.F.Numar != x.F.Numar {
				continue
			}
			bune := v.Baza.Forme(x.Lexem, func(z baza.Citire) bool {
				return z.Recomandat && z.Adjectival && nomAc(z) && z.F.Articol == baza.Nearticulat && z.F.Gen == x.F.Gen && z.F.Numar == x.F.Numar
			})
			if len(bune) == 1 {
				return "acord: după un substantiv nearticulat, adjectivul nu se articulează", s.w + " " + bune[0]
			}
		}
	}
	return "", ""
}

// subiectVerb: „Copiii merge”, „Băieții a plecat”. Numai la început de propoziție, cu subiectul la plural articulat.
func (v *trecere) subiectVerb(cuv []cuvant, i int) (j int, motiv, recomandat string) {
	s := cuv[i]
	subiect := func(x baza.Citire) bool {
		return x.F.Substantiv() && x.F.Numar == baza.Plural && nomAc(x) && x.F.Articol == baza.Articulat
	}
	if !s.prim || !vreuna(s.citiri, subiect) || !toate(s.citiri, func(x baza.Citire) bool {
		// Citiri care nu pot deschide propoziția înaintea unui verb: perfectul simplu la persoana I („eu băieții”)
		// și genitiv-dativul nearticulat („vecinii”, de la „vecinie”). Celelalte trebuie să fie toate la plural.
		return strings.Contains(x.F.Descriere, "perfect simplu, persoana I,") ||
			nominal(x) && x.F.Caz != baza.NomAc && x.F.Articol == baza.Nearticulat ||
			nominal(x) && x.F.Numar == baza.Plural && nomAc(x)
	}) {
		return 0, "", ""
	}
	j = i + 1
	negat := ""
	if cuv[j].mic == "nu" && cuv[j].lipitDupa && j+1 < len(cuv) {
		j++
		negat = "nu "
	}
	c := cuv[j]
	for _, p := range []string{"", "s-", "n-"} { // „a plecat”, „s-a dus”, „n-a venit”
		if c.mic == p+"a" {
			// „a oprit-o”: participiul e partea dinaintea cratimei.
			if !c.lipitDupa || j+1 >= len(cuv) || !vreuna(v.Baza.Intregi(strings.SplitN(cuv[j+1].mic, "-", 2)[0]), func(x baza.Citire) bool {
				return strings.Contains(x.F.Descriere, "Participiu pasiv")
			}) {
				return 0, "", ""
			}
			return j, "acord: subiectul e la plural, verbul la singular", s.w + " " + negat + p + "au"
		}
	}
	if vreuna(c.citiri, func(x baza.Citire) bool { return !x.F.Verb() }) {
		return 0, "", ""
	}
	var sg *baza.Citire
	for k, x := range c.citiri {
		if x.F.Pers3() && x.F.Numar == baza.Plural || strings.Contains(x.F.Descriere, "Participiu") {
			return 0, "", ""
		}
		if x.F.Pers3() && x.F.Numar == baza.Singular && strings.Contains(x.F.Descriere, "Indicativ") {
			sg = &c.citiri[k]
		}
	}
	if sg == nil {
		return 0, "", ""
	}
	cauta := strings.Replace(sg.F.Descriere, "singular", "plural", 1)
	if bune := v.Baza.Forme(sg.Lexem, func(x baza.Citire) bool { return x.Recomandat && x.F.Descriere == cauta }); len(bune) == 1 {
		recomandat = s.w + " " + negat + bune[0]
	}
	return j, "acord: subiectul e la plural, verbul la singular", recomandat
}
