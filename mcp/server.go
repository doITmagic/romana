// Package mcp implementează un server MCP (Model Context Protocol) pentru
// limba română, în două variante:
//
//   - pe stdio (Serveste), cu dicționarul local: cauta_cuvant și verifica_text;
//   - pe HTTP (Public), fără dicționar, pentru un server public:
//     verifica_greseli și cauta_regula (vezi public.go).
//
// Transportul stdio e cel din specificația MCP: câte un mesaj JSON-RPC 2.0 pe
// linie. Pe ieșire nu se scrie nimic în afară de aceste mesaje; logurile, dacă
// există, merg pe stderr, în binarul care cheamă Serveste.
//
// Pachetul nu depinde de un SDK: doar biblioteca standard și tipurile din
// dex, lint și verifica. Acoperă doar uneltele (fără resurse sau prompturi).
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/lint"
	"github.com/doITmagic/romana/verifica"
)

// VersiuneProtocol e versiunea MCP pe care o vorbește serverul. Dacă clientul
// cere alta, serverul răspunde cu aceasta, iar clientul decide dacă continuă.
const VersiuneProtocol = "2025-06-18"

// Unelte e ce are nevoie serverul de la restul programului: căutarea,
// verificarea și starea bazei de date.
type Unelte interface {
	Cauta(ctx context.Context, cuvant string) (dex.Raspuns, error)
	Verifica(ctx context.Context, text string) (verifica.Raport, error)
	// Stare spune dacă baza e gata; dacă nu, mesajul explică de ce
	// („baza se pregătește: 40%”) și ajunge la client ca rezultat de eroare
	// al uneltei, nu ca eroare de protocol.
	Stare() (gata bool, mesaj string)
}

type cautatorCuSensuri interface {
	CautaCuSensuri(ctx context.Context, cuvant string) (dex.Raspuns, error)
}

// Codurile de eroare JSON-RPC.
const (
	eroareJSON      = -32700
	eroareCerere    = -32600
	eroareMetoda    = -32601
	eroareParametri = -32602
)

const descriereCauta = `Caută un cuvânt românesc în dicționarul local construit din exportul oficial dexonline. ` +
	`Pornește de la orice formă flexionată (de exemplu „case”, „vroiam”) și ajunge la lemă. ` +
	`Pentru fiecare lemă întoarce: forma de bază, partea de vorbire, formele flexionare cu etichetă (marcate „recomandata” sau „varianta”), ` +
	`dicționarele care o atestă („surse”) și definițiile pe care licența le permite („definitii”; textul unor dicționare nu se afișează, dar numele lor apare la „surse”). ` +
	`„exista” = false înseamnă că forma nu e în dicționar; „sugestii” dă atunci formele care diferă doar prin diacritice sau cratimă. ` +
	`Atenție la „doom3”: „true” spune că DOOM 3 (dicționarul ortografic al Academiei) atestă lema. E un indiciu, nu o dovadă: ` +
	`nu arată că orice formă flexionată a lemei e corectă (tabela de forme conține și variante învechite sau nerecomandate, de exemplu „vroiam” la „vroi”). ` +
	`„trimite_la” dă lemele la care trimite o definiție de felul „DEGIVRA vb. I v. dejivra.”, fiecare cu „doom3” al ei. ` +
	`Când lema are „doom3” = false și o trimitere are „doom3” = true, câmpul „nota” spune asta în cuvinte: de regulă se recomandă forma la care se trimite (aici „dejivra”, deci „dejivrat”, nu „degivrat”). ` +
	`Cu argumentul „sensuri” = true primești și sensurile structurate, sursele și relațiile lor, când baza locală le conține. „sensuri_trunchiate” marchează o listă limitată. ` +
	`Un cuvânt care lipsește din dicționar nu e neapărat greșit (neologisme, nume proprii, termeni noi): decizia rămâne la cel care citește rezultatul.`

