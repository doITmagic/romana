package dex

import (
	"context"
	"path/filepath"
	"testing"
)

func TestCautaPublic(t *testing.T) {
	_, src := importaTest(t, false)
	if d, err := DeschidePublic(src); err == nil {
		d.Close()
		t.Fatal("baza locală acceptată ca export public")
	}
	dst := filepath.Join(t.TempDir(), "public.sqlite")
	ctx := context.Background()
	if _, err := ExportaPublic(ctx, src, dst); err != nil {
		t.Fatal(err)
	}
	d, err := DeschidePublic(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, c := range []string{"CASĂ", "casa"} {
		r, err := d.Cauta(ctx, c)
		if err != nil || len(r.Definitii) != 1 || r.Definitii[0].Sursa != "DEX '98" || r.Definitii[0].Titlu != "casă" || r.Atribuire == "" || r.Licenta == "" || r.Conditii == "" {
			t.Fatalf("%+v %v", r, err)
		}
	}
	for _, c := range []string{"dejivra", "%", "' OR 1=1 --", "case"} {
		r, err := d.Cauta(ctx, c)
		if err != nil || len(r.Definitii) != 0 {
			t.Errorf("%q: %+v %v", c, r, err)
		}
	}
	ctx, stop := context.WithCancel(ctx)
	stop()
	if _, err := d.Cauta(ctx, "casă"); err == nil {
		t.Fatal("context anulat ignorat")
	}
}

func TestCautaInDefinitii(t *testing.T) {
	_, src := importaTest(t, false)
	dst := filepath.Join(t.TempDir(), "public.sqlite")
	if _, err := ExportaPublic(t.Context(), src, dst); err != nil {
		t.Fatal(err)
	}
	d, err := DeschidePublic(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, c := range []struct {
		q string
		n int
	}{
		{"locuit cladire", 1}, {"Clădire de locuit", 1}, {"clădire planetă", 0}, {"DOOM3-UNIC", 0}, {"*()", 0}, {"clădire OR locuit", 0},
	} {
		r, err := d.CautaInDefinitii(t.Context(), c.q)
		if err != nil || len(r.Definitii) != c.n || c.n > 0 && r.Definitii[0].Titlu != "casă" {
			t.Errorf("%q: %+v %v", c.q, r, err)
		}
	}
}
