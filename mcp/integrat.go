package mcp

import (
	"context"
	"encoding/json"
	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/lint"
	"github.com/doITmagic/romana/verifica"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxTextIntegrat = 20000

func verificaTextPublic() unealta {
	sch := schemaMax("text", "Textul de verificat.", maxTextIntegrat)
	sch["properties"].(map[string]any)["atentie"] = map[string]any{"type": "array", "maxItems": 5, "items": map[string]any{"type": "string", "maxLength": 100, "minLength": 1}, "description": "Termeni din text pentru care vrei indicii de sens sau variante."}
	return unealta{Name: "verifica_text", Title: "Verifică un text în context", InputSchema: sch, Annotations: doarCitire("Verifică un text în context"), Description: `Pentru revizie, separă greșelile sigure de formele necunoscute și variantele de judecat în context.
{"text":"Am  pus masa."}`}
}

type analizaForme struct {
	*dex.CuvintePublic
	nerecomandate []string
}

func (a *analizaForme) Exista(ctx context.Context, s string) (bool, error) {
	ok, nerecomandata, err := a.StareForma(ctx, s)
	if err == nil && nerecomandata {
		a.nerecomandate = append(a.nerecomandate, s)
	}
	return ok, err
}

type raportIntegrat struct {
	Observatii     []lint.Observatie     `json:"observatii,omitempty"`
	Necunoscute    []verifica.Necunoscut `json:"necunoscute,omitempty"`
	Fise           []fisa                `json:"fise,omitempty"`
	FaraDiacritice string                `json:"fara_diacritice,omitempty"`
	Trunchiat      bool                  `json:"trunchiat,omitempty"`
	Limite         string                `json:"limite"`
}

type fisa struct {
	Cuvant  string                   `json:"cuvant"`
	Motiv   string                   `json:"motiv"`
	Leme    []dex.LemaPublica        `json:"leme,omitempty"`
	Indicii []dex.PotrivireSemantica `json:"indicii_semantice,omitempty"`
	Norme   []dex.NormaDOOM          `json:"norme_doom,omitempty"`
	Reguli  []string                 `json:"reguli,omitempty"`
}

// vecinatate caută termenul întreg, fără să accepte o parte din alt cuvânt.
func vecinatate(text, termen string) string {
	t := []rune(strings.ToLower(text))
	q := []rune(strings.ToLower(termen))
	litera := func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || unicode.IsMark(r)
	}
	for i := 0; i+len(q) <= len(t); i++ {
		j := i + len(q)
		if len(q) == 0 || t[i] != q[0] || i > 0 && litera(t[i-1]) || j < len(t) && litera(t[j]) {
			continue
		}
		if string(t[i:j]) == string(q) {
			return string(t[max(0, i-90):min(len(t), j+90)])
		}
	}
	return ""
}

