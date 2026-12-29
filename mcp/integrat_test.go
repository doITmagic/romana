package mcp

import (
	"encoding/json"
	"github.com/doITmagic/romana"
	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/dex/dextest"
	"github.com/doITmagic/romana/reguli"
	"path/filepath"
	"strings"
	"testing"
)

func publicDeTest(t *testing.T, supliment ...string) *Public {
	t.Helper()
	dir := t.TempDir()
	src, pub, c := filepath.Join(dir, "src"), filepath.Join(dir, "pub"), filepath.Join(dir, "cuv")
	ctx := t.Context()
	if _, err := dex.Importa(ctx, strings.NewReader(dextest.Export()), src); err != nil {
		t.Fatal(err)
	}
	if _, err := dex.ExportaPublic(ctx, src, pub); err != nil {
		t.Fatal(err)
	}
	if err := dex.ExportaCuvinte(ctx, src, c, func(emit func(dex.ArticolDOOM) error) error {
		for _, titlu := range append([]string{"nor test", "nor-test", "cuvânt-inventat"}, supliment...) {
			if err := emit(dex.ArticolDOOM{Titlu: titlu, Text: "Compus inventat", Pagina: 399}); err != nil {
				return err
			}
		}
		return emit(dex.ArticolDOOM{Titlu: "casă", Text: "Articol de test", Pagina: 311})
	}); err != nil {
		t.Fatal(err)
	}
	d, err := dex.DeschidePublic(pub)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	cuv, err := dex.DeschideCuvintePublic(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cuv.Close() })
	col, err := reguli.Incarca(romana.Referinte, romana.DirReferinte)
	if err != nil {
		t.Fatal(err)
	}
	return NouPublicCuCuvinte(col, "test", d, cuv)
}

func TestIntegratSelectiv(t *testing.T) {
	ctx := t.Context()
	p := publicDeTest(t)
	for _, tc := range []struct {
		cerere          string
		eroare          bool
		prezent, absent string
	}{
		{`{"text":"casă case."}`, false, "limite", "fise"},
		{`{"text":"casă case.","atentie":["case"]}`, false, "limite", "fise"},
		{`{"text":"casă greșitt."}`, false, "greșitt", "text_corectat"},
		{`{"text":"casă  case."}`, false, "observatii", "text_corectat"},
		{`{"text":"casă","atentie":["altceva"]}`, true, "", ""},
		{`{"text":"casă","atentie":["asă"]}`, true, "", ""},
		{`{"text":"casă","atentie":null}`, true, "", ""},
	} {
		r := p.verificaIntegrat(ctx, json.RawMessage(tc.cerere))
		raw, _ := r["structuredContent"].(json.RawMessage)
		b := string(raw)
		if r["isError"] != tc.eroare || !strings.Contains(b, tc.prezent) || tc.absent != "" && strings.Contains(b, tc.absent) {
			t.Fatalf("%s: %+v", tc.cerere, r)
		}
	}
}