const descriereVerifica = `Trecere mecanică peste un text în română: caută fiecare cuvânt în dicționarul local și rulează un verificator de greșeli sigure. ` +
	`Se folosește după propria lectură a textului (sens, ambiguități, forme disputate, acord, coerență), nu în locul ei. ` +
	`Întoarce două liste. „necunoscute” are cuvintele care nu există în tabela de forme, cu poziția în octeți (inceput, sfarsit), ` +
	`„sugestii” (forme care diferă doar prin diacritice sau cratimă) și câmpul „neverificat”. ` +
	`„Necunoscut” nu înseamnă „greșit”: înseamnă doar că dicționarul nu are forma. ` +
	`Când textul nu are deloc diacritice, „fara_diacritice” o spune o dată: e o singură problemă, a întregului text, nu câte una pentru fiecare cuvânt din listă. ` +
	`„neverificat” = true marchează ce dicționarul nu poate judeca (nume proprii, numere, adrese, cod, cuvinte în alt alfabet); „motiv” spune de ce. ` +
	`„lint” are greșelile sigure, independente de context (de exemplu ș și ț scrise cu sedilă): fiecare cu fragmentul, propunerea, linia, contextul (câteva cuvinte din jur), un mesaj care explică greșeala și, uneori, o notă despre excepții (de exemplu citatul exact). ` +
	`„text_corectat” e textul primit, cu toate greșelile sigure corectate, chiar și când lista e tăiată. ` +
	`Cuvintele necunoscute nu se corectează: unealta dă materialul, iar ele trebuie judecate din context. ` +
	`Nu verifică acordul, sensul, coerența, punctuația sau stilul: un raport fără observații nu înseamnă un text corect („limite” o spune în fiecare răspuns). ` +
	`Limite: textul poate avea cel mult ` + maxCaractereTxt + ` de caractere. Fiecare listă are cel mult 200 de elemente; „trunchiat”, dacă apare, spune câte erau în total.`

// MaxObservatii: câte elemente are cel mult fiecare listă din răspunsul
// verifica_text; un text vechi, plin de sedile, ar da altfel zeci de MB.
const MaxObservatii = 200

// maxCaractereTxt: limita din verifica, scrisă cu puncte pentru lizibilitate.
const maxCaractereTxt = "200.000"

