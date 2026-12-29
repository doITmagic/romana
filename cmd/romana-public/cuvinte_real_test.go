package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/doITmagic/romana"
	"github.com/doITmagic/romana/reguli"
)

func TestIndexPublicReal(t *testing.T) {
	d, c := os.Getenv("ROMANA_DEX_PUBLIC_TEST"), os.Getenv("ROMANA_CUVINTE_PUBLIC_TEST")
	if d == "" || c == "" {
		t.Skip("lipsesc indexurile publice")
	}
	col, err := reguli.Incarca(romana.Referinte, romana.DirReferinte)
	if err != nil {
		t.Fatal(err)
	}
	p, inchide, err := deschideMCPPublic(col, d, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(inchide)
	h := Server(Config{Public: p, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	cere := func(t *testing.T, nume, args string) map[string]any {
		t.Helper()
		return structurat(t, rezultat(t, cerere(t, h, "POST", "/mcp", apel(nume, args))))
	}
	t.Run("grafie", func(t *testing.T) {
		for _, tc := range []struct {
			args              string
			prezente, absente []string
		}{
			{`{"text":"Nu apare nici o explicație."}`, []string{"nicio", "RO-GRA-084", "nici o"}, nil},
			{`{"text":"Bună dimineața!"}`, []string{"grup atestat", "bună-dimineața", "pagini_doom3"}, []string{"RO-GRA-082"}},
			{`{"text":"Am luat caietul său sau cartea."}`, nil, []string{"indicii"}},
			{`{"text":"Îmi place casa, iar el își vede de drum și îți scrie."}`, nil, []string{"indicii"}},
			{`{"text":"Doi prim miniștri."}`, []string{"prim-miniștri", "prim-ministru"}, nil},
			{`{"text":"Vine,apoi pleacă."}`, []string{"RO-TIP-068", "sectiuni_doom3"}, nil},
			{`{"text":"A venit din nou.","atentie":["venit"]}`, []string{"venit", "functii"}, nil},
		} {
			r := cere(t, "analizeaza_grafia", tc.args)
			b, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range tc.prezente {
				if !strings.Contains(string(b), k) {
					t.Errorf("lipsește %s în %s", k, b)
				}
			}
			for _, k := range append(tc.absente, "propunere", "text_corectat") {
				if strings.Contains(string(b), k) {
					t.Errorf("neașteptat %s în %s", k, b)
				}
			}
		}
	})
	t.Run("forma", func(t *testing.T) {
		for _, s := range []string{"casă", "aduce", "vrea"} {
			r := cere(t, "cauta_cuvant", `{"cuvant":"`+s+`"}`)
			leme, _ := r["leme"].([]any)
			if len(leme) == 0 {
				t.Errorf("fără rezultate pentru %s", s)
				continue
			}
			if s == "casă" {
				for _, k := range []string{"dex", "doom", "forme", "relatii"} {
					if leme[0].(map[string]any)[k] == nil {
						t.Errorf("lipsește %s", k)
					}
				}
			}
		}
	})
	t.Run("selectiv", func(t *testing.T) {
		r := cere(t, "verifica_text", `{"text":"Am văzut două case și un abac.","atentie":["abac"]}`)
		if len(r) != 1 || r["limite"] == nil {
			t.Error("semnalare nejustificată")
		}
		r = cere(t, "verifica_text", `{"text":"Am pus mâncare pe masă pentru cină.","atentie":["masă"]}`)
		fise, _ := r["fise"].([]any)
		if len(fise) != 1 || fise[0].(map[string]any)["indicii_semantice"] == nil {
			t.Error("lipsesc indiciile pentru omonime")
		}
		r = cere(t, "verifica_text", `{"text":"Eu  merg acasă."}`)
		if r["observatii"] == nil || r["text_corectat"] != nil {
			t.Error("raport incomplet sau redundant")
		}
	})
	t.Run("norme", func(t *testing.T) {
		r := cere(t, "cauta_regula", `{"interogare":"cratima","norme_doom":true}`)
		if n, _ := r["norme_doom"].([]any); len(n) == 0 {
			t.Error("lipsesc normele")
		}
	})
}
