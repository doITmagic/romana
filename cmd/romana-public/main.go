// Comanda romana-public e serverul MCP public al proiectului, pe HTTP
// (transportul Streamable HTTP din MCP 2025-06-18), la mcp.doitmagic.ro.
//
// Include verifica_greseli și cauta_regula. Cu o bază publică configurată,
// include și cauta_dex, pentru definițiile redistribuibile din DEX ’96 și ’98.
// Cu baza publică de cuvinte, include cauta_cuvant pentru căutarea combinată.
//
// Serverul stă în spatele nginx-proxy, care face HTTPS și HTTP/2; aici vine
// HTTP/1.1 simplu, din rețeaua Docker. Nu scrie nicio linie de jurnal despre
// cereri: textele primite se procesează în memorie și nu se păstrează.
//
// Configurare, din variabile de mediu:
//
//	ADRESA                  adresa de ascultare (implicit :8080)
//	OPENAI_APPS_CHALLENGE   jetonul de verificare a domeniului pentru OpenAI
//	ROMANA_DEX_PUBLIC      calea bazei create cu romana export-public (opțional)
//	ROMANA_CUVINTE_PUBLIC  calea bazei publice de cuvinte (opțional, cere ROMANA_DEX_PUBLIC)
//	ACCES                   gol: oricine, cu limite; „chatgpt”: doar adresele
//	                        din lista oficială a OpenAI pentru ChatGPT
//	UMAMI_URL, UMAMI_SITE   statisticile de folosire (vezi umami.go); fără ele,
//	                        nu se trimite nimic
package main

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/doITmagic/romana"
	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/mcp"
	"github.com/doITmagic/romana/reguli"
)

// pagina e pagina de start (HTML, doar CSS inline), încorporată în binar.
//
//go:embed pagina.html
var paginaHTML string

var modelPagina = template.Must(template.New("pagina").Parse(paginaHTML))

// sigla e sigla DO IT MAGIC din antetul site-ului doitmagic.ro (368 × 84).
//
//go:embed doitmagic.webp
var sigla []byte

// cspPagina e politica paginii de start: stil inline și imagini de pe același
// domeniu, nimic altceva. Celelalte rute păstrează politica strictă.
const cspPagina = "default-src 'none'; style-src 'unsafe-inline'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// textSimplu: pagina de start pentru clienții care cer text simplu sau JSON
// (agenți, curl): aceleași informații ca pagina HTML, în română și în engleză.
const textSimplu = `romana: server MCP pentru texte în limba română / MCP server for Romanian text
Adresa MCP / MCP address: https://mcp.doitmagic.ro/mcp (Streamable HTTP, POST, fără autentificare / no authentication)

Unelte:
- verifica_greseli: greșelile sigure, cele care nu depind de context (ș și ț cu sedilă, grafia veche cu „î” și „sînt”, „vroiam”, spațiile dinaintea punctuației și spațiile duble). Întoarce text_corectat, adică textul cu toate aceste greșeli corectate, și lista lor, fiecare cu linia, contextul, propunerea, regula și sursa.
- cauta_regula: cele 854 de reguli ale skillului romana, după ID (RO-TIP-027) sau după cuvinte, cu nivelul, exemplele și sursa.
%sLimite: cel mult 200.000 de caractere pe apel (un text mai lung se trimite pe bucăți); cel mult 200 de greșeli descrise pe răspuns, dar text_corectat le cuprinde pe toate; interogarea are cel mult 200 de caractere și primește cel mult 10 reguli; de la aceeași adresă IP, cel mult 2.000 de apeluri și 600 de reguli diferite pe zi (UTC) și 10 cereri pe secundă.

Tools:
- verifica_greseli: the errors that do not depend on context (ș and ț with a cedilla, the old spelling with „î” and „sînt”, „vroiam”, spaces before punctuation and double spaces). Returns text_corectat, the text with all these errors corrected, and a list of them, each with its line, context, fix, rule and source.
- cauta_regula: the 854 rules of the romana skill, by ID (RO-TIP-027) or by words, with level, examples and source.
%sLimits: at most 200,000 characters per call (send a longer text in parts); at most 200 itemized errors per response, while text_corectat includes all of them; a query has at most 200 characters and gets at most 10 rules; from the same IP address, at most 2,000 calls and 600 distinct rules per day (UTC) and 10 requests per second.

Un proiect DO IT MAGIC SOFTWARE / A project by DO IT MAGIC SOFTWARE: https://doitmagic.ro/
Cod sursă / Source code: https://github.com/doITmagic/romana
`

