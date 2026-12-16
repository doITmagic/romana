package main

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/doITmagic/romana"
	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/reguli"
)

// TestDictionarPublicReal folosește doar exportul filtrat, fără baza locală.
func TestDictionarPublicReal(t *testing.T) {
	cale := os.Getenv("ROMANA_DEX_PUBLIC_TEST")
	if cale == "" {
		t.Skip("lipsește calea exportului filtrat de test")
	}
	col, err := reguli.Incarca(romana.Referinte, romana.DirReferinte)
	if err != nil {
		t.Fatal(err)
	}
	public, inchide, err := deschideMCPPublic(col, cale, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(inchide)
	h := Server(Config{Public: public, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	r := structurat(t, rezultat(t, cerere(t, h, "POST", "/mcp", apel("cauta_dex", `{"cuvant":"casa"}`))))
	definitii, _ := r["definitii"].([]any)
	if len(definitii) == 0 || len(definitii) > 10 || r["atribuire"] == nil || r["licenta"] == nil {
		t.Fatalf("răspuns incomplet, %d definiții", len(definitii))
	}
	gasit := false
	for _, v := range definitii {
		df := v.(map[string]any)
		if df["sursa"] != "DEX '96" && df["sursa"] != "DEX '98" {
			t.Fatal("sursă neașteptată")
		}
		if df["titlu"] == "casă" && df["text"] != "" {
			gasit = true
		}
	}
	if !gasit {
		t.Fatal("căutarea fără diacritice nu a găsit titlul cu diacritice")
	}
	r = structurat(t, rezultat(t, cerere(t, h, "POST", "/mcp", apel("cauta_dex", `{"cuvant":"cladire locuinta","in_definitii":true}`))))
	definitii, _ = r["definitii"].([]any)
	if len(definitii) == 0 || len(definitii) > 10 || r["atribuire"] == nil {
		t.Fatalf("căutare în definiții: răspuns incomplet, %d definiții", len(definitii))
	}
	for _, v := range definitii {
		df := v.(map[string]any)
		text, _ := df["text"].(string)
		cheie := dex.Cheie(text)
		if !strings.Contains(cheie, "cladire") || !strings.Contains(cheie, "locuinta") {
			t.Errorf("definiția pentru %q nu conține ambii termeni căutați", df["titlu"])
		}
		if df["sursa"] != "DEX '96" && df["sursa"] != "DEX '98" {
			t.Error("căutare în definiții: sursă neașteptată")
		}
	}
}
