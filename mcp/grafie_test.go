package mcp

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// Textul și programul rămân identice. Schimbăm doar intrările indexului.
func TestGrafieDepindeDeIndex(t *testing.T) {
	termen := func() string {
		var b strings.Builder
		for range 8 {
			b.WriteByte('a' + byte(rand.IntN(26)))
		}
		return b.String()
	}
	var grupuri, articole []string
	for n := 2; n <= 4; n++ {
		var cuvinte []string
		for range n {
			cuvinte = append(cuvinte, termen())
		}
		grup := strings.Join(cuvinte, " ")
		grupuri = append(grupuri, grup)
		articole = append(articole, grup, strings.Join(cuvinte, ""), strings.Join(cuvinte, "-"))
	}
	args, _ := json.Marshal(map[string]string{"text": strings.Join(grupuri, ". ")})
	for _, cuDate := range []bool{false, true} {
		var titluri []string
		if cuDate {
			titluri = articole
		}
		p := publicDeTest(t, titluri...)
		r, ok := p.apel(t.Context(), "analizeaza_grafia", args)
		raw, _ := r["structuredContent"].(json.RawMessage)
		var out raportGrafie
		if !ok || json.Unmarshal(raw, &out) != nil {
			t.Fatalf("raport invalid %v", r)
		}
		for _, grup := range grupuri {
			gasit := false
			for _, i := range out.Indicii {
				if i.Fragment != grup {
					continue
				}
				if !cuDate || len(i.Atestari) != 1 || i.Atestari[0].Lema != grup || !slices.Contains(i.Alternative, strings.ReplaceAll(grup, " ", "")) || !slices.Contains(i.Alternative, strings.ReplaceAll(grup, " ", "-")) {
					t.Fatalf("date=%t grup=%q indiciu=%+v", cuDate, grup, i)
				}
				gasit = true
			}
			if gasit != cuDate {
				t.Fatalf("date=%t grup=%q raport=%s", cuDate, grup, raw)
			}
		}
	}
}

func TestGrafie(t *testing.T) {
	p := publicDeTest(t)
	if _, ok := NouPublic(p.reguli, "test").apel(t.Context(), "analizeaza_grafia", nil); ok {
		t.Fatal("expusă fără indexuri")
	}
	for _, tc := range []struct {
		text, termen      string
		prezente, absente []string
	}{
		{strings.Repeat("case ", 41) + "`ș`", "", []string{"RO-TIP-119", "fara_diacritice"}, nil},
		{"casa", "casa", []string{"alternative", "casă"}, nil},
		{strings.Repeat("xyzzy ", 41), "", nil, []string{"RO-TIP-119"}},
		{"case", "case", []string{"casă", "functii", "311", "DEX"}, nil},
		{"casă  case,casă („case”", "", []string{"RO-TIP-068", "nivel", "delimitator", "spații"}, nil},
		{"casă casa casă", "", nil, []string{"grafii"}},
		{"casă casâ casă", "", []string{"grafii", "casâ", "casă"}, nil},
		{"nor test, nor test", "", []string{"nor-test", "grup atestat", `"aparitii":2`}, nil},
		{"cuvânt inventat", "", []string{"cuvânt-inventat", "RO-GRA-082"}, nil},
		{"nor, test", "", nil, []string{"nor-test"}},
		{"zi lumină", "", nil, []string{"zi-lumină"}},
		{"vroiam", "", []string{"variantă", "RO-GRA-067"}, nil},
		{"greșitt greșitt", "", []string{"greșitt", `"aparitii":2`}, nil},
		{"„casă «case»” (case) 3,14 12:05 `cod  cod(` https://exemplu.ro/a,b", "", nil, []string{"indicii", "cod", "RO-TIP"}},
		{strings.Repeat("case,case ", 120) + "greșitt", "", []string{"trunchiat", "greșitt"}, nil},
	} {
		a := map[string]any{"text": tc.text}
		if tc.termen != "" {
			a["atentie"] = []string{tc.termen}
		}
		b, _ := json.Marshal(a)
		r, ok := p.apel(t.Context(), "analizeaza_grafia", b)
		raw, _ := r["structuredContent"].(json.RawMessage)
		if !ok || len(raw) == 0 {
			t.Fatalf("lipsește raportul %v", r)
		}
		for _, s := range tc.prezente {
			if !strings.Contains(string(raw), s) {
				t.Errorf("lipsește %s în %s", s, raw)
			}
		}
		for _, s := range append(tc.absente, "text_corectat", "propunere", "indicii_semantice", "corecturi") {
			if strings.Contains(string(raw), s) {
				t.Errorf("neașteptat %s în %s", s, raw)
			}
		}
		var out struct {
			Indicii []struct {
				Fragment         string
				Inceput, Sfarsit int
			}
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		for _, i := range out.Indicii {
			if i.Fragment == "" || tc.text[i.Inceput:i.Sfarsit] != i.Fragment {
				t.Fatalf("poziție %+v", i)
			}
		}
	}
	for _, args := range []string{`{}`, `{"text":"casă","atentie":null}`, `{"text":"casă","atentie":["asă"]}`, `{"text":"\u0060cod\u0060","atentie":["cod"]}`} {
		if r, _ := p.apel(t.Context(), "analizeaza_grafia", json.RawMessage(args)); r["isError"] != true {
			t.Errorf("%s %v", args, r)
		}
	}
}
