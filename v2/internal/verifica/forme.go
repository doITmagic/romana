package verifica

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/doITmagic/romana/v2/internal/baza"
)

var (
	rePl       = regexp.MustCompile(`\bpl\.`)
	reNeutru   = regexp.MustCompile(`\bs\. n\.`)
	reOmonim   = regexp.MustCompile(`^[\p{L}\p{N}_-]+\d \(`)
	rePlUrmat  = regexp.MustCompile(`\bpl\. \p{L}`)
	reRar      = regexp.MustCompile(`\((?:reg|înv|rar|pop|arg|fam)\b`) // omonime care n-au de ce să încurce alegerea
	reLemaMica = regexp.MustCompile(`^[a-zăâîșț-]{3,}$`)
)

func pluralSubst(x baza.Citire) bool { return x.F.Substantiv() && x.F.Numar == baza.Plural }
func recomandata(x baza.Citire) bool { return x.Recomandat }

// pluralDeBaza: „femurele” dă „femure”, pluralul nearticulat din care e făcută forma.
func (v *trecere) pluralDeBaza(forma string, lexem int) string {
	lung := ""
	for _, f := range v.Baza.Forme(lexem, func(c baza.Citire) bool {
		return c.F.Numar == baza.Plural && c.F.Caz == baza.NomAc && c.F.Articol == baza.Nearticulat
	}) {
		if strings.HasPrefix(forma, f) && len(f) > len(lung) {
			lung = f
		}
	}
	return lung
}

func inArticol(forma, articol string) bool {
	return slices.Contains(baza.ReCuvant.FindAllString(strings.ToLower(articol), -1), forma)
}

func inVreunul(forma string, articole []string) bool {
	return slices.ContainsFunc(articole, func(a string) bool { return inArticol(forma, a) })
}

// pluralDoom dă formele aceluiași cuvânt, la același caz, al căror plural de bază apare în articolul DOOM 3.
func (v *trecere) pluralDoom(lema string, flexiuni []*baza.Flexiune, articole []string) []string {
	var bune []string
	for _, lexem := range v.Baza.Lexeme(lema) {
		for _, d := range flexiuni {
			for _, f := range v.Baza.Forme(lexem, func(c baza.Citire) bool {
				return c.Recomandat && c.F.Substantiv() && c.F.Numar == d.Numar && c.F.Caz == d.Caz && c.F.Articol == d.Articol
			}) {
				if p := v.pluralDeBaza(f, lexem); p != "" && inVreunul(p, articole) {
					bune = append(bune, f)
				}
			}
		}
	}
	return unice(bune)
}

// articoleCuPlural dă articolele întregi (cu parantezele închise) care spun pluralul.
func (v *trecere) articoleCuPlural(leme []string, neutru bool) []string {
	var out []string
	for _, l := range leme {
		for _, a := range v.Baza.Doom.Articole(l) {
			if rePl.MatchString(a) && strings.Count(a, "(") == strings.Count(a, ")") && (!neutru || reNeutru.MatchString(a)) {
				out = append(out, a)
			}
		}
	}
	return unice(out)
}

// forme caută formele nerecomandate și pluralele care nu apar în articolul DOOM 3.
func (v *trecere) forme(cuv []cuvant) []Semnal {
	var semnale []Semnal
	for i, c := range cuv {
		if len(c.citiri) == 0 {
			continue
		}
		s := Semnal{Gasit: c.text, a: c.a, b: c.b, Fel: FelForma}
		var leme []string
		for _, x := range c.citiri {
			leme = append(leme, x.Lema)
		}
		s.leme = primele(unice(leme), 1)
		bun := false
		switch {
		case !vreuna(c.citiri, recomandata):
			bun = v.nerecomandata(c, &s)
		case toate(c.citiri, func(x baza.Citire) bool { return !x.Recomandat || pluralSubst(x) }):
			bun = v.pluralStrain(c, &s)
		case toate(c.citiri, func(x baza.Citire) bool { return x.F.Adjectiv() && x.F.Numar == baza.Plural }) &&
			vreuna(c.citiri, func(x baza.Citire) bool { return x.F.Gen == baza.Masculin && x.F.Caz == baza.NomAc }) && v.eSubstantivAici(cuv, i):
			bun = v.adjectivCaSubstantiv(c, unice(leme), &s)
		}
		if bun {
			semnale = append(semnale, s)
		}
	}
	return semnale
}

