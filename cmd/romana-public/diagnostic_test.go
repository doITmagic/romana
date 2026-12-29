package main

import "testing"

func TestDiagnosticLexical(t *testing.T) {
	for _, tc := range []struct{ nume, args, raspuns, stare, cuvant string }{
		{"cauta_dex", `{"cuvant":"casă"}`, `{"result":{"structuredContent":{"definitii":[{"titlu":"casă"}]}}}`, "ok", "casă"},
		{"cauta_cuvant", `{"cuvant":"casă"}`, `{"result":{"structuredContent":{"leme":[{"forma":"casă"}]}}}`, "ok", "casă"},
		{"cauta_dex", `{"cuvant":"casă","in_definitii":true}`, `{"result":{"structuredContent":{"definitii":[{"titlu":"casă"}]}}}`, "ok", ""},
		{"cauta_cuvant", `{"cuvant":"nume privat"}`, `{"result":{"structuredContent":{"leme":[{"forma":"nume privat"}]}}}`, "ok", ""},
		{"cauta_dex", `{"cuvant":"abcdef"}`, `{"result":{"structuredContent":{"definitii":[]}}}`, "fara_rezultate", ""},
		{"verifica_text", `{"text":"casă"}`, `{"result":{"structuredContent":{"limite":"test"}}}`, "ok", ""},
		{"analizeaza_grafia", `{"text":"casă"}`, `{"result":{"structuredContent":{"cuvinte":1,"reguli":{"RO-TIP-068":{"titlu":"test"}},"limite":"test"}}}`, "ok", ""},
		{"analizeaza_grafia", `{}`, `{"result":{"isError":true}}`, "eroare", ""},
		{"verifica_text", `{}`, `{"result":{"isError":true}}`, "eroare", ""},
		{"cauta_regula", `{}`, `{"error":{"code":-32602}}`, "eroare", ""},
		{"cauta_dex", `{"cuvant":[]}`, `{"result":{"isError":true}}`, "eroare", ""},
	} {
		e, ok := evenimentDin([]byte(apel(tc.nume, tc.args)), []byte(tc.raspuns), "test", "")
		d := e.date()
		if !ok || d["stare"] != tc.stare || tc.cuvant == "" && d["cuvant"] != nil || tc.cuvant != "" && d["cuvant"] != tc.cuvant {
			t.Errorf("%s %v", tc.nume, d)
		}
	}
}
