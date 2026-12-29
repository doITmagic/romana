package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/dex/dextest"
)

func TestFeedbackPublicSchema(t *testing.T) {
	u := feedbackPublic()
	if u.Name != "trimite_feedback" || u.Annotations.ReadOnly || u.Annotations.Destructive || u.Annotations.Idempotent || u.Annotations.OpenWorld {
		t.Fatalf("unealtă: %+v", u)
	}
	descriere, exemplu, ok := strings.Cut(u.Description, "\n")
	if !ok || !strings.HasSuffix(descriere, ".") || !json.Valid([]byte(exemplu)) {
		t.Fatalf("descriere și exemplu: %q", u.Description)
	}
	properties, ok := u.InputSchema["properties"].(map[string]any)
	if !ok || len(properties) != 3 || u.InputSchema["additionalProperties"] != false {
		t.Fatalf("schemă: %+v", u.InputSchema)
	}
	cuvant, ok := properties["cuvant"].(map[string]any)
	if !ok || cuvant["type"] != "string" || cuvant["maxLength"] != 50 || !reflect.DeepEqual(u.InputSchema["required"], []string{"unealta", "parere"}) {
		t.Fatalf("schema cuvântului opțional: %+v", u.InputSchema)
	}
	for camp, valori := range map[string][]string{
		"unealta": {"verifica_greseli", "cauta_regula", "cauta_dex", "cauta_cuvant", "verifica_text", "analizeaza_grafia", "server"},
		"parere":  {"util", "neclar", "prea_lung", "incomplet", "eroare", "vreau_exemple", "vreau_surse", "vreau_variante", "vreau_context"},
	} {
		c, ok := properties[camp].(map[string]any)
		if !ok || c["type"] != "string" || !reflect.DeepEqual(c["enum"], valori) {
			t.Errorf("%s: %+v", camp, c)
		}
	}
}

func TestTrimiteFeedbackCuvant(t *testing.T) {
	dir := t.TempDir()
	sursa, destinatie := filepath.Join(dir, "local.sqlite"), filepath.Join(dir, "public.sqlite")
	if _, err := dex.Importa(t.Context(), strings.NewReader(dextest.Export()), sursa); err != nil {
		t.Fatal(err)
	}
	if _, err := dex.ExportaPublic(t.Context(), sursa, destinatie); err != nil {
		t.Fatal(err)
	}
	d, err := dex.DeschidePublic(destinatie)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	numar := 0
	p := NouPublicCuDictionar(nil, "test", d).CuFeedback(func(_ context.Context, _, _, cuvant string) error {
		numar++
		if cuvant != "casă" {
			t.Errorf("cuvânt transmis: %q", cuvant)
		}
		return nil
	})
	bun := json.RawMessage(`{"unealta":"cauta_dex","parere":"util","cuvant":"casă"}`)
	if r := p.trimiteFeedback(t.Context(), bun); r["isError"] != false || numar != 1 {
		t.Fatalf("cuvânt exact în DEX: %+v, %d", r, numar)
	}
	for _, invalid := range []any{"casa", "dejivra", "Casă", " casă", "casă dulce", "cașă", "casă1", "ca-să", "caſă", strings.Repeat("a", 51), "", nil, true} {
		raw, err := json.Marshal(map[string]any{"unealta": "cauta_dex", "parere": "util", "cuvant": invalid})
		if err != nil {
			t.Fatal(err)
		}
		if r := p.trimiteFeedback(t.Context(), raw); r["isError"] != true {
			t.Errorf("cuvânt invalid acceptat %q: %+v", raw, r)
		}
	}
	faraDEX := NouPublic(nil, "test").CuFeedback(p.feedback)
	if r := faraDEX.trimiteFeedback(t.Context(), bun); r["isError"] != true || numar != 1 {
		t.Fatalf("cuvânt neverificat: %+v, %d", r, numar)
	}
}

func TestTrimiteFeedbackStrict(t *testing.T) {
	p := &Public{}
	var primite [][3]string
	configurat := p.CuFeedback(func(ctx context.Context, unealta, parere, cuvant string) error {
		if ctx != t.Context() {
			t.Error("contextul apelului nu a fost transmis")
		}
		primite = append(primite, [3]string{unealta, parere, cuvant})
		return nil
	})
	bun := json.RawMessage(`{"unealta":"cauta_dex","parere":"util"}`)
	if r := configurat.trimiteFeedback(t.Context(), bun); r["isError"] == true {
		t.Fatalf("feedback valid: %+v", r)
	}
	if r := p.trimiteFeedback(t.Context(), bun); r["isError"] != true {
		t.Fatalf("serverul inițial a activat feedbackul: %+v", r)
	}
	for _, args := range []string{
		"", "null", "[]", "{}", `{"unealta":"server"}`,
		`{"unealta":"trimite_feedback","parere":"util"}`,
		`{"unealta":"server","parere":"Util"}`,
		`{"unealta":"server ","parere":"util"}`,
		`{"unealta":"server","parere":" util"}`,
		`{"unealta":"server","parere":null}`,
		`{"unealta":"server","parere":true}`,
		`{"Unealta":"server","parere":"util"}`,
		`{"unealta":"server","parere":"util","comentariu":"text liber"}`,
		`{"unealta":"server","parere":"text liber","parere":"util"}`,
		`{"unealta":"server","parere":"util","cuvant":"casă","cuvant":"casă"}`,
		`{"unealta":"server","parere":"util"} {}`,
	} {
		if r := configurat.trimiteFeedback(t.Context(), json.RawMessage(args)); r["isError"] != true {
			t.Errorf("feedback invalid acceptat %q: %+v", args, r)
		}
	}
	if !reflect.DeepEqual(primite, [][3]string{{"cauta_dex", "util", ""}}) {
		t.Fatalf("feedback trimis: %+v", primite)
	}
}

func TestTrimiteFeedbackEroareStocare(t *testing.T) {
	p := (&Public{}).CuFeedback(func(context.Context, string, string, string) error {
		return errors.New("detaliu intern")
	})
	r := p.trimiteFeedback(t.Context(), json.RawMessage(`{"unealta":"server","parere":"eroare"}`))
	b, err := json.Marshal(r)
	if err != nil || r["isError"] != true || strings.Contains(string(b), "detaliu intern") {
		t.Fatalf("eroare de stocare: %+v, %v", r, err)
	}
}

func TestFeedbackOptionalFaraDictionar(t *testing.T) {
	lista := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	apel := []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"trimite_feedback","arguments":{"unealta":"server","parere":"neclar"}}}`)
	p := NouPublic(nil, "test")
	if b := p.Proceseaza(t.Context(), lista); strings.Contains(string(b), "trimite_feedback") {
		t.Fatalf("unealta a apărut fără configurare: %s", b)
	}
	numar := 0
	configurat := p.CuFeedback(func(_ context.Context, unealta, parere, cuvant string) error {
		numar++
		if unealta != "server" || parere != "neclar" || cuvant != "" {
			t.Errorf("argumente: %q, %q, %q", unealta, parere, cuvant)
		}
		return nil
	})
	if b := configurat.Proceseaza(t.Context(), lista); !strings.Contains(string(b), `"name":"trimite_feedback"`) {
		t.Fatalf("unealta lipsește din listă: %s", b)
	}
	if b := configurat.Proceseaza(t.Context(), apel); !strings.Contains(string(b), `"structuredContent":{"inregistrat":true}`) || numar != 1 {
		t.Fatalf("apelul nu a înregistrat o singură părere: %s, număr %d", b, numar)
	}
}