// securityTxt e /.well-known/security.txt (RFC 9116). Expires se
// împrospătează o dată pe an (TestSecurityTxtExpira pică cu 30 de zile înainte
// de dată, ca să nu expire pe tăcute). Nu are rând Policy: repo-ul nu are SECURITY.md.
const securityTxt = "Contact: mailto:razvan@doitmagic.ro\n" +
	"Expires: 2027-10-23T00:00:00Z\n" +
	"Preferred-Languages: ro, en\n" +
	"Canonical: https://mcp.doitmagic.ro/.well-known/security.txt\n"

// versiune se setează la build: -ldflags "-X main.versiune=v0.3.0".
var versiune = "dev"

// Limitele serverului.
const (
	maxCorp        = 1 << 20 // 1 MiB: 200.000 de caractere în UTF-8, plus JSON
	maxSimultane   = 8       // cereri MCP procesate în același timp (0,5 procesor, 128 MB)
	timpCerere     = 10 * time.Second
	ratePeIP       = 10 // cereri pe secundă de la aceeași adresă (OpenAI vine de la puține adrese)
	rafalaPeIP     = 50
	maxAntetCereri = 16 << 10
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	col, err := reguli.Incarca(romana.Referinte, romana.DirReferinte)
	if err != nil {
		log.Error("regulile nu se pot citi", "eroare", err)
		os.Exit(1)
	}
	public, inchide, err := deschideMCPPublic(col, os.Getenv("ROMANA_DEX_PUBLIC"), os.Getenv("ROMANA_CUVINTE_PUBLIC"))
	if err != nil {
		log.Error("baza publică nu se poate deschide", "eroare", err)
		os.Exit(1)
	}
	defer inchide()
	if cale := os.Getenv("ROMANA_FEEDBACK"); cale != "" {
		salveaza, err := deschideFeedback(cale)
		if err != nil {
			log.Warn("feedback indisponibil", "eroare", err)
		} else {
			public = public.CuFeedback(salveaza)
		}
	}
	adresa := os.Getenv("ADRESA")
	if adresa == "" {
		adresa = ":8080"
	}
	var stat *umami
	if url, site := os.Getenv("UMAMI_URL"), os.Getenv("UMAMI_SITE"); url != "" && site != "" {
		stat = nouUmami(ctx, url, site, log)
	}
	// adresele ChatGPT: scutite de cota zilnică și, cu ACCES=chatgpt, singurele primite
	chatgpt := &listaIP{}
	acces := os.Getenv("ACCES")
	if acces != "" && acces != "chatgpt" {
		log.Error("ACCES necunoscut (gol sau „chatgpt”)", "acces", acces)
		os.Exit(1)
	}
	if err := chatgpt.citeste(ctx, URLChatGPT); err != nil {
		if acces == "chatgpt" {
			log.Error("lista de adrese ChatGPT nu se poate citi", "eroare", err)
			os.Exit(1)
		}
		log.Warn("lista de adrese ChatGPT nu se poate citi; deocamdată nicio adresă nu e scutită de cotă", "eroare", err)
	}
	go chatgpt.reimprospateaza(ctx, URLChatGPT, log)

	e := Server(Config{
		Public:  public,
		Jeton:   strings.TrimSpace(os.Getenv("OPENAI_APPS_CHALLENGE")),
		Log:     log,
		Stat:    stat,
		Cota:    nouaCota(),
		Scutite: chatgpt,
	})
	if acces == "chatgpt" {
		e.Use(doarChatGPT(chatgpt))
	}

	log.Info("romana-public pornește", "adresa", adresa, "versiune", versiune, "reguli", col.Numar())
	sc := echo.StartConfig{
		Address:         adresa,
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: 10 * time.Second,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = 5 * time.Second
			s.ReadTimeout = 15 * time.Second
			s.WriteTimeout = 20 * time.Second
			s.IdleTimeout = 60 * time.Second
			s.MaxHeaderBytes = maxAntetCereri
			return nil
		},
	}
	if err := sc.Start(ctx, e); err != nil && err != http.ErrServerClosed {
		log.Error("serverul s-a oprit", "eroare", err)
		os.Exit(1)
	}
}

