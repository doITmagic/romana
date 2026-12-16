package main

import (
	"github.com/doITmagic/romana/mcp"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFeedbackHTTP(t *testing.T) {
	cale := filepath.Join(t.TempDir(), "feedback.jsonl")
	fn, err := deschideFeedback(cale)
	if err != nil {
		t.Fatal(err)
	}
	stat := &umami{coada: make(chan eveniment, 5)}
	h := Server(Config{Public: mcp.NouPublic(nil, "test").CuFeedback(fn), Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Stat: stat})
	const ip = "203.0.113.1"
	for _, tc := range []struct {
		args    string
		respins bool
	}{
		{`{"unealta":"server","parere":"neclar"}`, false},
		{`{"unealta":"server","parere":"secret"}`, true},
	} {
		r := rezultat(t, cerere(t, h, "POST", "/mcp", apel("trimite_feedback", tc.args), "X-Forwarded-For", ip))
		if r["isError"] != tc.respins {
			t.Fatal("rezultat feedback", r)
		}
	}
	b, err := os.ReadFile(cale)
	if err != nil || strings.Count(string(b), "\n") != 1 || strings.Contains(string(b), ip) || strings.Contains(string(b), "secret") || !strings.Contains(string(b), "neclar") || len(stat.coada) != 0 {
		t.Fatal("feedback invalid sau trimis la statistici", err)
	}
	for _, ruta := range []string{"/feedback.jsonl", "/feedback"} {
		if w := cerere(t, h, "GET", ruta, ""); w.Code == 200 {
			t.Error("fișier accesibil public")
		}
	}
	if e, ok := evenimentDin([]byte(apel("cauta_dex", `{"cuvant":"secret"}`)), []byte(`{"result":{}}`), "agent", ip); !ok || e.Nume != "cauta_dex" || e.Interogare != "" {
		t.Error("lipsește contorul DEX fără interogare")
	}
}
