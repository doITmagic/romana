package accent

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestAccentUnivoc(t *testing.T) {
	svg := `<svg width="200" height="200"><defs><path fill="none" stroke-width="0.5" d="M 0 0 L 4 0" transform="matrix(1,0,0,-1,20,40)"/></defs><path fill="none" stroke-width="0.5" d="M 0 0 L 4 0" transform="matrix(1,0,0,-1,24,40)"/><g><use x="20" y="38.5"/><use x="24" y="38.5"/><use x="28" y="38.5"/><use x="32" y="38.5"/></g></svg>`
	for _, grosime := range []string{"0.5", "0.453"} {
		pages, err := citesteLotSVG(strings.NewReader(strings.ReplaceAll(svg, `stroke-width="0.5"`, `stroke-width="`+grosime+`"`)))
		if err != nil {
			t.Fatal(err)
		}
		if len(pages) != 1 {
			t.Fatalf("pagini: %d", len(pages))
		}
		data := pages[0]
		for _, tc := range []struct {
			text string
			box  dreptunghi
			want int
		}{
			{"bar", dreptunghi{20, 30, 12, 11}, 1},
			{"b ar", dreptunghi{20, 30, 12, 11}, -1},
			{"a\u0301r", dreptunghi{24, 30, 8, 11}, -1},
			{"brr", dreptunghi{20, 30, 12, 11}, -1},
			{"bar", dreptunghi{20, 43, 12, 11}, -1},
		} {
			if got := data.accent(tc.text, tc.box); got != tc.want {
				t.Errorf("%q: %d != %d", tc.text, got, tc.want)
			}
		}
	}
}

func TestAccentPastratInMarcaj(t *testing.T) {
	g := geometrie{glife: []punct{{20, 38.5}, {24, 38.5}, {28, 38.5}}, linii: []linie{{24, 28, 40}}}
	tokens := []xml.Token{xml.StartElement{Name: xml.Name{Local: "b"}}, xml.CharData("ba"), xml.EndElement{Name: xml.Name{Local: "b"}}, xml.CharData("r")}
	marcheazaFragment(tokens, g, dreptunghi{20, 30, 12, 11})
	if string(tokens[1].(xml.CharData)) != "ba\u0301" || string(tokens[3].(xml.CharData)) != "r" {
		t.Fatalf("%v", tokens)
	}
}