func deschideMCPPublic(col *reguli.Colectie, caleDEX, caleCuvinte string) (*mcp.Public, func(), error) {
	if caleDEX == "" {
		if caleCuvinte != "" {
			return nil, nil, fmt.Errorf("ROMANA_CUVINTE_PUBLIC cere ROMANA_DEX_PUBLIC")
		}
		return mcp.NouPublic(col, versiune), func() {}, nil
	}
	d, err := dex.DeschidePublic(caleDEX)
	if err != nil {
		return nil, nil, fmt.Errorf("ROMANA_DEX_PUBLIC: %w", err)
	}
	if caleCuvinte == "" {
		return mcp.NouPublicCuDictionar(col, versiune, d), func() { _ = d.Close() }, nil
	}
	c, err := dex.DeschideCuvintePublic(caleCuvinte)
	if err != nil {
		_ = d.Close()
		return nil, nil, fmt.Errorf("ROMANA_CUVINTE_PUBLIC: %w", err)
	}
	return mcp.NouPublicCuCuvinte(col, versiune, d, c), func() {
		_ = c.Close()
		_ = d.Close()
	}, nil
}

// Config e ce primește Server; Stat, Cota și Scutite pot lipsi (nil).
type Config struct {
	Public  *mcp.Public
	Jeton   string // OPENAI_APPS_CHALLENGE
	Log     *slog.Logger
	Stat    *umami
	Cota    *cota
	Scutite *listaIP // adrese fără cotă zilnică
}

