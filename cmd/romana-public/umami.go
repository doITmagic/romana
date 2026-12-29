package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Statistici de folosire, trimise în Umami-ul nostru (stats.doitmagic.ro): un
// eveniment pentru initialize, tools/list și apelurile de unelte urmărite, cu
// numele uneltei, al aplicației client și tipul ei (robot sau client).
// Trimite interogarea lui cauta_regula când nu se cer norme DOOM și, la
// verifica_greseli, lungimea textului și regulile găsite. La căutări directe
// include doar un cuvânt confirmat exact în rezultat. Adresa IP merge doar în antetul True-Client-IP, ca Umami
// să afle țara; Umami nu o păstrează.

// eveniment e ce se trimite: Nume e unealta, „initialize” sau „tools/list”.
type eveniment struct {
	Stare      string
	Cuvant     string
	Nume       string
	Client     string // clientInfo.name din initialize sau User-Agent, scurtat
	IP         string // doar pentru țară, în antet
	Interogare string // cauta_regula
	Rezultate  int    // cauta_regula: câte reguli s-au potrivit
	Lungime    int    // verifica_greseli: caractere
	Reguli     string // regulile găsite, de exemplu „RO-TIP-027 RO-TIP-128”
	Motiv      string // cota_atinsa: „apeluri” sau „reguli”
}

func (e eveniment) date() map[string]any {
	d := map[string]any{"client": e.Client, "tip": tipClient(e.Client)}
	if e.Stare != "" {
		d["stare"] = e.Stare
	}
	if e.Cuvant != "" {
		d["cuvant"] = e.Cuvant
	}
	switch e.Nume {
	case "cauta_regula":
		d["interogare"] = e.Interogare
		d["rezultate"] = e.Rezultate
		if e.Reguli != "" {
			d["reguli"] = e.Reguli
		}
	case "cota_atinsa":
		d["motiv"] = e.Motiv
	case "verifica_greseli":
		d["lungime"] = e.Lungime
		d["reguli"] = e.Reguli
		if e.Reguli == "" {
			d["reguli"] = "niciuna"
		}
	}
	return d
}

// semneRobot: bucăți din numele roboților cataloagelor MCP, care se conectează
// și citesc lista de unelte fără să le cheme.
var semneRobot = []string{"probe", "health", "inspect", "beacon", "detector", "tracker",
	"catalog", "directory", "crawler", "spider", "scanner"}

// tipClient: „robot” pentru un catalog sau un verificator automat, „client”
// pentru rest, inclusiv numele necunoscute.
func tipClient(client string) string {
	c := strings.ToLower(client)
	for _, s := range semneRobot {
		if strings.Contains(c, s) {
			return "robot"
		}
	}
	return "client"
}

type umami struct {
	url, site string
	coada     chan eveniment
	client    *http.Client
	log       *slog.Logger
}

// uaUmami: Umami ignoră cererile care par de la roboți; acesta e un client
// legitim, al nostru.
const uaUmami = "Mozilla/5.0 (X11; Linux x86_64) romana-mcp"

func nouUmami(ctx context.Context, url, site string, log *slog.Logger) *umami {
	u := &umami{url: strings.TrimRight(url, "/"), site: site, coada: make(chan eveniment, 1000),
		client: &http.Client{Timeout: 5 * time.Second}, log: log}
	go u.trimite(ctx)
	return u
}

// noteaza pune evenimentul în coadă fără să aștepte; dacă e plină, îl pierde.
func (u *umami) noteaza(e eveniment) {
	if u == nil {
		return
	}
	select {
	case u.coada <- e:
	default:
	}
}

func (u *umami) trimite(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case e := <-u.coada:
			corp, _ := json.Marshal(map[string]any{
				"type": "event",
				"payload": map[string]any{
					"website":  u.site,
					"hostname": "mcp.doitmagic.ro",
					"url":      "/mcp/" + e.Nume,
					"title":    e.Nume,
					"name":     e.Nume,
					"language": "",
					"screen":   "",
					"referrer": "",
					"data":     e.date(),
				},
			})
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.url+"/api/send", bytes.NewReader(corp))
			if err != nil {
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("User-Agent", uaUmami)
			if e.IP != "" {
				// Umami citește întâi True-Client-IP; X-Real-IP și X-Forwarded-For
				// le rescrie nginx-proxy din fața lui cu adresa serverului nostru.
				req.Header.Set("True-Client-IP", e.IP)
			}
			resp, err := u.client.Do(req)
			if err != nil {
				u.log.Warn("umami: evenimentul nu s-a trimis", "eroare", err)
				continue
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				u.log.Warn("umami: răspuns neașteptat", "cod", resp.StatusCode)
			}
		}
	}
}

var termenStatistic = regexp.MustCompile(`^[a-zăâîșț]{1,50}$`)

