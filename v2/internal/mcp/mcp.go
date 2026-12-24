// Package mcp e marginea serviciului: MCP peste HTTP, fără sesiuni, cu o singură unealtă.
// Textele primite nu se salvează și nu se scriu în jurnal.
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/doITmagic/romana/v2/internal/verifica"
)

const (
	LimitaText    = 20_000 // caractere
	limitaExplica = 20
	limitaCerere  = 1 << 20
	timpVerificat = 10 * time.Second
	numeUnealta   = "verifica_text"

	instructiuni = "Pentru texte în română. Trimiți textul o singură dată și primești toate analizele: cuvinte necunoscute, forme și scrieri " +
		"diferite de DOOM 3, acordul între cuvinte vecine. „curat”: true înseamnă că nu e nimic de semnalat. Folosești „recomandat” unde există. " +
		"„necunoscut” nu înseamnă greșit: cuvântul poate lipsi din dicționar; îl schimbi doar dacă știi sigur forma bună. " +
		"„cu_alte_diacritice” sunt cuvinte care există, dar pot avea alt sens: le folosești numai dacă se potrivesc în frază. " +
		"„apropiate” sunt cuvinte din dicționar care doar seamănă la scriere cu unul necunoscut: sunt ghicite, alegi unul numai dacă are sensul voit. " +
		"Formele de la „corecte_nu_le_schimba” rămân cum sunt. La „alege_dupa_sens” ambele scrieri există: schimbi numai dacă sensul frazei e clar al celeilalte. " +
		"Cu „corecteaza”: true primești și „text_corectat”, textul cu formele sigure deja puse; semnalele rezolvate așa au „aplicat”: true, " +
		"iar pozițiile rămân cele din textul trimis. " +
		"Cu „forme_ale_bazei”: true primești, lângă „apropiate”, și formele acelorași cuvinte de bază, fiecare cu ce formă este; tot ghicite. " +
		"Restul (sensul, celelalte acorduri, punctuația) îl corectezi tu."
)

// protocoale sunt versiunile MCP cunoscute, de la cea mai nouă.
var protocoale = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// Analiza e ce îi trebuie serviciului de la pachetul de verificare.
type Analiza interface {
	Verifica(ctx context.Context, text string, explica []string) (verifica.Raport, error)
}

type Serviciu struct {
	analiza  Analiza
	gazde    []string
	versiune string
	jurnal   *slog.Logger
}

// Nou primește gazdele (host:port) la care răspunde; cererile făcute pe alt nume se refuză.
func Nou(a Analiza, gazde []string, versiune string, jurnal *slog.Logger) *Serviciu {
	return &Serviciu{analiza: a, gazde: gazde, versiune: versiune, jurnal: jurnal}
}

func (s *Serviciu) Rute() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /mcp", s.mcp)
	m.HandleFunc("GET /sanatate", func(w http.ResponseWriter, _ *http.Request) {
		s.scrie(w, http.StatusOK, map[string]string{"stare": "bine", "versiune": s.versiune})
	})
	return s.doarGazdele(m)
}

// doarGazdele: o pagină web deschisă în browser nu are voie să ajungă aici, nici prin alt nume de domeniu.
func (s *Serviciu) doarGazdele(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origine := r.Header.Get("Origin")
		if !slices.Contains(s.gazde, strings.ToLower(r.Host)) || origine != "" && !slices.Contains(s.gazde, strings.TrimPrefix(origine, "http://")) {
			s.scrie(w, http.StatusForbidden, map[string]string{"eroare": "gazdă sau origine nepermisă"})
			return
		}
		h.ServeHTTP(w, r)
	})
}

type cerere struct {
	ID     json.RawMessage `json:"id"`
	Metoda string          `json:"method"`
	Param  json.RawMessage `json:"params"`
}

type eroareRPC struct {
	Cod   int    `json:"code"`
	Mesaj string `json:"message"`
}

type raspuns struct {
	Versiune string          `json:"jsonrpc"`
	ID       json.RawMessage `json:"id"`
	Rezultat any             `json:"result,omitempty"`
	Eroare   *eroareRPC      `json:"error,omitempty"`
}

type continut struct {
	Tip  string `json:"type"`
	Text string `json:"text"`
}

type rezultatUnealta struct {
	Continut   []continut       `json:"content"`
	Structurat *verifica.Raport `json:"structuredContent,omitempty"`
	Eroare     bool             `json:"isError"`
}

// eroareCerere e o greșeală a celui care cheamă; mesajul ei îi ajunge întreg.
type eroareCerere struct{ mesaj string }

func (e *eroareCerere) Error() string { return e.mesaj }

func (s *Serviciu) mcp(w http.ResponseWriter, r *http.Request) {
	corp, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limitaCerere))
	if err != nil {
		s.scrie(w, http.StatusRequestEntityTooLarge, raspuns{Versiune: "2.0", Eroare: &eroareRPC{-32600, "cerere prea mare sau întreruptă"}})
		return
	}
	var c cerere
	if err := json.Unmarshal(corp, &c); err != nil {
		s.scrie(w, http.StatusBadRequest, raspuns{Versiune: "2.0", Eroare: &eroareRPC{-32700, "JSON invalid"}})
		return
	}
	if len(c.ID) == 0 { // notificare
		w.WriteHeader(http.StatusAccepted)
		return
	}
	out := raspuns{Versiune: "2.0", ID: c.ID}
	switch c.Metoda {
	case "initialize":
		out.Rezultat = s.initializeaza(c.Param)
	case "ping":
		out.Rezultat = struct{}{}
	case "tools/list":
		out.Rezultat = map[string]any{"tools": []any{unealta()}}
	case "tools/call":
		out.Rezultat, out.Eroare = s.cheama(r.Context(), c.Param)
	default:
		out.Eroare = &eroareRPC{-32601, "metodă necunoscută"}
	}
	s.scrie(w, http.StatusOK, out)
}