// Server construiește aplicația Echo: rutele și protecțiile.
func Server(cfg Config) *echo.Echo {
	jeton, log := cfg.Jeton, cfg.Log
	var pagina bytes.Buffer
	if err := modelPagina.Execute(&pagina, cfg.Public); err != nil {
		panic(err)
	}
	var dexRO, dexEN string
	if cfg.Public.AreDictionar() {
		dexRO = "- cauta_dex: caută o formă de bază sau o expresie. Pentru o temă, scrie termenii în \"cuvant\" și setează \"in_definitii\" la true. Găsește definițiile care conțin toți termenii și le ordonează după relevanță. Acceptă termeni cu sau fără diacritice, cel mult 200 de caractere. Întoarce cel mult 10 definiții din DEX ’96 și ’98 cu ediția și atribuirea către dexonline.\n"
		dexEN = "- cauta_dex: looks up a headword or expression. To search for a topic, put the terms in \"cuvant\" and set \"in_definitii\" to true. Finds definitions containing all terms and ranks them by relevance. Accepts up to 200 characters with or without diacritics. Returns up to 10 definitions from DEX ’96 and ’98 with the edition and dexonline attribution.\n"
	}
	if cfg.Public.AreCuvinte() {
		dexRO += "- cauta_cuvant: caută un cuvânt sau o expresie de cel mult 100 de caractere. Întoarce leme cu definiții DEX, articole individuale DOOM 3, forme flexionare și relații lexicale, după disponibilitate. Poți selecta ce primești prin \"sectiuni\" (dex, doom, forme, relatii).\n"
		dexRO += "  La cauta_regula, \"norme_doom\": true adaugă normele introductive din DOOM 3 care se potrivesc interogării.\n"
		dexRO += "- analizeaza_grafia: Oferă indicii de ortografie și tipografie cu poziții și surse. Agentul decide în context. Acceptă cel mult 20.000 de caractere și până la cinci termeni în câmpul „atentie”.\n"
		dexRO += "- verifica_text: semnalează greșelile sigure, cuvintele necunoscute și cazurile discutabile sau cu variante. Poți marca până la 5 cuvinte sau expresii din text prin \"atentie\", pentru care primești o fișă când există indicii sau alternative. Textul are cel mult 20.000 de caractere.\n"
		dexEN += "- cauta_cuvant: looks up one word or expression up to 100 characters long. Returns lemmas with DEX definitions, individual DOOM 3 entries, inflected forms and lexical relations when available. Use \"sectiuni\" to choose what to include (dex, doom, forme, relatii).\n"
		dexEN += "  In cauta_regula, \"norme_doom\": true adds matching introductory rules from DOOM 3.\n"
		dexEN += "- analizeaza_grafia: Returns spelling and typography evidence with positions and sources for the agent to assess in context. Accepts up to 20,000 characters and five optional terms in the atentie field.\n"
		dexEN += "- verifica_text: flags context-independent errors, unknown words, and cases with uncertainty or variants. Use \"atentie\" to mark up to 5 words or expressions from the text. The tool returns a brief reference entry when it finds relevant evidence or alternatives. Accepts texts up to 20,000 characters.\n"
	}
	if cfg.Public.AreFeedback() {
		dexRO += "- trimite_feedback permite agentului să evalueze o unealtă printr-o opțiune prestabilită. Se salvează data, unealta, opțiunea și, facultativ, un cuvânt confirmat în DEX.\n"
		dexEN += "- trimite_feedback lets agents rate a tool using a preset option. The record includes the time, tool, option and an optional DEX headword.\n"
	}
	text := fmt.Sprintf(textSimplu, dexRO, dexEN)
	e := echo.New()
	e.Logger = log
	// nginx-proxy e în aceeași rețea Docker (adresă privată): adresa reală a
	// clientului vine din X-Forwarded-For, iar adresele private sunt de încredere.
	e.IPExtractor = echo.ExtractIPFromXFFHeader(echo.TrustPrivateNet(true), echo.TrustLoopback(true))

	e.Use(middleware.Recover())
	e.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		XSSProtection:         "0",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		ContentSecurityPolicy: "default-src 'none'; frame-ancestors 'none'",
		ReferrerPolicy:        "no-referrer",
	}))
	e.Use(middleware.BodyLimit(maxCorp))
	e.Use(middleware.ContextTimeout(timpCerere))
	limitator, err := middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
			Rate: ratePeIP, Burst: rafalaPeIP, ExpiresIn: 3 * time.Minute,
		}),
		IdentifierExtractor: func(c *echo.Context) (string, error) { return c.RealIP(), nil },
		DenyHandler: func(c *echo.Context, _ string, _ error) error {
			c.Response().Header().Set("Retry-After", "1")
			return c.String(http.StatusTooManyRequests, "prea multe cereri; încearcă din nou peste o secundă\n")
		},
	}.ToMiddleware()
	if err != nil {
		panic(err)
	}
	e.Use(limitator)

	ocupat := make(chan struct{}, maxSimultane)
	e.POST("/mcp", func(c *echo.Context) error {
		select {
		case ocupat <- struct{}{}:
			defer func() { <-ocupat }()
		default:
			c.Response().Header().Set("Retry-After", "1")
			return c.String(http.StatusServiceUnavailable, "serverul e ocupat; încearcă din nou peste o secundă\n")
		}
		return postMCP(c, cfg)
	})
	nepermis := func(c *echo.Context) error {
		c.Response().Header().Set("Allow", http.MethodPost)
		return c.String(http.StatusMethodNotAllowed, "serverul nu deschide fluxuri SSE; trimite mesajele cu POST\n")
	}
	e.GET("/mcp", nepermis)
	e.DELETE("/mcp", nepermis)

	sanatate := func(c *echo.Context) error { return c.String(http.StatusOK, "ok\n") }
	e.GET("/healthz", sanatate)
	e.HEAD("/healthz", sanatate)
	e.GET("/.well-known/openai-apps-challenge", func(c *echo.Context) error {
		if jeton == "" {
			return echo.ErrNotFound
		}
		return c.String(http.StatusOK, jeton)
	})
	radacina := func(c *echo.Context) error {
		c.Response().Header().Add("Vary", "Accept")
		// clienții care cer text simplu sau JSON primesc textul scurt, nu HTML
		if acc := strings.ToLower(c.Request().Header.Get("Accept")); !strings.Contains(acc, "text/html") &&
			(strings.Contains(acc, "text/plain") || strings.Contains(acc, "application/json")) {
			return c.String(http.StatusOK, text)
		}
		h := c.Response().Header()
		h.Set("Content-Security-Policy", cspPagina)
		h.Set("Cache-Control", "public, max-age=300")
		return c.Blob(http.StatusOK, "text/html; charset=utf-8", pagina.Bytes())
	}
	e.GET("/", radacina)
	e.HEAD("/", radacina)

	iconita := func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "public, max-age=86400")
		return c.Blob(http.StatusOK, "image/png", romana.Iconita)
	}
	for _, cale := range []string{"/icon.png", "/favicon.ico"} {
		e.GET(cale, iconita)
		e.HEAD(cale, iconita)
	}
	siglaWebp := func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "public, max-age=86400")
		return c.Blob(http.StatusOK, "image/webp", sigla)
	}
	e.GET("/doitmagic.webp", siglaWebp)
	e.HEAD("/doitmagic.webp", siglaWebp)
	security := func(c *echo.Context) error {
		c.Response().Header().Set("Cache-Control", "public, max-age=86400")
		return c.String(http.StatusOK, securityTxt)
	}
	e.GET("/.well-known/security.txt", security)
	e.HEAD("/.well-known/security.txt", security)
	return e
}

