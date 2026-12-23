package verifica

import (
	"slices"
	"strings"
	"unicode"

	"github.com/doITmagic/romana/v2/internal/baza"
)

func (v *trecere) bucataExista(b string) bool {
	return len(v.Baza.Citiri(b)) > 0 || len(v.Baza.Doom.Articole(b)) > 0 ||
		v.Baza.Doom.Prefixe[strings.ToLower(b)] || len(v.Baza.Citiri(b+"ă")) > 0
}

// Singura excepție a regulii „î din interior se scrie â”: prezentul verbului „a fi”, care a trecut la „u”.
// Fără ea, „sînt” ar da „sânt”, alt cuvânt (forma populară a lui „sfânt”).
var aFi = map[string]string{"sînt": "sunt", "sîntem": "suntem", "sînteți": "sunteți"}

// grafieNoua: „cînd” dă „când”, dacă forma cu â există, iar cea cu î nu e un cuvânt de sine stătător.
func (v *trecere) grafieNoua(c cuvant) string {
	r := []rune(c.w)
	if !strings.ContainsAny(string(r[1:]), "îÎ") {
		return ""
	}
	for _, x := range c.citiri {
		if x.F.Descriere != "Formă unică" {
			return ""
		}
	}
	nou := string(r[0]) + strings.NewReplacer("î", "â", "Î", "Â").Replace(string(r[1:]))
	if len(v.Baza.Intregi(nou)) == 0 {
		return ""
	}
	return nou
}

// ePrescurtare: „nr.”, „dvs.”, „fact. din”. Un cuvânt fără nicio vocală nu poate fi cuvânt românesc întreg, iar unul scurt,
// urmat de punct și de o continuare cu literă mică sau cifră, e tăiat cu bună știință.
func ePrescurtare(c cuvant) bool {
	litere := []rune(c.mic)
	if len(litere) < 2 || strings.ContainsFunc(c.mic, func(r rune) bool { return !unicode.IsLetter(r) }) {
		return false
	}
	return !strings.ContainsAny(c.mic, "aeiouyăâî") || c.prescurtat && len(litere) <= 5
}

// derivat: „neînregistrate”, „redenumit”, „nereînnoit”. „ne-” și „re-” se pun liber în fața cuvintelor, iar dicționarul
// nu are toate rezultatele: cuvântul e bun dacă restul lui există. „ne-” cere un nume, un participiu sau un gerunziu; „re-”, un verb.
func (v *trecere) derivat(w string) bool {
	are := func(rest string, bun func(baza.Citire) bool) bool {
		return len([]rune(rest)) >= 5 && vreuna(v.Baza.Intregi(rest), func(x baza.Citire) bool { return x.Forma == rest && bun(x) })
	}
	verbal := func(x baza.Citire) bool { return x.F.Verb() }
	negabil := func(x baza.Citire) bool {
		return nominal(x) || strings.Contains(x.F.Descriere, "Participiu") || strings.Contains(x.F.Descriere, "Gerunziu")
	}
	if rest, ok := strings.CutPrefix(w, "ne"); ok {
		if are(rest, negabil) {
			return true
		}
		if rest, ok := strings.CutPrefix(rest, "re"); ok && are(rest, func(x baza.Citire) bool { return verbal(x) && negabil(x) }) {
			return true
		}
	}
	rest, ok := strings.CutPrefix(w, "re")
	return ok && are(rest, verbal)
}

// Terminațiile cu care se declină un substantiv masculin sau neutru terminat în consoană: o clasă închisă a gramaticii.
var terminatii = []string{"urilor", "urile", "ului", "ilor", "elor", "uri", "ele", "ule", "ul", "ii", "i", "e"}