type unealta struct {
	Name        string         `json:"name"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations adnotari       `json:"annotations"`
}

// adnotari: indiciile MCP despre efectele uneltei. Clienții (Codex, de
// exemplu) cer aprobare la uneltele care nu se declară doar de citire.
type adnotari struct {
	Title       string `json:"title,omitempty"` // numele afișat în cataloage (directorul Claude îl cere aici)
	ReadOnly    bool   `json:"readOnlyHint"`
	Destructive bool   `json:"destructiveHint"`
	Idempotent  bool   `json:"idempotentHint"`
	OpenWorld   bool   `json:"openWorldHint"`
}

// doarCitire: uneltele doar citesc, fără rețea și fără să schimbe ceva.
func doarCitire(titlu string) adnotari {
	return adnotari{Title: titlu, ReadOnly: true, Idempotent: true}
}

func schema(camp, descriere string) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			camp: map[string]any{"type": "string", "description": descriere},
		},
		"required": []string{camp},
	}
}

// schemaMax: ca schema, cu lungimea maximă a câmpului, în caractere.
func schemaMax(camp, descriere string, max int) map[string]any {
	s := schema(camp, descriere)
	s["properties"].(map[string]any)[camp].(map[string]any)["maxLength"] = max
	return s
}

func schemaCauta() map[string]any {
	s := schema("cuvant", "Cuvântul sau forma de căutat, în orice formă flexionată, de preferat cu diacritice (ă, â, î, ș, ț).")
	s["properties"].(map[string]any)["sensuri"] = map[string]any{
		"type": "boolean", "default": false,
		"description": "Include sensurile structurate și relațiile disponibile în baza locală.",
	}
	return s
}

var lista = []unealta{
	{
		Name:        "cauta_cuvant",
		Title:       "Caută un cuvânt în dicționar",
		Description: descriereCauta,
		InputSchema: schemaCauta(),
		Annotations: doarCitire("Caută un cuvânt în dicționar"),
	},
	{
		Name:        "verifica_text",
		Title:       "Verifică un text în română",
		Description: descriereVerifica,
		InputSchema: schemaMax("text", "Textul de verificat, în română, de cel mult "+maxCaractereTxt+" de caractere. Markdown, cod inline și blocuri de cod sunt acceptate; codul nu se verifică.", verifica.MaxCaractere),
		Annotations: doarCitire("Verifică un text în română"),
	},
}

type cerere struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type eroareRPC struct {
	Cod   int    `json:"code"`
	Mesaj string `json:"message"`
}

type raspunsRPC struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *eroareRPC      `json:"error,omitempty"`
}

// setUnelte e ce oferă un server: lista uneltelor, instrucțiunile din
// initialize și apelul unei unelte. apel întoarce cunoscuta = false pentru o
// unealtă care nu există (eroare de protocol); altfel, rezultatul MCP.
type setUnelte interface {
	unelte() []unealta
	instructiuni() string
	apel(ctx context.Context, nume string, argumente json.RawMessage) (rezultat map[string]any, cunoscuta bool)
}

type server struct {
	set      setUnelte
	versiune string
	mu       sync.Mutex // serializează scrierile pe out
	out      io.Writer
}

// Serveste citește cererile de pe in și scrie răspunsurile pe out, până la
// sfârșitul intrării (întoarce nil) sau până la anularea ctx (întoarce
// ctx.Err()). Un mesaj stricat nu oprește serverul.
func Serveste(ctx context.Context, in io.Reader, out io.Writer, u Unelte, versiune string) error {
	// ctx derivat: la întoarcere (și din eroare de scriere) gorutina de citire
	// nu rămâne blocată pe trimiterea unei linii.
	ctx, anuleaza := context.WithCancel(ctx)
	defer anuleaza()
	s := &server{set: dictionar{u}, versiune: versiune, out: out}

	linii := make(chan []byte)
	eroareCitire := make(chan error, 1)
	// Citirea stă într-o gorutină proprie, ca anularea ctx să nu aștepte o
	// citire blocată. Un ReadBytes nu are limită de linie: textele lungi sunt
	// permise.
	go func() {
		r := bufio.NewReader(in)
		for {
			l, err := r.ReadBytes('\n')
			if len(bytes.TrimSpace(l)) > 0 {
				select {
				case linii <- l:
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				eroareCitire <- err
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case l := <-linii:
			if err := s.trateaza(ctx, bytes.TrimSpace(l)); err != nil {
				return err
			}
		case err := <-eroareCitire:
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrClosedPipe) {
				return nil
			}
			return fmt.Errorf("mcp: citirea intrării: %w", err)
		}
	}
}

// scrie trimite un mesaj, pe o singură linie.
func (s *server) scrie(m any) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err = s.out.Write(b)
	return err
}

func eroare(id json.RawMessage, cod int, mesaj string) *raspunsRPC {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return &raspunsRPC{JSONRPC: "2.0", ID: id, Error: &eroareRPC{Cod: cod, Mesaj: mesaj}}
}

func raspuns(id json.RawMessage, rezultat any) *raspunsRPC {
	return &raspunsRPC{JSONRPC: "2.0", ID: id, Result: rezultat}
}

// trateaza procesează un mesaj. Întoarce eroare doar când scrierea pe out a
// eșuat (clientul a plecat): atunci nu mai are rost să continue.
func (s *server) trateaza(ctx context.Context, linie []byte) error {
	if r := proceseaza(ctx, s.set, s.versiune, linie); r != nil {
		return s.scrie(r)
	}
	return nil
}

// proceseaza răspunde la un mesaj JSON-RPC; nil când mesajul nu cere răspuns
// (notificări, răspunsuri ale clientului). Comun pentru stdio și HTTP.
func proceseaza(ctx context.Context, set setUnelte, versiune string, mesaj []byte) *raspunsRPC {
	mesaj = bytes.TrimSpace(mesaj)
	if len(mesaj) == 0 {
		return eroare(nil, eroareCerere, "mesaj gol")
	}
	if mesaj[0] == '[' {
		return eroare(nil, eroareCerere, "loturile de mesaje nu sunt acceptate (MCP "+VersiuneProtocol+")")
	}
	var c cerere
	if err := json.Unmarshal(mesaj, &c); err != nil {
		return eroare(nil, eroareJSON, "JSON invalid: "+err.Error())
	}
	notificare := len(c.ID) == 0
	if c.Method == "" {
		// un răspuns al clientului la o cerere a serverului: serverul nu
		// face cereri, deci nu e nimic de făcut
		if notificare {
			return eroare(nil, eroareCerere, "mesajul nu are „method”")
		}
		return nil
	}
	if notificare {
		return nil // notifications/initialized, notifications/cancelled etc.: fără răspuns
	}

	switch c.Method {
	case "initialize":
		return raspuns(c.ID, map[string]any{
			"protocolVersion": VersiuneProtocol,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "romana", "version": versiune},
			"instructions":    set.instructiuni(),
		})
	case "ping":
		return raspuns(c.ID, map[string]any{})
	case "tools/list":
		return raspuns(c.ID, map[string]any{"tools": set.unelte()})
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(c.Params, &p); err != nil || p.Name == "" {
			return eroare(c.ID, eroareParametri, "parametri invalizi pentru tools/call: lipsește „name”")
		}
		r, ok := set.apel(ctx, p.Name, p.Arguments)
		if !ok {
			return eroare(c.ID, eroareParametri, "unealtă necunoscută: "+p.Name)
		}
		return raspuns(c.ID, r)
	default:
		return eroare(c.ID, eroareMetoda, "metodă necunoscută: "+c.Method)
	}
}

// dictionar e setul de unelte de pe stdio, peste dicționarul local.
type dictionar struct{ u Unelte }

func (dictionar) unelte() []unealta { return lista }

func (dictionar) instructiuni() string {
	return "Dicționar local al limbii române, din exportul oficial dexonline. " +
		"Folosește cauta_cuvant pentru fiecare cuvânt de care nu ești sigur. verifica_text e o trecere mecanică (ortografie, diacritice, cuvinte necunoscute): " +
		"o rulezi la final, după ce ai citit tu textul pentru sens, ambiguități, acord și coerență, nu în locul acestei lecturi; un raport gol nu înseamnă un text corect. " +
		"Uneltele verifică doar cuvintele: nu țin locul instrucțiunilor de scriere, corectură sau verificare pe care le ai pentru română. " +
		"Dacă ai la dispoziție un skill pentru texte în română (de exemplu „romana”), încarcă-l înainte de prima unealtă. " +
		"Un cuvânt necunoscut nu e neapărat greșit, iar „atestat de DOOM 3” e un indiciu, nu o dovadă."
}

func (d dictionar) apel(ctx context.Context, nume string, argumente json.RawMessage) (map[string]any, bool) {
	var camp string
	switch nume {
	case "cauta_cuvant":
		camp = "cuvant"
	case "verifica_text":
		camp = "text"
	default:
		return nil, false
	}

	if gata, mesaj := d.u.Stare(); !gata {
		if mesaj == "" {
			mesaj = "baza se pregătește"
		}
		return rezultatEroare(mesaj), true
	}

	var args map[string]json.RawMessage
	errArgs := json.Unmarshal(argumente, &args)
	valoare, ok := argumentText(args[camp])
	if errArgs != nil || !ok {
		return rezultatEroare(fmt.Sprintf("argumentul „%s” lipsește sau nu e un text nevid", camp)), true
	}

	var sensuri bool
	if optiune, data := args["sensuri"]; camp == "cuvant" && data {
		switch string(optiune) {
		case "true":
			sensuri = true
		case "false":
		default:
			return rezultatEroare("argumentul „sensuri” trebuie să fie boolean (true sau false)"), true
		}
	}

	var (
		rezultat any
		err      error
	)
	func() {
		// o unealtă care intră în panică nu trebuie să oprească serverul
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("eroare internă: %v", r)
			}
		}()
		if camp == "cuvant" {
			cauta := d.u.Cauta
			if sensuri {
				u, ok := d.u.(cautatorCuSensuri)
				if !ok {
					err = errors.New("căutarea cu sensuri nu este disponibilă")
					return
				}
				cauta = u.CautaCuSensuri
			}
			var r dex.Raspuns
			if r, err = cauta(ctx, valoare); err == nil {
				rezultat = normalizeazaRaspuns(r)
			}
		} else {
			var r verifica.Raport
			if r, err = d.u.Verifica(ctx, valoare); err == nil {
				rezultat = normalizeazaRaport(r).Primele(MaxObservatii)
			}
		}
	}()
	if err != nil {
		return rezultatEroare(err.Error()), true
	}
	return rezultatOk(rezultat), true
}

// argument scoate câmpul-text din obiectul de argumente; false dacă lipsește,
// nu e text sau e gol.
func argument(brut json.RawMessage, camp string) (string, bool) {
	var m map[string]json.RawMessage
	if len(brut) == 0 || json.Unmarshal(brut, &m) != nil {
		return "", false
	}
	return argumentText(m[camp])
}

func argumentText(brut json.RawMessage) (string, bool) {
	var v string
	if json.Unmarshal(brut, &v) != nil || strings.TrimSpace(v) == "" {
		return "", false
	}
	return v, true
}

func rezultatEroare(mesaj string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": mesaj}},
		"isError": true,
	}
}

func rezultatOk(v any) map[string]any {
	b, err := json.Marshal(v)
	if err != nil {
		return rezultatEroare("eroare internă la serializare: " + err.Error())
	}
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": string(b)}},
		"structuredContent": json.RawMessage(b),
		"isError":           false,
	}
}

// Listele goale ies ca [], nu ca null, ca clientul să nu verifice două cazuri.

func normalizeazaRaspuns(r dex.Raspuns) dex.Raspuns {
	if r.Leme == nil {
		r.Leme = []dex.Lema{}
	}
	leme := make([]dex.Lema, len(r.Leme))
	copy(leme, r.Leme)
	for i := range leme {
		if leme[i].Surse == nil {
			leme[i].Surse = []string{}
		}
		if leme[i].Definitii == nil {
			leme[i].Definitii = []dex.Definitie{}
		}
	}
	r.Leme = leme
	return r
}

func normalizeazaRaport(r verifica.Raport) verifica.Raport {
	if r.Necunoscute == nil {
		r.Necunoscute = []verifica.Necunoscut{}
	}
	if r.Lint == nil {
		r.Lint = []lint.Observatie{}
	}
	return r
}
