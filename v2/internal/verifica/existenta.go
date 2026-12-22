package verifica

import (
	"strings"
	"unicode"

	"github.com/doITmagic/romana/v2/internal/baza"
)

func (v *trecere) bucataExista(b string) bool {
	return len(v.Baza.Citiri(b)) > 0 || len(v.Baza.Doom.Articole(b)) > 0 ||
		v.Baza.Doom.Prefixe[strings.ToLower(b)] || len(v.Baza.Citiri(b+"ă")) > 0
}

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

func eSigla(w string) bool {
	return strings.ContainsFunc(w, unicode.IsDigit) || len([]rune(w)) > 1 && w == strings.ToUpper(w)
}

// existenta caută cuvintele care nu sunt în dicționar. Ce lipsește se dă ca „necunoscut”, nu ca greșit.
func (v *trecere) existenta(cuv []cuvant) (semnale []Semnal, poateNume []string) {
	nume := map[string]bool{} // cu literă mare în interiorul propoziției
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
		if nou := v.grafieNoua(c); nou != "" {
			s.Motiv, s.Recomandat = "grafie veche: î din interiorul cuvântului se scrie â", []string{nou}
			semnale = append(semnale, s)
			continue
		}
		if len(c.citiri) > 0 || len(v.Baza.Doom.Articole(c.w)) > 0 {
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
		case len(c.citiriToat) > 0:
			s.Motiv = "există doar legat cu cratimă de alt cuvânt"
		default:
			s.Motiv = "nu e în dicționar; poate fi greșit sau un cuvânt care lipsește de acolo"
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