// evenimentDin alcătuiește evenimentul din cerere și din răspuns. ok = false
// pentru mesajele care nu se numără. Din argumente se ia lungimea textului
// pentru verifica_greseli și interogarea pentru cauta_regula fără norme DOOM.
// Identificatorii regulilor vin din răspuns.
func evenimentDin(cerere, raspuns []byte, userAgent, ip string) (eveniment, bool) {
	var m struct {
		Method string `json:"method"`
		Params struct {
			Name       string `json:"name"`
			ClientInfo struct {
				Name string `json:"name"`
			} `json:"clientInfo"`
			Arguments json.RawMessage `json:"arguments"`
		} `json:"params"`
	}
	if json.Unmarshal(cerere, &m) != nil {
		return eveniment{}, false
	}
	e := eveniment{Client: scurt(userAgent), IP: ip}
	switch m.Method {
	case "initialize":
		e.Nume = "initialize"
		if n := scurt(m.Params.ClientInfo.Name); n != "" {
			e.Client = n
		}
	case "tools/list":
		e.Nume = "tools/list"
	case "tools/call":
		var r struct {
			Result *struct {
				IsError    bool `json:"isError"`
				Structured struct {
					Definitii []struct {
						Titlu string `json:"titlu"`
					} `json:"definitii"`
					Leme []struct {
						Forma string `json:"forma"`
					} `json:"leme"`
					Norme      []json.RawMessage `json:"norme_doom"`
					Total      int               `json:"total"`
					Observatii []struct {
						Regula string `json:"regula"`
					} `json:"observatii"`
					Reguli json.RawMessage `json:"reguli"` // listă la cauta_regula, obiect la analizeaza_grafia
				} `json:"structuredContent"`
			} `json:"result"`
		}
		switch m.Params.Name {
		case "cauta_dex", "cauta_cuvant", "cauta_regula", "verifica_text", "analizeaza_grafia", "verifica_greseli":
			e.Nume = m.Params.Name
		default:
			return eveniment{}, false
		}
		if json.Unmarshal(raspuns, &r) != nil || r.Result == nil || r.Result.IsError {
			e.Stare = "eroare"
			return e, true
		}
		e.Stare = "ok"
		var args struct {
			Cuvant      string          `json:"cuvant"`
			InDefinitii json.RawMessage `json:"in_definitii"`
			Text        string          `json:"text"`
			Interogare  string          `json:"interogare"`
			NormeDOOM   json.RawMessage `json:"norme_doom"`
		}
		if json.Unmarshal(m.Params.Arguments, &args) != nil {
			return e, true
		}
		var ids []string
		switch m.Params.Name {
		case "verifica_greseli":
			e.Nume = m.Params.Name
			e.Lungime = utf8.RuneCountInString(args.Text)
			for _, o := range r.Result.Structured.Observatii {
				ids = append(ids, o.Regula)
			}
		case "cauta_regula":
			e.Nume = m.Params.Name
			switch string(args.NormeDOOM) {
			case "", "false":
				e.Interogare = taie(strings.Join(strings.Fields(args.Interogare), " "), 100)
			}
			e.Rezultate = r.Result.Structured.Total
			if e.Rezultate == 0 && len(r.Result.Structured.Norme) == 0 {
				e.Stare = "fara_rezultate"
			}
			var reguli []struct {
				ID string `json:"id"`
			}
			if len(r.Result.Structured.Reguli) > 0 && json.Unmarshal(r.Result.Structured.Reguli, &reguli) != nil {
				e.Stare = "eroare"
			}
			for _, x := range reguli {
				ids = append(ids, x.ID)
			}
		case "cauta_cuvant", "cauta_dex":
			s := r.Result.Structured
			if len(s.Definitii)+len(s.Leme) == 0 {
				e.Stare = "fara_rezultate"
				break
			}
			q := args.Cuvant
			if !termenStatistic.MatchString(q) || string(args.InDefinitii) == "true" {
				break
			}
			for _, d := range s.Definitii {
				if d.Titlu == q {
					e.Cuvant = d.Titlu
					break
				}
			}
			for _, l := range s.Leme {
				if l.Forma == q {
					e.Cuvant = l.Forma
					break
				}
			}
		}
		e.Reguli = taie(unice(ids), 200)
	default:
		return eveniment{}, false
	}
	if e.Client == "" {
		e.Client = "necunoscut"
	}
	return e, true
}

// uneltaDin: numele uneltei dintr-un tools/call; gol pentru alte mesaje.
func uneltaDin(cerere []byte) string {
	var m struct {
		Method string `json:"method"`
		Params struct {
			Name string `json:"name"`
		} `json:"params"`
	}
	if json.Unmarshal(cerere, &m) != nil || m.Method != "tools/call" {
		return ""
	}
	return m.Params.Name
}

// reguliDin: ID-urile regulilor din răspunsul lui cauta_regula.
func reguliDin(raspuns []byte) []string {
	var r struct {
		Result struct {
			Structured struct {
				Reguli []struct {
					ID string `json:"id"`
				} `json:"reguli"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	_ = json.Unmarshal(raspuns, &r)
	var ids []string
	for _, x := range r.Result.Structured.Reguli {
		ids = append(ids, x.ID)
	}
	return ids
}

// unice: ID-urile nevide, fără repetiții, sortate, despărțite prin spațiu.
func unice(ids []string) string {
	vazut := map[string]bool{}
	var out []string
	for _, id := range ids {
		if id != "" && !vazut[id] {
			vazut[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

// taie scurtează la cel mult n caractere, fără să rupă o literă.
func taie(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// scurt: primul cuvânt (numele aplicației, fără versiune și sistem), cel mult
// 40 de caractere.
func scurt(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, " ("); i > 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '/'); i > 0 {
		s = s[:i]
	}
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}
