package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/lint"
	"github.com/doITmagic/romana/reguli"
)

// Setul public poate folosi doar dicționarul filtrat, deschis separat.

// MaxCaracterePublic: cel mai lung text primit de verifica_greseli.
const MaxCaracterePublic = 200_000

// MaxInterogare: cea mai lungă interogare primită de cauta_regula.
const MaxInterogare = 200

// MaxCuvantPublic este limita în caractere a căutării combinate.
const MaxCuvantPublic = 100

const descriereGreseli = `Corectează greșelile sigure și întoarce textul corectat (Limite: 200000 caractere, 200 observații).
{"text":"Am  venit."}`

const descriereRegula = `Caută regula de scriere și sursa după ID sau subiect (Limite: 200 caractere, 10 reguli).
{"interogare":"cratimă"}`

var listaPublica = []unealta{
	{
		Name:        "verifica_greseli",
		Title:       "Verifică greșelile sigure",
		Description: descriereGreseli,
		InputSchema: schemaMax("text", "Textul de verificat, în română, de cel mult 200.000 de caractere. Markdown, cod inline și blocuri de cod sunt acceptate; codul nu se verifică.", MaxCaracterePublic),
		Annotations: doarCitire("Verifică greșelile sigure"),
	},
	{
		Name:        "cauta_regula",
		Title:       "Caută o regulă de scriere",
		Description: descriereRegula,
		InputSchema: schemaRegula(false),
		Annotations: doarCitire("Caută o regulă de scriere"),
	},
}

func schemaRegula(cuNorme bool) map[string]any {
	proprietati := map[string]any{
		"interogare": map[string]any{"type": "string", "maxLength": MaxInterogare, "description": "Un ID de regulă (RO-TIP-027) sau câteva cuvinte despre problema căutată, cel mult 200 de caractere."},
		"max":        map[string]any{"type": "integer", "minimum": 1, "maximum": 10, "description": "Câte reguli să întoarcă (implicit 5)."},
	}
	if cuNorme {
		proprietati["norme_doom"] = map[string]any{
			"type": "boolean", "default": false,
			"description": "Adaugă fragmente din normele introductive ale DOOM 3 care se potrivesc interogării, cel mult max și niciodată mai mult de 5.",
		}
	}
	return map[string]any{"type": "object", "properties": proprietati, "required": []string{"interogare"}}
}

const instructiuniPublice = "Pentru română, verifica_greseli corectează până la 200.000 de caractere, iar cauta_regula explică norma. Plafon zilnic de 2.000 de apeluri pe IP."

// Public e setul de unelte al serverului public. Se folosește prin
// Proceseaza, din orice transport HTTP.
type Public struct {
	feedback  func(context.Context, string, string, string) error
	dictionar *dex.DictionarPublic
	cuvinte   *dex.CuvintePublic
	reguli    *reguli.Colectie
	versiune  string
}

// NouPublic pregătește setul public peste colecția de reguli.
func NouPublic(r *reguli.Colectie, versiune string) *Public {
	return &Public{reguli: r, versiune: versiune}
}

// Proceseaza răspunde la un mesaj JSON-RPC primit pe HTTP. Întoarce nil când
// mesajul nu cere răspuns (o notificare); transportul răspunde atunci cu 202.
func (p *Public) Proceseaza(ctx context.Context, mesaj []byte) []byte {
	r := proceseaza(ctx, p, p.versiune, mesaj)
	if r == nil {
		return nil
	}
	b, err := json.Marshal(r)
	if err != nil {
		b, _ = json.Marshal(eroare(r.ID, eroareCerere, "eroare internă la serializare"))
	}
	return b
}

// NouPublicCuDictionar adaugă căutarea în baza filtrată. Apelantul închide baza.
func NouPublicCuDictionar(r *reguli.Colectie, versiune string, d *dex.DictionarPublic) *Public {
	p := NouPublic(r, versiune)
	p.dictionar = d
	return p
}

// NouPublicCuCuvinte adaugă căutarea combinată peste cele două baze publice.
// Apelantul închide bazele.
func NouPublicCuCuvinte(r *reguli.Colectie, versiune string, d *dex.DictionarPublic, c *dex.CuvintePublic) *Public {
	p := NouPublicCuDictionar(r, versiune, d)
	p.cuvinte = c
	return p
}

// AreDictionar spune dacă serverul oferă unealta cauta_dex.
func (p *Public) AreDictionar() bool {
	return p.dictionar != nil
}

// AreCuvinte spune dacă serverul oferă unealta publică cauta_cuvant.
func (p *Public) AreCuvinte() bool {
	return p.AreDictionar() && p.cuvinte != nil
}

func (p *Public) unelte() []unealta {
	lista := p.unelteLingvistice()
	if p.AreFeedback() {
		lista = append(lista[:len(lista):len(lista)], feedbackPublic())
	}
	return lista
}

