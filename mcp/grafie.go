package mcp

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/verifica"
)

func grafiePublic() unealta {
	const titlu = "Analizează ortografia și tipografia"
	sch := schemaMax("text", "Textul original, cel mult 20.000 de caractere.", maxTextIntegrat)
	sch["properties"].(map[string]any)["atentie"] = map[string]any{"type": "array", "maxItems": 5, "items": map[string]any{"type": "string", "minLength": 1, "maxLength": 100}, "description": "Cuvinte sau grupuri consecutive din text pentru care ceri atestări."}
	return unealta{Name: "analizeaza_grafia", Title: titlu, InputSchema: sch, Annotations: doarCitire(titlu), Description: `Oferă indicii de ortografie și tipografie cu surse și poziții, fără corectare automată (maximum 20000 de caractere).
{"text":"Am  venit."}`}
}

type raportGrafie struct {
	Cuvinte        int                    `json:"cuvinte"`
	Indicii        []indiciuGrafie        `json:"indicii,omitempty"`
	Reguli         map[string]reperGrafie `json:"reguli,omitempty"`
	FaraDiacritice bool                   `json:"fara_diacritice,omitempty"`
	Trunchiat      bool                   `json:"trunchiat,omitempty"`
	Limite         string                 `json:"limite"`
}
type reperGrafie struct {
	Titlu    string   `json:"titlu"`
	Nivel    string   `json:"nivel"`
	Sursa    string   `json:"sursa,omitempty"`
	Sectiuni []string `json:"sectiuni_doom3,omitempty"`
}
type indiciuGrafie struct {
	Tip         string     `json:"tip"`
	Fragment    string     `json:"fragment"`
	Inceput     int        `json:"inceput"`
	Sfarsit     int        `json:"sfarsit"`
	Aparitii    int        `json:"aparitii,omitempty"`
	Regula      string     `json:"regula,omitempty"`
	Nota        string     `json:"nota,omitempty"`
	Alternative []string   `json:"alternative,omitempty"`
	Atestari    []atestare `json:"atestari,omitempty"`
	cauta       string
}
type atestare struct {
	Lema    string   `json:"lema"`
	Functii []string `json:"functii,omitempty"`
	DEX     []string `json:"dex,omitempty"`
	Pagini  []int    `json:"pagini_doom3,omitempty"`
}

func (p *Public) grafie(ctx context.Context, args json.RawMessage) map[string]any {
	var a struct {
		Text    string
		Atentie json.RawMessage
	}
	if json.Unmarshal(args, &a) != nil || strings.TrimSpace(a.Text) == "" || utf8.RuneCountInString(a.Text) > maxTextIntegrat {
		return rezultatEroare("Trimite un text nevid de cel mult 20.000 de caractere.")
	}
	var cerute []string
	if a.Atentie != nil && (json.Unmarshal(a.Atentie, &cerute) != nil || cerute == nil || len(cerute) > 5) {
		return rezultatEroare("Trimite cel mult cinci termeni în câmpul „atentie”.")
	}
	g := nouaGrafie(a.Text)
	for _, s := range cerute {
		if !g.cere(s) {
			return rezultatEroare("Indică un cuvânt sau un grup de cel mult 100 de caractere din textul analizabil.")
		}
	}
	g.tipografie()
	if err := g.lexic(ctx, p); err != nil {
		return rezultatEroare("Analiza dicționarelor nu a putut fi finalizată.")
	}
	out, err := g.raport(ctx, p)
	if err != nil {
		return rezultatEroare("Sursele nu au putut fi consultate.")
	}
	return rezultatOk(out)
}

type intervalGrafie struct{ a, b int }
type analizaGrafie struct {
	text           string
	cuvinte        []intervalGrafie
	categorii      [5][]indiciuGrafie
	faraDiacritice bool
}

func nouaGrafie(text string) *analizaGrafie {
	g := &analizaGrafie{text: text}
	for a, b := range verifica.Cuvinte(text) {
		g.cuvinte = append(g.cuvinte, intervalGrafie{a, b})
	}
	return g
}

func (g *analizaGrafie) adauga(c int, z intervalGrafie, i indiciuGrafie) {
	i.Inceput, i.Sfarsit = z.a, z.b
	i.Fragment = g.text[z.a:z.b]
	g.categorii[c] = append(g.categorii[c], i)
}

