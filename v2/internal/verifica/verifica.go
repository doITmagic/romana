package verifica

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/doITmagic/romana/v2/internal/baza"
)

// Verificator se poate folosi din mai multe gorutine deodată.
type Verificator struct{ baza *baza.Baza }

func Nou(b *baza.Baza) *Verificator { return &Verificator{b} }

// trecere e o singură verificare, cu cititorul ei.
type trecere struct{ Baza *baza.Cititor }

// Felurile de semnal, după analiza din care vin.
const (
	FelNecunoscut = "necunoscut" // nu e în dicționar; poate fi și un cuvânt bun care lipsește
	FelScriere    = "scriere"
	FelForma      = "forma"
	FelAcord      = "acord"
)

type Semnal struct {
	Gasit      string      `json:"gasit"`
	Inceput    int         `json:"inceput"` // în caractere Unicode, de la 0
	Sfarsit    int         `json:"sfarsit"`
	Fel        string      `json:"fel"`
	Motiv      string      `json:"motiv"`
	Recomandat []string    `json:"recomandat,omitempty"`         // forma bună, numai când e sigură
	Diacritice []string    `json:"cu_alte_diacritice,omitempty"` // cuvinte care există și diferă doar prin diacritice; nesigure
	Apropiate  []string    `json:"apropiate,omitempty"`          // cuvinte din dicționar care seamănă la scriere; ghicite, nu se pun singure
	Slaba      bool        `json:"potrivire_slaba,omitempty"`    // niciun cuvânt apropiat nu e la o singură literă distanță
	FormeBaza  []FormeBaza `json:"forme_ale_bazei,omitempty"`    // formele cuvintelor de bază găsite, cele mai apropiate de ce s-a scris; tot ghicite
	Doom3      []string    `json:"doom3,omitempty"`
	Aplicat    bool        `json:"aplicat,omitempty"` // forma recomandată e deja pusă în „text_corectat”

	a, b     int
	leme     []string
	alege    bool
	dupaSens bool // are o formă recomandată, dar alegerea ține de sensul frazei
}

// FormeBaza: un cuvânt de bază și formele lui cele mai apropiate de cuvântul scris, fiecare cu ce formă este.
type FormeBaza struct {
	Baza  string         `json:"baza"`
	Forme []baza.FormaCe `json:"forme"`
}

type Alegere struct {
	Gasit string   `json:"gasit"`
	Sau   []string `json:"sau,omitempty"`
	Doom3 []string `json:"doom3,omitempty"`
}

type Raport struct {
	Curat     bool                        `json:"curat"` // niciun semnal
	Semnale   []Semnal                    `json:"semnale"`
	Corectat  string                      `json:"text_corectat,omitempty"` // textul cu formele sigure puse; lipsește dacă nu s-a pus niciuna
	Lipsesc   []string                    `json:"lipsesc_din_DOOM3,omitempty"`
	Nume      []string                    `json:"necunoscute_poate_nume,omitempty"`
	Corecte   []string                    `json:"corecte_nu_le_schimba,omitempty"`
	Alege     []Alegere                   `json:"alege_dupa_sens,omitempty"`
	Definitii map[string][]baza.Definitie `json:"definitii,omitempty"`
}

// Verifica face toate analizele. „explica” sunt cuvinte pentru care se cer definițiile, chiar dacă sunt scrise bine.
func (v *Verificator) Verifica(ctx context.Context, text string, explica []string) (Raport, error) {
	t := &trecere{v.baza.Cititor(ctx)}
	r := t.raport(text, explica)
	if err := t.Baza.Err(); err != nil {
		return Raport{}, fmt.Errorf("verificarea textului: %w", err)
	}
	return r, nil
}