func (p *Public) AreFeedback() bool { return p.feedback != nil }

func (p *Public) unelteLingvistice() []unealta {
	if !p.AreDictionar() {
		return listaPublica
	}
	schemaDex := schemaMax("cuvant", "Cuvântul-titlu sau expresia de căutat. Cu in_definitii = true, scrie termenii pe care vrei să îi găsești în definiții.", MaxInterogare)
	schemaDex["properties"].(map[string]any)["in_definitii"] = map[string]any{
		"type": "boolean", "default": false,
		"description": "Caută definițiile care conțin toți termenii și ordonează rezultatele după relevanță.",
	}
	lista := append(listaPublica[:len(listaPublica):len(listaPublica)], unealta{
		Name: "cauta_dex", Title: "Caută în DEX",
		Description: `Pentru definiții din DEX ’96 și ’98, după cuvântul-titlu sau după termenii din definiții.
{"cuvant":"casă"}`,
		InputSchema: schemaDex,
		Annotations: doarCitire("Caută în DEX"),
	})
	if p.AreCuvinte() {
		for i := range lista {
			if lista[i].Name == "cauta_regula" {
				lista[i].InputSchema = schemaRegula(true)
				break
			}
		}
		schemaCuvant := schemaMax("cuvant", "Un singur cuvânt sau o singură expresie, pe un rând, de cel mult 100 de caractere.", MaxCuvantPublic)
		schemaCuvant["properties"].(map[string]any)["sectiuni"] = map[string]any{
			"type": "array", "uniqueItems": true, "minItems": 1, "maxItems": 4,
			"items":       map[string]any{"type": "string", "enum": []string{"dex", "doom", "forme", "relatii"}},
			"description": "Limitează răspunsul la secțiunile alese. Dacă lipsește, întoarce toate secțiunile disponibile.",
		}
		lista = append(lista, unealta{
			Name: "cauta_cuvant", Title: "Caută un cuvânt sau o expresie",
			Description: `Pentru a consulta împreună articole DOOM 3, definiții DEX, forme și relații ale unui cuvânt sau ale unei expresii.
{"cuvant":"casă"}`,
			InputSchema: schemaCuvant,
			Annotations: doarCitire("Caută un cuvânt sau o expresie"),
		}, verificaTextPublic(), grafiePublic())
	}
	return lista
}

func (p *Public) instructiuni() string {
	return instructiuniPublice
}

func (p *Public) apel(ctx context.Context, nume string, argumente json.RawMessage) (rez map[string]any, cunoscuta bool) {
	defer func() {
		// o unealtă care intră în panică nu trebuie să oprească serverul
		if r := recover(); r != nil {
			rez, cunoscuta = rezultatEroare("eroare internă"), true
		}
	}()
	switch nume {
	case "analizeaza_grafia":
		if !p.AreCuvinte() {
			return nil, false
		}
		return p.grafie(ctx, argumente), true
	case "trimite_feedback":
		if !p.AreFeedback() {
			return nil, false
		}
		return p.trimiteFeedback(ctx, argumente), true
	case "verifica_text":
		if !p.AreCuvinte() {
			return nil, false
		}
		return p.verificaIntegrat(ctx, argumente), true
	case "cauta_cuvant":
		if !p.AreCuvinte() {
			return nil, false
		}
		var args map[string]json.RawMessage
		errArgs := json.Unmarshal(argumente, &args)
		cuvant, ok := argumentText(args["cuvant"])
		if errArgs != nil || !ok || utf8.RuneCountInString(cuvant) > MaxCuvantPublic || strings.ContainsAny(cuvant, "\r\n") {
			return rezultatEroare(fmt.Sprintf("Trimite un cuvânt sau o expresie de cel mult %d de caractere, pe un singur rând.", MaxCuvantPublic)), true
		}
		sectiuni, err := argumentSectiuni(args["sectiuni"])
		if err != nil {
			return rezultatEroare(err.Error()), true
		}
		r, err := p.cuvinte.Cauta(ctx, p.dictionar, cuvant, sectiuni...)
		if err != nil {
			return rezultatEroare("Dicționarele nu au putut fi consultate."), true
		}
		return rezultatOk(r), true
	case "cauta_dex":
		if p.dictionar == nil {
			return nil, false
		}
		var args map[string]json.RawMessage
		errArgs := json.Unmarshal(argumente, &args)
		cuvant, ok := argumentText(args["cuvant"])
		if errArgs != nil || !ok || utf8.RuneCountInString(cuvant) > MaxInterogare {
			return rezultatEroare(fmt.Sprintf("Trimite un cuvânt de cel mult %d de caractere.", MaxInterogare)), true
		}
		cauta := p.dictionar.Cauta
		switch string(args["in_definitii"]) {
		case "", "false":
		case "true":
			cauta = p.dictionar.CautaInDefinitii
		default:
			return rezultatEroare("argumentul „in_definitii” trebuie să fie boolean (true sau false)"), true
		}
		r, err := cauta(ctx, cuvant)
		if err != nil {
			return rezultatEroare("Dicționarul nu a putut fi consultat."), true
		}
		return rezultatOk(r), true
	case "verifica_greseli":
		text, ok := argument(argumente, "text")
		if !ok {
			return rezultatEroare("argumentul „text” lipsește sau nu e un text nevid"), true
		}
		if n := utf8.RuneCountInString(text); n > MaxCaracterePublic {
			return rezultatEroare(fmt.Sprintf("textul are %d de caractere; limita e %d", n, MaxCaracterePublic)), true
		}
		obs, total, corectat := lint.VerificaSiCorecteaza(text, MaxObservatii)
		return rezultatOk(raportGreseli(obs, total, corectat)), true
	case "cauta_regula":
		var args map[string]json.RawMessage
		errArgs := json.Unmarshal(argumente, &args)
		interogare, ok := argumentText(args["interogare"])
		if errArgs != nil || !ok {
			return rezultatEroare("argumentul „interogare” lipsește sau nu e un text nevid"), true
		}
		if n := utf8.RuneCountInString(interogare); n > MaxInterogare {
			return rezultatEroare(fmt.Sprintf("interogarea are %d de caractere; limita e %d (un ID sau câteva cuvinte)", n, MaxInterogare)), true
		}
		max, err := argumentMax(args["max"])
		if err != nil {
			return rezultatEroare(err.Error()), true
		}
		cuNorme := false
		switch string(args["norme_doom"]) {
		case "", "false":
		case "true":
			if !p.AreCuvinte() {
				return rezultatEroare("Normele din DOOM 3 nu sunt disponibile pe acest server."), true
			}
			cuNorme = true
		default:
			return rezultatEroare("argumentul „norme_doom” trebuie să fie boolean (true sau false)"), true
		}
		gasite, total := p.reguli.Cauta(interogare, max)
		if gasite == nil {
			gasite = []reguli.Regula{}
		}
		r := map[string]any{
			"interogare": strings.TrimSpace(interogare),
			"total":      total,
			"reguli":     gasite,
		}
		if cuNorme {
			norme, err := p.cuvinte.CautaNorme(ctx, interogare, max)
			if err != nil {
				return rezultatEroare("Normele din DOOM 3 nu au putut fi consultate."), true
			}
			if norme == nil {
				norme = []dex.NormaDOOM{}
			}
			r["norme_doom"] = norme
		}
		return rezultatOk(r), true
	default:
		return nil, false
	}
}

