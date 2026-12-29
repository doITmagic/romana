package mcp

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/reguli"
	"github.com/doITmagic/romana/verifica"
)

func (g *analizaGrafie) lexic(ctx context.Context, p *Public) error {
	a := &analizaForme{CuvintePublic: p.cuvinte}
	r, err := verifica.Indicii(ctx, a, g.text)
	if err != nil {
		return err
	}
	// RO-TIP-119 privește documentul. Nu numărăm semne din cod sau adrese.
	// Dacă majoritatea cuvintelor nu sunt recunoscute, limba e incertă.
	g.faraDiacritice = len(g.cuvinte) > 40 && len(r.Necunoscute)*2 < len(g.cuvinte)
	for _, o := range r.Lint {
		tip := "potrivire mecanică"
		if o.Regula == "" {
			tip = "spații consecutive"
		}
		g.adauga(1, intervalGrafie{o.Inceput, o.Sfarsit}, indiciuGrafie{Tip: tip, Regula: o.Regula, Nota: o.Nota})
	}
	nerecomandate := map[string]bool{}
	for _, s := range a.nerecomandate {
		nerecomandate[dex.Normalizeaza(s)] = true
	}
	prima := map[string]intervalGrafie{}
	numar := map[string]int{}
	var ordine []string
	var cautari []string
	for _, z := range g.cuvinte {
		s := dex.Normalizeaza(g.text[z.a:z.b])
		if strings.ContainsAny(s, "ăâîșț") {
			g.faraDiacritice = false
		}
		numar[s]++
		if numar[s] > 1 {
			continue
		}
		prima[s] = z
		ordine = append(ordine, s)
	}
	for _, s := range ordine {
		z := prima[s]
		if nerecomandate[s] {
			g.adauga(2, z, indiciuGrafie{Tip: "variantă nerecomandată în dexonline", cauta: s})
		}
	}
	for _, n := range r.Necunoscute {
		if !n.Neverificat {
			cautari = append(cautari, n.Cuvant)
		}
	}
	grupuri := g.grupuri(numar)
	for _, s := range grupuri {
		cautari = append(cautari, s.forma, strings.ReplaceAll(s.forma, " ", "-"), strings.ReplaceAll(s.forma, " ", ""))
	}
	gasit, err := p.cuvinte.GrafiiAtestate(ctx, p.dictionar, cautari)
	if err != nil {
		return err
	}
	for _, gr := range grupuri {
		s := gr.forma
		cratima := strings.ReplaceAll(s, " ", "-")
		if gasit[s] {
			i := indiciuGrafie{Tip: "grup atestat", cauta: s}
			legat := strings.ReplaceAll(s, " ", "")
			if gasit[legat] {
				i.Alternative = append(i.Alternative, legat)
				i.Regula = regulaGrafii(p.reguli, s, legat)
			}
			if gasit[cratima] {
				i.Alternative = append(i.Alternative, cratima)
			}
			if len(i.Alternative) > 0 {
				i.Nota = "Grafiile sunt atestate. Sensul sau rolul gramatical poate diferi."
			}
			g.adauga(3, gr.z, i)
		} else if gasit[cratima] {
			g.adauga(3, gr.z, indiciuGrafie{Tip: "grafie cu cratimă atestată", Regula: "RO-GRA-082", Nota: "Grupul liber poate avea alt sens.", Alternative: []string{cratima}, cauta: cratima})
		}
	}
	vazut := map[string]bool{}
	for _, n := range r.Necunoscute {
		s := dex.Normalizeaza(n.Cuvant)
		if n.Neverificat || r.SemnalatDeLint(n) || vazut[s] {
			continue
		}
		vazut[s] = true
		i := indiciuGrafie{Tip: "formă negăsită în indexuri", Alternative: n.Sugestii}
		if !gasit[s] {
			for _, alt := range n.Sugestii {
				if z, ok := prima[alt]; ok {
					g.adauga(4, z, indiciuGrafie{Tip: "grafii diferite în document", Alternative: []string{n.Cuvant}, cauta: alt})
					break
				}
			}
		}
		if gasit[s] {
			i.Tip = "titlu DEX fără formă în index"
			i.cauta = s
			i.Alternative = nil
		}
		g.adauga(2, intervalGrafie{n.Inceput, n.Sfarsit}, i)
	}
	for c, lista := range g.categorii {
		if c == 1 {
			continue
		}
		for j, i := range lista {
			if n := numar[dex.Normalizeaza(strings.Join(strings.Fields(i.Fragment), " "))]; n > 1 {
				lista[j].Aparitii = n
			}
		}
	}
	return nil
}

type grupGrafie struct {
	z     intervalGrafie
	forma string
}

// O coincidență în clasamentul căutării nu e suficientă. Cerem ambele
// grafii întregi în aceeași regulă, păstrând diacriticele.
func regulaGrafii(col *reguli.Colectie, separat, legat string) string {
	lista, _ := col.Cauta(legat, 10)
	for _, r := range lista {
		cuvinte := strings.FieldsFunc(strings.ToLower(r.Titlu+" "+r.Text), func(c rune) bool { return !unicode.IsLetter(c) && c != '-' })
		text := " " + strings.Join(cuvinte, " ") + " "
		if strings.Contains(text, " "+separat+" ") && strings.Contains(text, " "+legat+" ") {
			return r.ID
		}
	}
	return ""
}

// Nu trecem peste semne de punctuație, cod sau sfârșit de rând.
func (g *analizaGrafie) grupuri(numar map[string]int) []grupGrafie {
	var out []grupGrafie
	for j, z := range g.cuvinte {
		for k := j + 1; k < min(j+4, len(g.cuvinte)); k++ {
			urm := g.cuvinte[k]
			sep := g.text[z.b:urm.a]
			if strings.TrimSpace(sep) != "" || strings.ContainsAny(sep, "\r\n") {
				break
			}
			z.b = urm.b
			fragment := g.text[z.a:z.b]
			if utf8.RuneCountInString(fragment) > 100 {
				break
			}
			s := dex.Normalizeaza(strings.Join(strings.Fields(fragment), " "))
			numar[s]++
			if numar[s] == 1 {
				out = append(out, grupGrafie{z, s})
			}
		}
	}
	return out
}