func (p *Public) verificaIntegrat(ctx context.Context, args json.RawMessage) map[string]any {
	var a struct {
		Text    string          `json:"text"`
		Atentie json.RawMessage `json:"atentie"`
	}
	if json.Unmarshal(args, &a) != nil || strings.TrimSpace(a.Text) == "" || utf8.RuneCountInString(a.Text) > maxTextIntegrat {
		return rezultatEroare("Trimite un text nevid de cel mult 20.000 de caractere.")
	}
	var atentie []string
	if a.Atentie != nil && (json.Unmarshal(a.Atentie, &atentie) != nil || atentie == nil || len(atentie) > 5) {
		return rezultatEroare("Câmpul „atentie” acceptă cel mult cinci cuvinte sau expresii.")
	}
	for _, s := range atentie {
		if strings.TrimSpace(s) == "" || strings.ContainsAny(s, "\r\n") || utf8.RuneCountInString(s) > 100 || vecinatate(a.Text, s) == "" {
			return rezultatEroare("Fiecare termen indicat trebuie să apară în text ca un cuvânt sau o expresie de cel mult 100 de caractere.")
		}
	}
	analiza := &analizaForme{CuvintePublic: p.cuvinte}
	r, err := verifica.Text(ctx, analiza, a.Text)
	if err != nil {
		return rezultatEroare("Nu am putut verifica textul.")
	}
	out := raportIntegrat{Limite: "Numai observațiile sunt corecturi sigure. Judecă în context sugestiile, acordul și sensul. O listă goală nu garantează corectitudinea.", FaraDiacritice: r.FaraDiacritice}
	if len(r.Lint) > MaxObservatii {
		out.Trunchiat = true
	}
	out.Observatii = r.Lint[:min(len(r.Lint), MaxObservatii)]
	vazut := map[string]bool{}
	adauga := func(s, motiv string) error {
		k := dex.Normalizeaza(s)
		if vazut[k] || len([]rune(k)) > 100 {
			return nil
		}
		if len(out.Fise) >= 5 {
			out.Trunchiat = true
			return nil
		}
		zona := vecinatate(a.Text, s)
		if zona == "" {
			return nil
		}
		f, err := p.fisaCuvant(ctx, s, zona, motiv)
		if err != nil {
			return err
		}
		if f != nil {
			out.Fise = append(out.Fise, *f)
			vazut[k] = true
		}
		return nil
	}
	for _, s := range atentie {
		if err := adauga(s, ""); err != nil {
			return rezultatEroare("Verificarea termenului a eșuat.")
		}
	}
	for _, s := range analiza.nerecomandate {
		if err := adauga(s, "variantă nerecomandată în dexonline"); err != nil {
			return rezultatEroare("Verificarea variantelor a eșuat.")
		}
	}
	for _, n := range r.Necunoscute {
		if n.Neverificat || r.SemnalatDeLint(n) {
			continue
		}
		if len(out.Necunoscute) == 50 {
			out.Trunchiat = true
			break
		}
		out.Necunoscute = append(out.Necunoscute, n)
		if len(n.Sugestii) > 0 {
			if err := adauga(n.Cuvant, "grafie neconfirmată, cu alternative"); err != nil {
				return rezultatEroare("Consultarea dicționarului a eșuat.")
			}
		}
	}
	if len(out.Fise) > 0 {
		out.Limite += " Articole extrase automat din DOOM 3 (2021). Forme și relații din dexonline. Definiții © dexonline, GPL-2.0-or-later, https://dexonline.ro/license."
	}
	return rezultatOk(out)
}

func (p *Public) fisaCuvant(ctx context.Context, s, zona, motiv string) (*fisa, error) {
	r, err := p.cuvinte.Cauta(ctx, p.dictionar, s)
	if err != nil {
		return nil, err
	}
	// Grafiile fără diacritice apropiate sunt utile doar când forma lipsește.
	if motiv != "grafie neconfirmată, cu alternative" {
		norm := dex.Normalizeaza(s)
		exacte := r.Leme[:0]
		for _, l := range r.Leme {
			exact := dex.Normalizeaza(l.Forma) == norm
			for _, f := range l.Forme {
				if f.Text == norm {
					exact = true
					break
				}
			}
			if exact {
				exacte = append(exacte, l)
			}
		}
		r.Leme = exacte
	}
	if len(r.Leme) == 0 {
		return nil, nil
	}
	if motiv == "" {
		for _, l := range r.Leme {
			// Aceeași definiție poate apărea în ambele ediții.
			distincte := map[string]bool{}
			for _, d := range l.DEX {
				distincte[d.Text] = true
			}
			if len(l.DOOM) > 1 || len(distincte) > 1 {
				motiv = "mai multe intrări pentru aceeași grafie"
				break
			}
		}
		if motiv == "" && len(r.Leme) > 1 {
			motiv = "mai multe interpretări posibile"
		}
		if motiv == "" {
			return nil, nil
		}
	}
	f := &fisa{Cuvant: s, Motiv: motiv}
	for _, l := range r.Leme[:min(len(r.Leme), 2)] {
		l.Relatii = nil
		if len(l.DEX) > 1 || len(l.DOOM) > 2 || len(l.Forme) > 3 {
			l.Trunchiat = true
		}
		l.DEX = l.DEX[:min(len(l.DEX), 1)]
		if len(l.DEX) > 0 {
			if t := []rune(l.DEX[0].Text); len(t) > 220 {
				l.DEX[0].Text = string(t[:220]) + "…"
				l.Trunchiat = true
			}
		}
		l.DOOM = l.DOOM[:min(len(l.DOOM), 2)]
		l.Forme = l.Forme[:min(len(l.Forme), 3)]
		f.Leme = append(f.Leme, l)
	}
	f.Indicii, err = p.cuvinte.Semantica(ctx, p.dictionar, s, zona)
	if err != nil {
		return nil, err
	}
	f.Norme, err = p.cuvinte.CautaNorme(ctx, s, 1)
	if err != nil {
		return nil, err
	}
	if p.reguli != nil {
		reguli, _ := p.reguli.Cauta(s, 2)
		for _, reg := range reguli {
			f.Reguli = append(f.Reguli, reg.ID+" "+reg.Titlu)
		}
	}
	return f, nil
}