func (v *trecere) raport(text string, explica []string) Raport {
	cuv := v.cuvinte(text)
	semnale, nume := v.existenta(cuv)
	semnale = append(semnale, v.forme(cuv)...)
	semnale = append(semnale, v.scriere(text, cuv)...)
	semnale = append(semnale, v.acord(text, cuv)...)

	r := Raport{Semnale: []Semnal{}, Nume: nume}
	gasite := map[string]bool{}
	for _, s := range semnale {
		if !s.alege {
			r.Semnale = append(r.Semnale, s)
			gasite[s.Gasit] = true
		}
	}
	slices.SortStableFunc(r.Semnale, func(x, y Semnal) int { return cmp.Compare(x.a, y.a) })
	r.Curat = len(r.Semnale) == 0
	pozitii(text, r.Semnale)
	r.Corectat = corecteaza(text, r.Semnale)

	leme := []string{}
	articole := map[string]bool{}
	for i := range r.Semnale { // articolul se dă o singură dată
		s := &r.Semnale[i]
		s.Doom3 = slices.DeleteFunc(slices.Clone(s.Doom3), func(a string) bool { vazut := articole[a]; articole[a] = true; return vazut })
		leme = append(leme, s.leme...)
	}
	vazut := map[string]bool{}
	for _, s := range semnale {
		if s.alege && !vazut[strings.ToLower(s.Gasit)] {
			vazut[strings.ToLower(s.Gasit)] = true
			r.Alege = append(r.Alege, Alegere{s.Gasit, s.Recomandat, s.Doom3})
		}
	}
	for _, c := range cuv {
		if gasite[c.text] || vazut[c.mic] {
			continue
		}
		if art := v.pluraleCuSens(c); art != nil {
			vazut[c.mic] = true
			r.Alege = append(r.Alege, Alegere{Gasit: c.text, Doom3: art})
			leme = append(leme, c.citiri[0].Lema)
		} else if v.acceptata(c) {
			r.Corecte = append(r.Corecte, c.text)
		} else if v.lipsesteDinDoom(c) {
			r.Lipsesc = append(r.Lipsesc, c.text)
		}
	}
	r.Corecte, r.Lipsesc = unice(r.Corecte), unice(r.Lipsesc)

	r.Definitii = map[string][]baza.Definitie{}
	for _, l := range unice(leme) {
		v.defineste(r.Definitii, l, l, 2, 200)
	}
	for _, e := range explica {
		w := curata(strings.TrimSpace(e))
		baze := []string{}
		for _, c := range v.Baza.Intregi(w) {
			baze = append(baze, c.Lema)
		}
		for _, l := range unice(baze) {
			v.defineste(r.Definitii, l, l, 6, 600)
		}
		if len(baze) == 0 {
			r.Definitii[w] = []baza.Definitie{}
		}
	}
	return r
}

func (v *trecere) defineste(out map[string][]baza.Definitie, nume, lema string, cate, lungime int) {
	defs := v.Baza.Definitii(lema, cate)
	for i := range defs {
		if t := []rune(defs[i].Text); len(t) > lungime {
			defs[i].Text = string(t[:lungime]) + "…"
		}
	}
	if len(defs) > 0 {
		out[nume] = defs
	}
}

// corecteaza pune în text formele sigure: semnalele cu o singură formă recomandată, care nu țin de sens, nu se calcă
// cu alt semnal și nu au semne Markdown în interior. Semnalele vin în ordine după început.
func corecteaza(text string, s []Semnal) string {
	var b strings.Builder
	de, capat := 0, 0 // capat: până unde ajung semnalele de dinainte
	for i := range s {
		calcat := s[i].a < capat || i+1 < len(s) && s[i+1].a < s[i].b
		capat = max(capat, s[i].b)
		gasit := text[s[i].a:s[i].b]
		if calcat || len(s[i].Recomandat) != 1 || s[i].dupaSens || reAccente.MatchString(gasit) || s[i].Recomandat[0] == gasit {
			continue
		}
		b.WriteString(text[de:s[i].a])
		b.WriteString(s[i].Recomandat[0])
		de, s[i].Aplicat = s[i].b, true
	}
	if de == 0 {
		return ""
	}
	return b.String() + text[de:]
}

// pozitii trece din octeți în caractere; semnalele sunt deja în ordine după început.
func pozitii(text string, s []Semnal) {
	octet, car := 0, 0
	for i := range s {
		car += utf8.RuneCountInString(text[octet:s[i].a])
		octet = s[i].a
		s[i].Inceput = car
		s[i].Sfarsit = car + utf8.RuneCountInString(text[s[i].a:s[i].b])
	}
}

func unice[T comparable](s []T) []T {
	var out []T
	for _, x := range s {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

func primele(s []string, n int) []string { return s[:min(n, len(s))] }

func caLa(model, s string) string { // păstrează majuscula din text
	if eMare(model) {
		r, n := utf8.DecodeRuneInString(s)
		return strings.ToUpper(string(r)) + s[n:]
	}
	return s
}
