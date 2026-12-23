// Package verifica face, într-o singură trecere, toate analizele unui text: cuvintele care nu există,
// formele nerecomandate, scrierea după DOOM 3 și acordul între cuvinte vecine.
package verifica

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/doITmagic/romana/v2/internal/baza"
)

type cuvant struct {
	text       string // cum e scris în textul primit
	w          string // cu diacriticele și cratima aduse la forma obișnuită
	mic        string
	a, b       int // poziția în octeți
	prim       bool
	lipitDupa  bool // între el și cuvântul următor e doar un spațiu
	prescurtat bool // urmat de punct și apoi de literă mică, cifră sau siglă: „nr. 12”, „fact. din”, „inv. DC-3323”
	citiri     []baza.Citire
	citiriToat []baza.Citire
}

var (
	sedile = strings.NewReplacer("ş", "ș", "ţ", "ț", "Ş", "Ș", "Ţ", "Ț", "‑", "-", "’", "'")
	// Ce nu e text românesc: cod, adrese, etichete. Se sar, fără să se mute pozițiile.
	reSarit = regexp.MustCompile("(?s)```.*?(?:```|\\z)|`[^`\n]*`|\\]\\([^)\\s]*\\)|https?://[^\\s)>\\]]+|www\\.[^\\s)>\\]]+|[\\w.+-]+@[\\w-]+\\.[\\w.]+|</?[a-zA-Z][^>\n]*>|\\{\\{.*?\\}\\}" +
		// nume de fișiere și de site-uri: „autorizatie-construire.jpg”
		"|[\\p{L}\\p{N}_-]+(?:\\.[\\p{L}\\p{N}_-]+)*\\.[a-z][a-z0-9]{1,4}\\b")
	// Semnele Markdown lipite de cuvinte nu întrerup vecinătatea: „o **femeie** gravida”.
	reAccente   = regexp.MustCompile(`\*+|_{1,3}|~~`)
	rePunctApoi = regexp.MustCompile(`^\.[ \t\x{a0}]*(?:[\p{Ll}\p{N}]|\p{Lu}[\p{Lu}\p{N}]+(?:[^\p{Ll}]|$))`)
	reLista     = regexp.MustCompile(`^\s*(?:[-*+•]|\d+[.)]|#{1,6}|>|\|)*\s*$`)
)

func curata(s string) string { return sedile.Replace(norm.NFC.String(s)) }

func eMare(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsUpper(r)
}

func (v *trecere) cuvinte(text string) []cuvant {
	sarite := reSarit.FindAllStringIndex(text, -1)
	var out []cuvant
	for _, m := range baza.ReCuvant.FindAllStringIndex(text, -1) {
		for len(sarite) > 0 && sarite[0][1] <= m[0] {
			sarite = sarite[1:]
		}
		if len(sarite) > 0 && sarite[0][0] < m[1] {
			continue
		}
		c := cuvant{text: text[m[0]:m[1]], a: m[0], b: m[1]}
		c.w = curata(c.text)
		c.mic = strings.ToLower(c.w)
		c.prim = incepePropozitia(text[:m[0]])
		c.prescurtat = rePunctApoi.MatchString(text[m[1]:])
		c.citiriToat = v.Baza.Citiri(c.w)
		for _, x := range c.citiriToat {
			if !x.Lipit {
				c.citiri = append(c.citiri, x)
			}
		}
		if n := len(out); n > 0 {
			out[n-1].lipitDupa = reAccente.ReplaceAllString(text[out[n-1].b:m[0]], "") == " "
		}
		out = append(out, c)
	}
	return out
}

func incepePropozitia(inainte string) bool {
	rand := inainte[strings.LastIndexByte(inainte, '\n')+1:]
	if reLista.MatchString(rand) {
		return true
	}
	rand = strings.TrimRight(rand, " \t\u00a0„”\"«»(–—-*_~|[")
	r, _ := utf8.DecodeLastRuneInString(rand)
	return rand == "" || strings.ContainsRune(".!?…:", r)
}