func (s *Serviciu) initializeaza(param json.RawMessage) any {
	var p struct {
		Protocol string `json:"protocolVersion"`
	}
	if err := json.Unmarshal(param, &p); err != nil || !slices.Contains(protocoale, p.Protocol) {
		p.Protocol = protocoale[0]
	}
	return map[string]any{
		"protocolVersion": p.Protocol,
		"capabilities":    map[string]any{"tools": struct{}{}},
		"serverInfo":      map[string]string{"name": "romana", "version": s.versiune},
		"instructions":    instructiuni,
	}
}

func unealta() any {
	return map[string]any{
		"name": numeUnealta,
		"description": "Verifică un text în română, cu toate analizele la un loc: cuvinte necunoscute, forme și scrieri diferite de DOOM 3, " +
			"acordul între cuvinte vecine; dă și definițiile. Pozițiile sunt în caractere Unicode, de la 0.",
		"inputSchema": map[string]any{
			"type": "object", "required": []string{"text"}, "additionalProperties": false,
			"properties": map[string]any{
				"text": map[string]any{"type": "string", "description": fmt.Sprintf("Textul, cel mult %d de caractere. Poate fi Markdown.", LimitaText)},
				"explica": map[string]any{"type": "array", "items": map[string]string{"type": "string"}, "maxItems": limitaExplica,
					"description": "Opțional: cuvinte pentru care vrei definițiile, chiar dacă sunt scrise corect."},
				"corecteaza": map[string]any{"type": "boolean",
					"description": "Opțional: true ca să primești și „text_corectat”, textul cu formele sigure deja puse."},
				"forme_ale_bazei": map[string]any{"type": "boolean",
					"description": "Opțional: true ca să primești, la cuvintele necunoscute, și formele cuvintelor de bază apropiate, fiecare cu ce formă este."},
			},
		},
		"annotations": map[string]bool{"readOnlyHint": true, "openWorldHint": false},
	}
}

func (s *Serviciu) cheama(ctx context.Context, param json.RawMessage) (any, *eroareRPC) {
	var p struct {
		Nume string `json:"name"`
		Arg  struct {
			Text    string   `json:"text"`
			Explica []string `json:"explica"`
			Corect  bool     `json:"corecteaza"`
			Forme   bool     `json:"forme_ale_bazei"`
		} `json:"arguments"`
	}
	if err := json.Unmarshal(param, &p); err != nil {
		return nil, &eroareRPC{-32602, "parametri greșiți: „text” e un șir, „explica” o listă de șiruri, „corecteaza” și „forme_ale_bazei” sunt true sau false"}
	}
	if p.Nume != numeUnealta {
		return nil, &eroareRPC{-32602, "unealtă necunoscută; există doar " + numeUnealta}
	}
	t0 := time.Now()
	r, err := s.verifica(ctx, p.Arg.Text, p.Arg.Explica)
	var gresita *eroareCerere
	if errors.As(err, &gresita) {
		return rezultatUnealta{Continut: []continut{{"text", gresita.mesaj}}, Eroare: true}, nil
	}
	if err != nil {
		s.jurnal.Error("verificare nereușită", "eroare", err)
		return rezultatUnealta{Continut: []continut{{"text", "Verificarea nu a reușit; textul NU a fost verificat."}}, Eroare: true}, nil
	}
	if !p.Arg.Corect { // textul corectat se dă numai la cerere
		r.Corectat = ""
	}
	for i := range r.Semnale {
		if !p.Arg.Corect {
			r.Semnale[i].Aplicat = false
		}
		if !p.Arg.Forme { // la fel și formele cuvintelor de bază
			r.Semnale[i].FormeBaza = nil
		}
	}
	text, err := codat(r)
	if err != nil {
		s.jurnal.Error("raport necodat", "eroare", err)
		return nil, &eroareRPC{-32603, "eroare internă"}
	}
	s.jurnal.Info("verificare", "caractere", utf8.RuneCountInString(p.Arg.Text), "semnale", len(r.Semnale), "ms", time.Since(t0).Milliseconds())
	return rezultatUnealta{Continut: []continut{{"text", string(text)}}, Structurat: &r}, nil
}

func (s *Serviciu) verifica(ctx context.Context, text string, explica []string) (verifica.Raport, error) {
	if strings.TrimSpace(text) == "" {
		return verifica.Raport{}, &eroareCerere{"Lipsește „text”."}
	}
	if n := utf8.RuneCountInString(text); n > LimitaText {
		return verifica.Raport{}, &eroareCerere{fmt.Sprintf("Textul are %d de caractere; limita e %d.", n, LimitaText)}
	}
	if len(explica) > limitaExplica {
		return verifica.Raport{}, &eroareCerere{fmt.Sprintf("„explica” are %d de cuvinte; limita e %d.", len(explica), limitaExplica)}
	}
	ctx, gata := context.WithTimeout(ctx, timpVerificat)
	defer gata()
	return s.analiza.Verifica(ctx, text, explica)
}

func codat(v any) ([]byte, error) {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return []byte(strings.TrimSpace(b.String())), nil
}

func (s *Serviciu) scrie(w http.ResponseWriter, cod int, v any) {
	corp, err := codat(v)
	if err != nil {
		s.jurnal.Error("răspuns necodat", "eroare", err)
		http.Error(w, "eroare internă", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(cod)
	if _, err := w.Write(corp); err != nil {
		s.jurnal.Debug("răspuns netrimis", "eroare", err)
	}
}
