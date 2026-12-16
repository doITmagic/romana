package dex

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCuvintePublic(t *testing.T) {
	_, src := importaTest(t, false)
	dir := t.TempDir()
	dest := filepath.Join(dir, "cuvinte.sqlite")
	ctx := t.Context()
	if d, err := DeschideCuvintePublic(src); err == nil {
		d.Close()
		t.Fatal("baza privată acceptată")
	}
	intrerupt := errors.New("import întrerupt")
	if err := ExportaCuvinte(ctx, src, dest, func(emit func(ArticolDOOM) error) error { return intrerupt }); !errors.Is(err, intrerupt) {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("publicare parțială")
	}
	adauga := func(emit func(ArticolDOOM) error) error {
		for _, a := range []ArticolDOOM{{"casă", "Articol inventat 1", 301}, {"casă", "Articol inventat 2", 301}, {"casa", "Verb inventat", 301}, {"cuvânt aparte", "Exemplu inventat", 310}} {
			if err := emit(a); err != nil {
				return err
			}
		}
		return nil
	}
	if err := ExportaCuvinte(ctx, src, dest, adauga, strings.NewReader("[[ancora sectiunea-1.2]] Semne\n\nExemplu cu cratimă.")); err != nil {
		t.Fatal(err)
	}
	if err := ExportaCuvinte(ctx, src, dest, adauga); !errors.Is(err, os.ErrExist) {
		t.Fatalf("suprascriere: %v", err)
	}
	d, err := DeschideCuvintePublic(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	norme, err := d.CautaNorme(ctx, "cratima", 2)
	if err != nil || len(norme) != 1 || norme[0].Sectiune != "1.2" {
		t.Fatalf("norme: %+v %v", norme, err)
	}
	pub := filepath.Join(dir, "dex-public.sqlite")
	if _, err := ExportaPublic(ctx, src, pub); err != nil {
		t.Fatal(err)
	}
	dex, err := DeschidePublic(pub)
	if err != nil {
		t.Fatal(err)
	}
	defer dex.Close()
	r, err := d.Cauta(ctx, dex, "case")
	if err != nil || len(r.Leme) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	l := r.Leme[0]
	doar, err := d.Cauta(ctx, dex, "case", "doom")
	if err != nil || len(doar.Leme) != 1 || len(doar.Leme[0].DOOM) != 2 || len(doar.Leme[0].Forme)+len(doar.Leme[0].DEX)+len(doar.Leme[0].Relatii) != 0 {
		t.Fatalf("selecție %+v %v", doar, err)
	}
	if l.Forma != "casă" || len(l.DOOM) != 2 || l.DOOM[0].Pagina != 301 || len(l.DEX) != 1 || len(l.Forme) == 0 || len(l.Relatii) != 1 || l.Relatii[0].Tip != "sinonim" {
		t.Fatalf("%+v", l)
	}
	r, err = d.Cauta(ctx, dex, "casa")
	if err != nil || len(r.Leme) != 2 {
		t.Fatalf("omonime %+v %v", r, err)
	}
	for _, l := range r.Leme {
		for _, a := range l.DOOM {
			if a.Titlu != l.Forma {
				t.Fatal("articol atribuit greșit")
			}
		}
	}
	r, err = d.Cauta(ctx, dex, "CUVANT APARTE")
	if err != nil || len(r.Leme) != 1 || len(r.Leme[0].DOOM) != 1 {
		t.Fatalf("expresie: %+v %v", r, err)
	}
	for _, q := range []string{"%", "*", "inexistent"} {
		r, err = d.Cauta(ctx, dex, q)
		if err != nil || len(r.Leme) != 0 {
			t.Fatalf("listare: %+v %v", r, err)
		}
	}
}