// bazaCunoscuta taie terminația și dă cuvântul rămas, dacă e în dicționar: „contestatorul” dă „contestator”.
// „fara” e adevărat când dicționarul îl are fără nicio formă de declinare.
func (v *trecere) bazaCunoscuta(w string) (fara, ok bool) {
	for _, t := range terminatii {
		b, taiat := strings.CutSuffix(w, t)
		r := []rune(b)
		if !taiat || len(r) < 5 || strings.ContainsRune("aeiouăâî", r[len(r)-1]) {
			continue
		}
		c := slices.DeleteFunc(v.Baza.Intregi(b), func(x baza.Citire) bool { return x.Forma != b })
		if len(c) > 0 {
			return toate(c, func(x baza.Citire) bool { return x.F.Tip == "T" }), true
		}
	}
	return false, false
}

func eSigla(w string) bool {
	return strings.ContainsFunc(w, unicode.IsDigit) || len([]rune(w)) > 1 && w == strings.ToUpper(w)
}

// maxGhicite: pentru câte cuvinte necunoscute dintr-un text se caută forme apropiate; căutarea e cea mai scumpă.
const maxGhicite = 15

// maxApropiate: câte cuvinte apropiate se dau pentru un cuvânt necunoscut.
const maxApropiate = 8

// existenta caută cuvintele care nu sunt în dicționar. Ce lipsește se dă ca „necunoscut”, nu ca greșit.
func (v *trecere) existenta(cuv []cuvant) (semnale []Semnal, poateNume []string) {
	nume := map[string]bool{} // cu literă mare în interiorul propoziției
	ghicite := 0
	for _, c := range cuv {
		if !c.prim && eMare(c.w) {
			nume[c.w] = true
		}
	}
	for i, c := range cuv {
		s := Semnal{Gasit: c.text, a: c.a, b: c.b, Fel: FelScriere}
		if eSigla(c.w) {
			continue
		}
		if nou, ok := aFi[c.mic]; ok {
			s.Motiv, s.Recomandat = "grafie veche: formele verbului „a fi” se scriu cu u", []string{caLa(c.w, nou)}
			semnale = append(semnale, s)
			continue
		}
		if nou := v.grafieNoua(c); nou != "" {
			s.Motiv, s.Recomandat = "grafie veche: î din interiorul cuvântului se scrie â", []string{nou}
			semnale = append(semnale, s)
			continue
		}
		if len(c.citiri) > 0 || len(v.Baza.Doom.Articole(c.w)) > 0 || ePrescurtare(c) || v.derivat(c.mic) {
			continue
		}
		// „contestatorul”: dicționarul are cuvântul, dar fără formele lui; cu o terminație obișnuită, forma e bună.
		faraForme, cuBaza := v.bazaCunoscuta(c.mic)
		if faraForme && !strings.Contains(c.w, "-") {
			continue
		}
		var lipsa []string
		bucati := strings.Split(c.w, "-")
		if len(bucati) > 1 {
			for _, b := range bucati {
				if !v.bucataExista(b) {
					lipsa = append(lipsa, b)
				}
			}
			if len(lipsa) == 0 {
				continue
			}
		}
		if eMare(c.w) && (!c.prim || nume[c.w]) {
			// „Marthai” lângă „Martha”: numele feminine în -a fac genitivul în -ei; cele în -ca și -ga, în -ăi.
			if n, ok := strings.CutSuffix(c.w, "ai"); ok && nume[n+"a"] && !strings.HasSuffix(n, "c") && !strings.HasSuffix(n, "g") {
				s.Fel, s.Motiv, s.Recomandat = FelForma, "genitiv-dativul numelui „"+n+"a” se face în -ei", []string{n + "ei"}
				semnale = append(semnale, s)
			}
			continue
		}
		// Cuvintele care diferă doar prin diacritice se dau ca posibilități, nu ca formă sigură:
		// „minerite” poate fi un cuvânt inventat, nu „minerițe” scris greșit. Definiția îl ajută pe AI să aleagă.
		if d := v.Baza.DoarDiacritice(c.w); len(d) > 0 && !v.intreStraine(cuv, i) {
			s.Fel, s.Motiv = FelNecunoscut, "nu e în dicționar; există cuvinte care diferă doar prin diacritice: le folosești numai dacă au sensul pe care îl voiai"
			for _, f := range d {
				s.Diacritice = append(s.Diacritice, caLa(c.w, f))
			}
			if len(d) == 1 {
				for _, x := range v.Baza.Intregi(d[0]) {
					s.leme = append(s.leme, x.Lema)
				}
				s.leme = primele(unice(s.leme), 1)
			}
			if eMare(c.w) {
				s.Motiv += "; dacă e nume propriu, rămâne așa"
			}
			semnale = append(semnale, s)
			continue
		}
		if c.prim && eMare(c.w) {
			poateNume = append(poateNume, c.text)
			continue
		}
		s.Fel = FelNecunoscut
		switch {
		case len(lipsa) > 0:
			s.Motiv = "nu e în dicționar: " + strings.Join(lipsa, ", ")
			// „găsitându-l”: se caută partea necunoscută, iar restul se lipește la loc.
			if len(lipsa) == 1 && ghicite < maxGhicite && !v.intreStraine(cuv, i) {
				ghicite++
				forme, _, aproape := v.Baza.Apropiate(lipsa[0], maxApropiate)
				s.Slaba = len(forme) > 0 && !aproape
				for _, f := range forme {
					parti := slices.Clone(bucati)
					parti[slices.Index(bucati, lipsa[0])] = f
					s.Apropiate = append(s.Apropiate, caLa(c.w, strings.Join(parti, "-")))
				}
			}
		case len(c.citiriToat) > 0:
			s.Motiv = "există doar legat cu cratimă de alt cuvânt"
		default:
			s.Motiv = "nu e în dicționar; poate fi greșit sau un cuvânt care lipsește de acolo"
			// Când cuvântul de bază există, o ghicire ar duce spre alt cuvânt („contestatarul”).
			if !cuBaza && ghicite < maxGhicite && !v.intreStraine(cuv, i) {
				ghicite++
				forme, baze, aproape := v.Baza.Apropiate(c.mic, maxApropiate)
				s.Slaba = len(forme) > 0 && !aproape
				for _, f := range forme {
					s.Apropiate = append(s.Apropiate, caLa(c.w, f))
				}
				for _, l := range baze {
					if f := v.Baza.FormeApropiate(l.ID, c.mic, maxApropiate); len(f) > 0 {
						s.FormeBaza = append(s.FormeBaza, FormeBaza{l.Lema, f})
					}
				}
			}
		}
		if len(s.Apropiate) > 0 {
			s.Motiv += "; „apropiate” sunt cuvinte din dicționar care seamănă la scriere, ghicite: alegi unul numai dacă are sensul pe care îl voiai"
			if s.Slaba {
				s.Motiv += "; niciunul nu e la o singură literă distanță: dacă nu ești sigur, lași cuvântul cum e"
			}
		}
		semnale = append(semnale, s)
	}
	return semnale, unice(poateNume)
}

// intreStraine: lângă alt cuvânt necunoscut, „das” e mai degrabă dintr-un pasaj în altă limbă decât „dăs” fără căciulă.
func (v *trecere) intreStraine(cuv []cuvant, i int) bool {
	strain := func(c cuvant) bool {
		return len(c.citiriToat) == 0 && !eSigla(c.w) && len(v.Baza.Doom.Articole(c.w)) == 0 && !strings.Contains(c.w, "-")
	}
	return i > 0 && cuv[i-1].lipitDupa && strain(cuv[i-1]) || i+1 < len(cuv) && cuv[i].lipitDupa && strain(cuv[i+1])
}

func toate(c []baza.Citire, bun func(baza.Citire) bool) bool {
	for _, x := range c {
		if !bun(x) {
			return false
		}
	}
	return len(c) > 0
}

func vreuna(c []baza.Citire, bun func(baza.Citire) bool) bool {
	for _, x := range c {
		if bun(x) {
			return true
		}
	}
	return false
}