func (v *trecere) nerecomandata(c cuvant, s *Semnal) bool {
	for _, x := range c.citiri {
		s.Recomandat = append(s.Recomandat, v.Baza.Forme(x.Lexem, func(y baza.Citire) bool { return y.Recomandat && y.F == x.F })...)
		s.Doom3 = append(s.Doom3, v.Baza.Doom.Articole(x.Lema)...)
	}
	slices.Sort(s.Recomandat)
	s.Recomandat, s.Doom3 = slices.Compact(s.Recomandat), primele(unice(s.Doom3), 3)
	s.Motiv = "formă nerecomandată de dexonline"
	return len(s.Recomandat) > 0
}

func (v *trecere) pluralStrain(c cuvant, s *Semnal) bool {
	var plurale, leme []string
	var flexiuni []*baza.Flexiune
	nearticulat := true
	for _, x := range c.citiri {
		if !x.Recomandat {
			continue
		}
		flexiuni = append(flexiuni, x.F)
		nearticulat = nearticulat && x.F.Articol == baza.Nearticulat
		if p := v.pluralDeBaza(c.mic, x.Lexem); p != "" {
			plurale, leme = append(plurale, p), append(leme, x.Lema)
		}
	}
	articole := v.articoleCuPlural(unice(leme), false)
	if len(articole) == 0 {
		return false
	}
	for _, p := range plurale { // „vapori (aburi) s. m. pl.” are articolul lui
		if len(v.Baza.Doom.Articole(p)) > 0 || inVreunul(p, articole) {
			return false
		}
	}
	// Fără o formă bună găsită, articolul poate fi doar incomplet: se tace.
	bune := v.pluralDoom(leme[0], unice(flexiuni), articole)
	if len(bune) == 0 {
		return false
	}
	s.Doom3, s.Recomandat = primele(articole, 3), bune
	s.Motiv = "plural greșit: DOOM 3 dă „" + strings.Join(bune, "/") + "”"
	if nearticulat {
		s.dupaSens = true
		s.Motiv += "; dacă e vorba de unul singur, „" + leme[0] + "”"
	}
	return true
}

// eSubstantivAici: „generatori de curent”. O formă care în dicționar e doar adjectiv stă ca substantiv când nu are
// alt substantiv lângă ea și e urmată de „de” sau e articulată.
func (v *trecere) eSubstantivAici(cuv []cuvant, i int) bool {
	subst := func(x baza.Citire) bool { return x.F.Substantiv() }
	if i > 0 && cuv[i-1].lipitDupa && (vreuna(cuv[i-1].citiri, subst) || len(cuv[i-1].citiri) == 0) {
		return false
	}
	if i+1 < len(cuv) && cuv[i].lipitDupa {
		if cuv[i+1].mic == "de" {
			return true
		}
		if vreuna(cuv[i+1].citiri, subst) {
			return false
		}
	}
	return !vreuna(cuv[i].citiri, func(x baza.Citire) bool { return x.F.Articol == baza.Nearticulat })
}

func (v *trecere) adjectivCaSubstantiv(c cuvant, leme []string, s *Semnal) bool {
	articole := v.articoleCuPlural(leme, true)
	if len(articole) == 0 || inVreunul(c.mic, articole) {
		return false
	}
	articol := baza.Articulat
	for _, x := range c.citiri {
		if p := v.pluralDeBaza(c.mic, x.Lexem); p != "" && inVreunul(p, articole) {
			return false
		}
		if x.F.Articol == baza.Nearticulat {
			articol = baza.Nearticulat
		}
	}
	s.Doom3 = primele(articole, 3)
	s.Recomandat = v.pluralDoom(leme[0], []*baza.Flexiune{{Numar: baza.Plural, Caz: baza.NomAc, Articol: articol}}, articole)
	s.Motiv, s.dupaSens = "forma există doar ca adjectiv; ca substantiv, DOOM 3 are alt plural", true
	return true
}

func literaCuvant(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' || r == '-'
}

func spatiu(r rune) bool { return strings.ContainsRune("\t\n\f\r ", r) }

