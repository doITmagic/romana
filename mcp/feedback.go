package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"slices"

	"github.com/doITmagic/romana/dex"
)

var tinteFeedback = []string{"verifica_greseli", "cauta_regula", "cauta_dex", "cauta_cuvant", "verifica_text", "analizeaza_grafia", "server"}
var pareriFeedback = []string{"util", "neclar", "prea_lung", "incomplet", "eroare", "vreau_exemple", "vreau_surse", "vreau_variante", "vreau_context"}

const tiparCuvantFeedback = "^[a-zăâîșț]{1,50}$"

var cuvantFeedbackValid = regexp.MustCompile(tiparCuvantFeedback)

// CuFeedback întoarce o copie a serverului cu funcția de înregistrare a părerilor.
func (p *Public) CuFeedback(fn func(context.Context, string, string, string) error) *Public {
	copie := *p
	copie.feedback = fn
	return &copie
}

func feedbackPublic() unealta {
	const titlu = "Trimite feedback"
	return unealta{
		Name:        "trimite_feedback",
		Title:       titlu,
		Description: "Trimite părerea agentului despre o unealtă sau despre server, cu un cuvânt opțional din DEX.\n" + `{"unealta":"server","parere":"util"}`,
		InputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"unealta": map[string]any{"type": "string", "enum": slices.Clone(tinteFeedback)},
				"parere":  map[string]any{"type": "string", "enum": slices.Clone(pareriFeedback)},
				"cuvant": map[string]any{
					"type": "string", "minLength": 1, "maxLength": 50, "pattern": tiparCuvantFeedback,
					"description": "Un singur cuvânt-titlu confirmat în DEX, cu minuscule și diacritice.",
				},
			},
			"required": []string{"unealta", "parere"},
		},
		Annotations: adnotari{Title: titlu},
	}
}

func (p *Public) trimiteFeedback(ctx context.Context, args json.RawMessage) map[string]any {
	if p.feedback == nil {
		return rezultatEroare("Feedbackul nu este disponibil.")
	}
	valori, ok := argumenteFeedback(args)
	if !ok {
		return rezultatEroare("Trimite „unealta” și „parere” din listele din schemă și, opțional, un singur cuvânt cu minuscule, de cel mult 50 de litere.")
	}
	cuvant := valori["cuvant"]
	if cuvant != "" {
		if p.dictionar == nil {
			return rezultatEroare("Cuvântul nu poate fi verificat când DEX-ul nu este disponibil.")
		}
		rezultat, err := p.dictionar.Cauta(ctx, cuvant)
		if err != nil {
			return rezultatEroare("Cuvântul nu a putut fi verificat în DEX.")
		}
		if !slices.ContainsFunc(rezultat.Definitii, func(d dex.DefinitiePublica) bool {
			return dex.Normalizeaza(d.Titlu) == cuvant
		}) {
			return rezultatEroare("Cuvântul nu a fost găsit ca titlu în DEX cu această grafie.")
		}
	}
	if err := p.feedback(ctx, valori["unealta"], valori["parere"], cuvant); err != nil {
		return rezultatEroare("Feedbackul nu a putut fi înregistrat.")
	}
	return rezultatOk(map[string]bool{"inregistrat": true})
}

func argumenteFeedback(args json.RawMessage) (map[string]string, bool) {
	// Valid verifică documentul întreg, iar decodorul ne lasă să respingem
	// cheile duplicate înainte să poată suprascrie o valoare.
	if !json.Valid(args) {
		return nil, false
	}
	d := json.NewDecoder(bytes.NewReader(args))
	t, err := d.Token()
	if err != nil || t != json.Delim('{') {
		return nil, false
	}
	valori := map[string]string{}
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return nil, false
		}
		camp, ok := t.(string)
		if !ok || (camp != "unealta" && camp != "parere" && camp != "cuvant") {
			return nil, false
		}
		if _, repetat := valori[camp]; repetat {
			return nil, false
		}
		var valoare string
		if err := d.Decode(&valoare); err != nil || valoare == "" {
			return nil, false
		}
		valori[camp] = valoare
	}
	if cuvant := valori["cuvant"]; cuvant != "" && !cuvantFeedbackValid.MatchString(cuvant) {
		return nil, false
	}
	return valori, slices.Contains(tinteFeedback, valori["unealta"]) && slices.Contains(pareriFeedback, valori["parere"])
}