func (g *analizaGrafie) cere(s string) bool {
	if strings.TrimSpace(s) == "" || strings.ContainsAny(s, "\r\n") || utf8.RuneCountInString(s) > 100 {
		return false
	}
	n := len(strings.Fields(s))
	for j, z := range g.cuvinte {
		if j+n > len(g.cuvinte) {
			break
		}
		z.b = g.cuvinte[j+n-1].b
		if strings.EqualFold(g.text[z.a:z.b], s) && doarCuvinte(s) {
			g.adauga(0, z, indiciuGrafie{Tip: "termen cerut", cauta: s})
			return true
		}
	}
	return false
}

func doarCuvinte(s string) bool {
	for _, part := range strings.Fields(s) {
		ok := false
		for a, b := range verifica.Cuvinte(part) {
			ok = a == 0 && b == len(part)
		}
		if !ok {
			return false
		}
	}
	return true
}

// Alegem alternativ din categorii după parcurgerea întregului text.
// Astfel, multe spații consecutive nu ascund informația lexicală.
func (g *analizaGrafie) raport(ctx context.Context, p *Public) (raportGrafie, error) {
	out := raportGrafie{Cuvinte: len(g.cuvinte), Reguli: map[string]reperGrafie{}, FaraDiacritice: g.faraDiacritice, Limite: "Poziții în octeți [început, sfârșit). Decide în context. Absența unei forme nu dovedește o greșeală. Sensul și acordul rămân de analizat."}
	regula := func(id string) {
		if _, ok := out.Reguli[id]; ok {
			return
		}
		if r, ok := p.reguli.DupaID(id); ok {
			var sursa string
			for linie := range strings.SplitSeq(r.Text, "\n") {
				if s, ok := strings.CutPrefix(linie, "- Sursă: "); ok {
					sursa = s
					break
				}
			}
			out.Reguli[id] = reperGrafie{Titlu: r.Titlu, Nivel: r.Nivel, Sursa: sursa}
		}
	}
	if out.FaraDiacritice {
		regula("RO-TIP-119")
	}
	for n := 0; ; n++ {
		gata := true
		for _, lista := range g.categorii {
			if n >= len(lista) {
				continue
			}
			gata = false
			i := lista[n]
			if len(out.Indicii) >= 20 || utf8.RuneCountInString(i.Fragment) > 100 {
				out.Trunchiat = true
				continue
			}
			if i.cauta != "" {
				dovezi, mai, err := p.atestari(ctx, i.cauta)
				if err != nil {
					return out, err
				}
				out.Trunchiat = out.Trunchiat || mai
				i.Atestari = dovezi
				if i.Tip == "termen cerut" {
					i.Alternative, err = p.cuvinte.Sugestii(ctx, i.cauta, 5)
					if err != nil {
						return out, err
					}
				}
				if len(dovezi) == 0 && i.Tip == "termen cerut" {
					i.Nota = "Fără atestare exactă în rezultatele consultate."
				}
			}
			if i.Regula != "" {
				regula(i.Regula)
			}
			out.Indicii = append(out.Indicii, i)
		}
		if gata {
			break
		}
	}
	for id, r := range out.Reguli {
		sectiuni, err := p.cuvinte.SectiuniGrafie(ctx, r.Sursa)
		if err != nil {
			return out, err
		}
		r.Sectiuni = sectiuni
		out.Reguli[id] = r
	}
	for _, i := range out.Indicii {
		if len(i.Atestari) > 0 || len(i.Alternative) > 0 {
			out.Limite += " Forme din dexonline. Paginile DOOM 3 (2021) privesc lema. Alternativele pot avea alte sensuri."
			break
		}
	}
	return out, nil
}

func (p *Public) atestari(ctx context.Context, s string) ([]atestare, bool, error) {
	r, err := p.cuvinte.Cauta(ctx, p.dictionar, s, "forme", "dex", "doom")
	if err != nil {
		return nil, false, err
	}
	var out []atestare
	mai := r.Trunchiat
	norm := dex.Normalizeaza(s)
	for _, l := range r.Leme {
		a := atestare{Lema: l.Forma}
		exact := dex.Normalizeaza(l.Forma) == norm
		for _, f := range l.Forme {
			if f.Text == norm {
				exact = true
				if f.Functie != "" && !slices.Contains(a.Functii, f.Functie) {
					a.Functii = append(a.Functii, f.Functie)
				}
			}
		}
		if !exact {
			continue
		}
		mai = mai || l.Trunchiat
		for _, d := range l.DEX {
			if !slices.Contains(a.DEX, d.Sursa) {
				a.DEX = append(a.DEX, d.Sursa)
			}
		}
		for _, d := range l.DOOM {
			if !slices.Contains(a.Pagini, d.Pagina) {
				a.Pagini = append(a.Pagini, d.Pagina)
			}
		}
		if len(out) == 3 {
			return out, true, nil
		}
		out = append(out, a)
	}
	return out, mai, nil
}
