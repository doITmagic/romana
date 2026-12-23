package verifica

import (
	"slices"
	"strings"

	"github.com/doITmagic/romana/v2/internal/baza"
)

const douaSensuri = "; există și scrierea separată, cu alt sens: alege după articole"

// compusArticulat: „termenul limită”. DOOM 3 dă doar „termen-limită”, deci se caută cu primul cuvânt nearticulat,
// la același caz și număr.
func (v *trecere) compusArticulat(grup []cuvant) (string, []string) {
	var rest []string
	for _, c := range grup[1:] {
		rest = append(rest, c.mic)
	}
	coada := strings.Join(rest, "-")
	if slices.ContainsFunc(grup[1:], func(c cuvant) bool { return eMare(c.w) }) { // „Statului Major”: nume propriu
		return "", nil
	}
	for _, c := range grup[0].citiri {
		if !c.F.Substantiv() || c.F.Articol != baza.Articulat {
			continue
		}
		for _, b := range v.Baza.Forme(c.Lexem, func(x baza.Citire) bool {
			return x.F.Articol == baza.Nearticulat && x.F.Caz == c.F.Caz && x.F.Numar == c.F.Numar && x.F.Tip == c.F.Tip
		}) {
			for _, g := range v.Baza.Doom.Scrieri(b + coada) {
				if g.Forma == b+"-"+coada && baza.ECompus(g) {
					return grup[0].mic + "-" + coada, append([]string{g.Articol}, v.Baza.Doom.Articole(b+" "+strings.Join(rest, " "))...)
				}
			}
		}
	}
	return "", nil
}

// scriere compară grupurile de unul, două și trei cuvinte cu scrierile din DOOM 3.
func (v *trecere) scriere(text string, cuv []cuvant) []Semnal {
	var semnale []Semnal
	for i := range cuv {
		for n := 1; n <= 3 && i+n <= len(cuv); n++ {
			if n > 1 && !cuv[i+n-2].lipitDupa {
				break
			}
			grup := cuv[i : i+n]
			if s, ok := v.grup(grup); ok {
				s.a, s.b = grup[0].a, grup[n-1].b
				s.Gasit, s.Fel = text[s.a:s.b], FelScriere
				semnale = append(semnale, s)
			}
		}
	}
	return semnale
}

// aceleasiCuvinte: „spun ei” și „spune-i” au aceleași litere, dar alte cuvinte. Dacă toate cuvintele scrise există,
// cratimele trebuie să cadă exact unde sunt spațiile.
func aceleasiCuvinte(grup []cuvant, forma string, separatCorect bool) bool {
	if len(grup) == 1 || !separatCorect {
		return true
	}
	parti := make([]string, len(grup))
	for i, c := range grup {
		parti[i] = c.mic
	}
	return strings.Join(parti, "-") == forma
}

func adjectivAcordat(subst, adj cuvant) bool {
	for _, x := range subst.citiri {
		for _, y := range adj.citiri {
			if x.F.Substantiv() && y.F.Adjectiv() && x.F.Gen == y.F.Gen && x.F.Numar == y.F.Numar && x.F.Caz == y.F.Caz {
				return true
			}
		}
	}
	return false
}

func (v *trecere) grup(grup []cuvant) (s Semnal, semnal bool) {
	parti := make([]string, len(grup))
	separatCorect := true
	for i, c := range grup {
		parti[i] = c.mic
		separatCorect = separatCorect && len(c.citiri) > 0
	}
	n, scris := len(grup), strings.Join(parti, " ")
	gasite := v.Baza.Doom.Scrieri(scris)
	if len(gasite) == 0 {
		if n > 1 {
			if forma, art := v.compusArticulat(grup); forma != "" {
				s.Doom3, s.Recomandat = primele(art, 3), []string{forma}
				s.Motiv = "DOOM 3 scrie compusul cu cratimă"
				if len(art) > 1 {
					s.Motiv += douaSensuri
					s.dupaSens = true
				}
				return s, true
			}
		}
		return s, false
	}
	if n == 1 && len(gasite) == 1 && gasite[0].Forma == scris {
		return s, false
	}
	var compuse []baza.Scriere
	var faraCratima, articole []string
	exact := false
	for _, g := range gasite {
		articole = append(articole, g.Articol)
		switch {
		case g.Forma == scris:
			exact = true
		case baza.ECompus(g) && aceleasiCuvinte(grup, g.Forma, separatCorect):
			compuse = append(compuse, g)
		}
		if g.Forma != scris && !strings.Contains(g.Forma, "-") {
			faraCratima = append(faraCratima, g.Forma)
		}
	}
	s.Doom3 = primele(unice(articole), 3)
	legat := strings.Contains(scris, "-")
	switch {
	case exact:
		s.Recomandat, s.alege = faraCratima, true
		return s, len(faraCratima) > 0 && !legat
	case len(compuse) > 0 && (n > 1 || !separatCorect):
		var separat []string
		s.Doom3 = nil
		for _, g := range compuse {
			s.Recomandat = append(s.Recomandat, g.Forma)
			s.Doom3 = append(s.Doom3, g.Articol)
			a := v.Baza.Doom.Articole(strings.ReplaceAll(g.Forma, "-", " "))
			if len(a) == 0 {
				a = v.Baza.Doom.Articole(strings.ReplaceAll(strings.SplitN(g.Articol, " ", 2)[0], "-", " "))
			}
			separat = append(separat, a...)
		}
		s.Doom3 = primele(unice(append(s.Doom3, separat...)), 3)
		if n == 2 && separatCorect && adjectivAcordat(grup[0], grup[1]) { // „fete mari” poate fi și doar un substantiv cu adjectivul lui
			s.alege = true
			return s, true
		}
		s.Motiv = "DOOM 3 are altă scriere"
		if len(separat) > 0 {
			s.Motiv += douaSensuri
			s.dupaSens = true
		}
		return s, true
	case len(faraCratima) == 0:
		return s, false
	case n > 1:
		s.Recomandat, s.alege = faraCratima, true
		return s, true
	case !separatCorect && !(legat && !slices.ContainsFunc(strings.Split(scris, "-"), func(b string) bool { return !v.bucataExista(b) })):
		s.Recomandat, s.Motiv = faraCratima, "DOOM 3 are altă scriere"
		return s, true
	case !legat && toate(grup[0].citiri, func(x baza.Citire) bool {
		return x.F.Descriere == "Invariabil" || x.F.Descriere == "Formă unică"
	}): // „dealtfel”
		s.Recomandat, s.Motiv = faraCratima, "DOOM 3 are doar scrierea recomandată"
		return s, true
	}
	return s, false
}