// douaVariante: în articol, pluralul p stă lângă altă formă, despărțit de o bară: „coperți/coperte”.
func douaVariante(articol, p string) bool {
	if p == "" {
		return false
	}
	for de := 0; ; {
		i := strings.Index(articol[de:], p)
		if i < 0 {
			return false
		}
		i += de
		inainte, dupa := articol[:i], articol[i+len(p):]
		if r, _ := utf8.DecodeLastRuneInString(inainte); inainte == "" || !literaCuvant(r) { // p/altă formă
			if rest, ok := strings.CutPrefix(strings.TrimLeftFunc(dupa, spatiu), "/"); ok {
				if r, _ := utf8.DecodeRuneInString(strings.TrimLeftFunc(rest, spatiu)); unicode.IsLetter(r) {
					return true
				}
			}
		}
		if r, _ := utf8.DecodeRuneInString(dupa); dupa == "" || !literaCuvant(r) { // altă formă/p
			if rest, ok := strings.CutSuffix(strings.TrimRightFunc(inainte, spatiu), "/"); ok {
				if r, _ := utf8.DecodeLastRuneInString(strings.TrimRightFunc(rest, spatiu)); unicode.IsLetter(r) {
					return true
				}
			}
		}
		_, n := utf8.DecodeRuneInString(articol[i:])
		de = i + n
	}
}

// acceptata: plurale bune pe care AI-urile le schimbă degeaba, pentru că au o variantă la fel de bună
// („coperți/coperte”) sau una din dexonline pe care DOOM 3 nu o are („arende”, nu „arenzi”).
func (v *trecere) acceptata(c cuvant) bool {
	if !toate(c.citiri, pluralSubst) {
		return false
	}
	for _, x := range c.citiri {
		p := v.pluralDeBaza(c.mic, x.Lexem)
		if p == "" {
			continue
		}
		articole := v.Baza.Doom.Articole(x.Lema)
		for _, a := range articole {
			if douaVariante(a, p) {
				return true
			}
			if !inArticol(p, a) {
				continue
			}
			// O variantă din dexonline pe care DOOM 3 nu o dă nicăieri. „copile” are articolul lui, deci e alt cuvânt.
			for _, l := range v.Baza.Lexeme(x.Lema) {
				for _, f := range v.Baza.Forme(l, func(y baza.Citire) bool { return y.F == x.F && y.Forma != c.mic }) {
					if alt := v.pluralDeBaza(f, l); alt != "" && alt != p && !inVreunul(alt, articole) {
						return true
					}
				}
			}
		}
	}
	return false
}

// pluraleCuSens: „acumulatori” (auto) și „acumulatoare” (în rest) au două articole DOOM 3 și două plurale.
func (v *trecere) pluraleCuSens(c cuvant) []string {
	if !toate(c.citiri, pluralSubst) {
		return nil
	}
	for _, x := range c.citiri {
		p := v.pluralDeBaza(c.mic, x.Lexem)
		if p == "" {
			continue
		}
		var art []string
		cu := 0
		for _, a := range v.Baza.Doom.Articole(x.Lema) {
			if reOmonim.MatchString(a) && !reRar.MatchString(a) && rePlUrmat.MatchString(a) {
				art = append(art, a)
				if inArticol(p, a) {
					cu++
				}
			}
		}
		if cu > 0 && cu < len(art) {
			return art
		}
	}
	return nil
}

// lipsesteDinDoom: cuvinte din dexonline fără articol în DOOM 3, ca „vroiam” sau „greșala”. Pot fi și termeni sau citate.
func (v *trecere) lipsesteDinDoom(c cuvant) bool {
	if len(c.citiri) == 0 || len(v.Baza.Doom.Articole(c.w)) > 0 || c.w != c.mic && len(v.Baza.Intregi(c.mic)) == 0 ||
		toate(c.citiri, func(x baza.Citire) bool { return x.F.Descriere == "Invariabil" }) {
		return false
	}
	var leme []string
	for _, x := range c.citiri {
		if !reLemaMica.MatchString(x.Lema) {
			return false
		}
		leme = append(leme, x.Lema)
	}
	for _, l := range unice(leme) { // „publicată” → „publicat” → „publica”
		for _, y := range v.Baza.Intregi(l) {
			leme = append(leme, y.Lema)
		}
	}
	return !slices.ContainsFunc(unice(leme), func(l string) bool {
		return len(v.Baza.Doom.Articole(l)) > 0 || len(v.Baza.Doom.Scrieri(l)) > 0
	})
}
