package mcp

import (
	"maps"
	"testing"
)

func TestSemne(t *testing.T) {
	const (
		spatiu      = "semn între litere, fără spațiu"
		interior    = "spațiu în interiorul delimitatorului"
		faraPereche = "delimitator fără pereche"
	)
	for _, caz := range []struct {
		nume, text string
		asteptate  map[string]int
	}{
		{"pereche mixtă", "„Nu plec“, a spus el.", map[string]int{"RO-TIP-055:“": 1}},
		{"perechi imbricate", "„Spune «vin» și „plec”.”", nil},
		{"pereche englezească", "“Nu plec”", map[string]int{"RO-TIP-055:“": 1}},
		{"spații interioare", "„ Nu plec ”", map[string]int{interior + ":„": 1, interior + ":”": 1}},
		{"închidere izolată", "text) continuă", map[string]int{faraPereche + ":)": 1}},
		{"punct între cuvinte", "Gata.Continuă. Rămâne.închis.", map[string]int{spatiu + ":.": 2}},
		{"alte semne", "Știi?Continuă,mâine", map[string]int{spatiu + ":?": 1, spatiu + ":,": 1}},
		{"abrevieri și inițiale", "a.c., I.L. Caragiale, dr.Popescu, S.U.A.", nil},
		{"numere și date", "3,14; 3.14; 12:05; 10.02.2026", nil},
		{"adrese", "https://exemplu.ro/a,b nume.prenume@exemplu.ro exemplu.ro sub.exemplu.museum site.museum/path", nil},
		{"zone protejate", "---\ntitlu: Greșit.Aici („\n---\n`Greșit.Aici („` <code>că,da”</code> $x,y+z)$", nil},
		{"delimitatori în jurul codului", "„`cod)“) (`”", nil},
	} {
		t.Run(caz.nume, func(t *testing.T) {
			g := nouaGrafie(caz.text)
			g.tipografie()
			gasite := map[string]int{}
			for _, i := range g.categorii[1] {
				if got := caz.text[i.Inceput:i.Sfarsit]; got != i.Fragment {
					t.Errorf("fragment la poziția indicată: %q, așteptat %q", got, i.Fragment)
				}
				tip := i.Tip
				if i.Regula == "RO-TIP-055" {
					tip = i.Regula
				}
				gasite[tip+":"+i.Fragment]++
			}
			if !maps.Equal(gasite, caz.asteptate) {
				t.Errorf("indicii: %v, așteptate: %v", gasite, caz.asteptate)
			}
		})
	}
}
