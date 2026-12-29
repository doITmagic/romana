package mcp

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/doITmagic/romana/lint"
)

func (g *analizaGrafie) tipografie() {
	ignorat := lint.Ignorat(g.text)
	type deschidere struct {
		z       intervalGrafie
		semn    rune
		inchide rune
	}
	var stiva []deschidere
	perechi := map[rune]rune{'(': ')', '[': ']', '{': '}', '„': '”', '«': '»', '“': '”', '"': '"'}
	faraPereche := func(z intervalGrafie) {
		i := indiciuGrafie{Tip: "delimitator fără pereche"}
		if strings.ContainsAny(g.text[z.a:z.b], "„”«»“\"") {
			i.Regula = "RO-TIP-054"
		}
		g.adauga(1, z, i)
	}
	for a, r := range g.text {
		if ignorat(a) || r == utf8.RuneError {
			continue
		}
		b := a + utf8.RuneLen(r)
		z := intervalGrafie{a, b}
		ant, latimeAnt := utf8.DecodeLastRuneInString(g.text[:a])
		urm, _ := utf8.DecodeRuneInString(g.text[b:])
		if strings.ContainsRune(".,;:!?…", r) && unicode.IsLetter(ant) && unicode.IsLetter(urm) &&
			!ignorat(a-latimeAnt) && !ignorat(b) && (r != '.' || !punctInAbreviereSauAdresa(g.text, a)) {
			g.adauga(1, z, indiciuGrafie{Tip: "semn între litere, fără spațiu", Regula: "RO-TIP-068"})
		}
		n := len(stiva)
		// „…” este perechea recomandată. „…“ se echilibrează ca pereche,
		// cu un indiciu pentru grafia mixtă dat chiar la închidere.
		mixt := n > 0 && stiva[n-1].semn == '„' && r == '“' &&
			!(unicode.IsSpace(ant) && (unicode.IsLetter(urm) || unicode.IsNumber(urm)))
		switch final, deschide := perechi[r]; {
		case mixt || n > 0 && stiva[n-1].inchide == r:
			stiva = stiva[:n-1]
			if mixt {
				g.adauga(1, z, indiciuGrafie{Tip: "ghilimele mixte", Regula: "RO-TIP-055"})
			}
			if ant == ' ' {
				g.adauga(1, z, indiciuGrafie{Tip: "spațiu în interiorul delimitatorului"})
			}
		case deschide:
			stiva = append(stiva, deschidere{z, r, final})
			if r == '"' || r == '“' {
				g.adauga(1, z, indiciuGrafie{Tip: "ghilimele drepte sau englezești", Regula: "RO-TIP-055"})
			}
			if urm == ' ' {
				g.adauga(1, z, indiciuGrafie{Tip: "spațiu în interiorul delimitatorului"})
			}
		case strings.ContainsRune(")]}”»", r):
			faraPereche(z)
		}
	}
	for _, d := range stiva {
		faraPereche(d.z)
	}
}

// Punctul poate ține de o abreviere sau de o adresă fără protocol.
// Păstrăm cazurile ambigue, fără liste de cuvinte sau de domenii.
func punctInAbreviereSauAdresa(text string, punct int) bool {
	stanga := punct
	litere := 0
	for stanga > 0 {
		r, n := utf8.DecodeLastRuneInString(text[:stanga])
		if !unicode.IsLetter(r) {
			break
		}
		litere++
		stanga -= n
	}
	if litere <= 3 {
		return true
	}

	// Domeniul fără protocol are de obicei un sufix scurt, o altă
	// etichetă separată cu punct sau o cale după nume.
	sufix := punct + 1
	dreapta := sufix
	for dreapta < len(text) && text[dreapta] >= 'a' && text[dreapta] <= 'z' {
		dreapta++
	}
	if dreapta == sufix {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[dreapta:])
	if unicode.IsLetter(r) || unicode.IsNumber(r) {
		return false
	}
	dotStanga := stanga > 1 && text[stanga-1] == '.' && text[stanga-2] != '.'
	dotDreapta := r == '.' && dreapta+1 < len(text) && text[dreapta+1] >= 'a' && text[dreapta+1] <= 'z'
	return dreapta-sufix >= 2 && dreapta-sufix <= 3 || dotStanga || dotDreapta || r == '/'
}
