package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/doITmagic/romana/v2/internal/verifica"
)

type analizaDeProba struct {
	err      error
	corectat bool
}

func (a analizaDeProba) Verifica(_ context.Context, text string, _ []string) (verifica.Raport, error) {
	if a.corectat {
		return verifica.Raport{Semnale: []verifica.Semnal{{Gasit: "un rudă", Aplicat: true,
			FormeBaza: []verifica.FormeBaza{{Baza: "rudă"}}}}, Corectat: "o rudă"}, a.err
	}
	return verifica.Raport{Curat: true, Semnale: []verifica.Semnal{}}, a.err
}

// Textul corectat se dă numai celui care îl cere.
func TestTextCorectatLaCerere(t *testing.T) {
	cuArg := func(cere bool) string {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
			"params": map[string]any{"name": numeUnealta, "arguments": map[string]any{"text": "un rudă", "corecteaza": cere}}})
		return string(b)
	}
	for _, c := range []struct {
		corp string
		are  bool
	}{{apel("un rudă"), false}, {cuArg(false), false}, {cuArg(true), true}} {
		w, _ := cere(t, analizaDeProba{corectat: true}, "POST", "/mcp", c.corp, nil)
		corp := w.Body.String()
		if are := strings.Contains(corp, `"text_corectat":"o rudă"`) && strings.Contains(corp, `"aplicat":true`); are != c.are {
			t.Errorf("text corectat prezent: %v, voiam %v; corp %.300s", are, c.are, corp)
		}
		if !c.are && (strings.Contains(corp, "text_corectat") || strings.Contains(corp, "aplicat")) {
			t.Errorf("textul corectat a ieșit fără să fie cerut: %.300s", corp)
		}
	}
}

// Formele cuvintelor de bază se dau numai celui care le cere.
func TestFormeAleBazeiLaCerere(t *testing.T) {
	cuArg := func(cere bool) string {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
			"params": map[string]any{"name": numeUnealta, "arguments": map[string]any{"text": "un rudă", "forme_ale_bazei": cere}}})
		return string(b)
	}
	for _, c := range []struct {
		corp string
		are  bool
	}{{apel("un rudă"), false}, {cuArg(false), false}, {cuArg(true), true}} {
		w, _ := cere(t, analizaDeProba{corectat: true}, "POST", "/mcp", c.corp, nil)
		if are := strings.Contains(w.Body.String(), "forme_ale_bazei"); are != c.are {
			t.Errorf("formele bazei prezente: %v, voiam %v; corp %.300s", are, c.are, w.Body.String())
		}
	}
}

func cere(t *testing.T, a Analiza, metoda, cale, corp string, schimba func(*http.Request)) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var jurnal bytes.Buffer
	s := Nou(a, []string{"127.0.0.1:18751"}, "test", slog.New(slog.NewTextHandler(&jurnal, nil)))
	r := httptest.NewRequest(metoda, cale, strings.NewReader(corp))
	r.Host = "127.0.0.1:18751"
	if schimba != nil {
		schimba(r)
	}
	w := httptest.NewRecorder()
	s.Rute().ServeHTTP(w, r)
	return w, jurnal.String()
}

func apel(text string) string {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": numeUnealta, "arguments": map[string]any{"text": text}}})
	return string(b)
}

func TestMCP(t *testing.T) {
	for _, c := range []struct {
		nume, corp string
		a          analizaDeProba
		cod        int
		contine    string
	}{
		{"inițializare", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`, analizaDeProba{}, 200, `"protocolVersion":"2025-03-26"`},
		{"protocol necunoscut", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"1999"}}`, analizaDeProba{}, 200, `"protocolVersion":"2025-06-18"`},
		{"notificare", `{"jsonrpc":"2.0","method":"notifications/initialized"}`, analizaDeProba{}, 202, ""},
		{"lista", `{"jsonrpc":"2.0","id":"a","method":"tools/list"}`, analizaDeProba{}, 200, `"id":"a"`},
		{"text curat", apel("Un text bun."), analizaDeProba{}, 200, `"structuredContent":{"curat":true,"semnale":[]}`},
		{"fără text", apel("  "), analizaDeProba{}, 200, `Lipsește „text”."}],"isError":true`},
		{"la limită", apel(strings.Repeat("ă", LimitaText)), analizaDeProba{}, 200, `"isError":false`},
		{"prea lung", apel(strings.Repeat("ă", LimitaText+1)), analizaDeProba{}, 200, `limita e 20000`},
		{"baza stricată", apel("text"), analizaDeProba{err: errors.New("secret")}, 200, `NU a fost verificat`},
		{"altă unealtă", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"alta"}}`, analizaDeProba{}, 200, `"code":-32602`},
		{"tip greșit", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"verifica_text","arguments":{"text":5}}}`, analizaDeProba{}, 200, `"code":-32602`},
		{"metodă necunoscută", `{"jsonrpc":"2.0","id":1,"method":"x"}`, analizaDeProba{}, 200, `"code":-32601`},
		{"JSON stricat", `{`, analizaDeProba{}, 400, `"code":-32700`},
		{"cerere uriașă", strings.Repeat("x", limitaCerere+1), analizaDeProba{}, 413, `"error"`},
	} {
		t.Run(c.nume, func(t *testing.T) {
			w, _ := cere(t, c.a, "POST", "/mcp", c.corp, nil)
			if w.Code != c.cod || !strings.Contains(w.Body.String(), c.contine) {
				t.Errorf("cod %d, corp %.300s", w.Code, w.Body)
			}
			if strings.Contains(w.Body.String(), "secret") {
				t.Error("eroarea internă a ieșit în afară")
			}
		})
	}
}

func TestDoarGazdele(t *testing.T) {
	for _, c := range []struct {
		nume    string
		schimba func(*http.Request)
		cod     int
	}{
		{"fără origine", nil, 200},
		{"aceeași origine", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:18751") }, 200},
		{"pagină străină", func(r *http.Request) { r.Header.Set("Origin", "http://exemplu.ro") }, 403},
		{"alt nume", func(r *http.Request) { r.Host = "exemplu.ro:18751" }, 403},
	} {
		t.Run(c.nume, func(t *testing.T) {
			if w, _ := cere(t, analizaDeProba{}, "POST", "/mcp", apel("text"), c.schimba); w.Code != c.cod {
				t.Errorf("cod %d", w.Code)
			}
		})
	}
	if w, _ := cere(t, analizaDeProba{}, "GET", "/mcp", "", nil); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /mcp: %d", w.Code)
	}
}

func TestJurnalulNuAreText(t *testing.T) {
	for _, a := range []analizaDeProba{{}, {err: errors.New("baza")}} {
		_, jurnal := cere(t, a, "POST", "/mcp", apel("Fraza utilizatorului"), nil)
		if jurnal == "" || strings.Contains(jurnal, "Fraza") {
			t.Errorf("jurnal: %q", jurnal)
		}
	}
}