// postMCP: un mesaj JSON-RPC pe cerere. Răspunsul e JSON; o notificare
// primește 202 fără corp. Serverul nu ține sesiuni.
func postMCP(c *echo.Context, cfg Config) error {
	r := c.Request()
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(ct), "application/json") {
		return c.String(http.StatusUnsupportedMediaType, "corpul trebuie să fie JSON (Content-Type: application/json)\n")
	}
	corp, err := io.ReadAll(r.Body)
	if err != nil {
		return c.String(http.StatusRequestEntityTooLarge, fmt.Sprintf("corpul e prea mare (cel mult %d octeți)\n", maxCorp))
	}
	ip := c.RealIP()
	unealta := uneltaDin(corp)
	cuCota := cfg.Cota != nil && unealta != "" && (cfg.Scutite == nil || !cfg.Scutite.permite(ip))
	if cuCota {
		if motiv, primul := cfg.Cota.permite(ip, unealta); motiv != "" {
			if primul {
				cfg.Stat.noteaza(eveniment{Nume: "cota_atinsa", Client: scurt(r.UserAgent()), IP: ip, Motiv: motiv})
			}
			c.Response().Header().Set("Retry-After", fmt.Sprint(cfg.Cota.panaLaMiezulNoptii()))
			mesaj := "ai atins cota zilnică de apeluri de la această adresă (2.000); încearcă din nou mâine"
			if motiv == "reguli" {
				mesaj = "ai atins cota zilnică de reguli diferite de la această adresă (600); toate regulile sunt pe GitHub: https://github.com/doITmagic/romana/tree/main/skills/romana/references"
			}
			return c.String(http.StatusTooManyRequests, mesaj+"\n")
		}
	}
	raspuns := cfg.Public.Proceseaza(contextFeedback(r.Context(), ip), corp)
	if cuCota && unealta == "cauta_regula" {
		cfg.Cota.reguli(ip, reguliDin(raspuns))
	}
	if cfg.Stat != nil {
		if e, ok := evenimentDin(corp, raspuns, r.UserAgent(), ip); ok {
			cfg.Stat.noteaza(e)
		}
	}
	if raspuns == nil {
		return c.NoContent(http.StatusAccepted)
	}
	return c.Blob(http.StatusOK, "application/json", raspuns)
}