type raport struct {
	// TextCorectat e textul primit, cu toate greșelile sigure corectate,
	// inclusiv cele care nu încap în Observatii.
	TextCorectat string            `json:"text_corectat"`
	Observatii   []lint.Observatie `json:"observatii"`
	Trunchiat    *trunchiere       `json:"trunchiat,omitempty"`
	Limite       string            `json:"limite"`
}

type trunchiere struct {
	Total int `json:"total"`
}

const limiteGreseli = "Verificarea acoperă doar greșelile sigure, independente de context. Ortografia cuvintelor, acordul, sensul, coerența, punctuația și stilul nu sunt verificate: un raport fără observații nu înseamnă un text corect."

func raportGreseli(obs []lint.Observatie, total int, corectat string) raport {
	r := raport{TextCorectat: corectat, Observatii: obs, Limite: limiteGreseli}
	if r.Observatii == nil {
		r.Observatii = []lint.Observatie{}
	}
	if total > len(r.Observatii) {
		r.Trunchiat = &trunchiere{Total: total}
	}
	return r
}

// argumentMax citește „max” (opțional): un întreg între 1 și 10, implicit 5.
func argumentMax(v json.RawMessage) (int, error) {
	if v == nil || string(v) == "null" {
		return 5, nil
	}
	var n int
	if json.Unmarshal(v, &n) != nil || n < 1 || n > 10 {
		return 0, fmt.Errorf("argumentul „max” trebuie să fie un întreg între 1 și 10")
	}
	return n, nil
}

func argumentSectiuni(v json.RawMessage) ([]string, error) {
	if v == nil {
		return nil, nil
	}
	var sectiuni []string
	if json.Unmarshal(v, &sectiuni) != nil || len(sectiuni) == 0 || len(sectiuni) > 4 {
		return nil, fmt.Errorf("argumentul „sectiuni” cere o listă cu una până la patru secțiuni")
	}
	vazute := make(map[string]bool, len(sectiuni))
	for _, s := range sectiuni {
		switch s {
		case "dex", "doom", "forme", "relatii":
		default:
			return nil, fmt.Errorf("secțiunile acceptate sunt „dex”, „doom”, „forme” și „relatii”")
		}
		if vazute[s] {
			return nil, fmt.Errorf("fiecare secțiune se poate cere o singură dată")
		}
		vazute[s] = true
	}
	return sectiuni, nil
}
