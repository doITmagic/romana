package dex

import (
	"context"
	"database/sql"
	"slices"
	"testing"
)

func TestSensuriOmonime(t *testing.T) {
	d, cale := importaTest(t, false)
	db, err := sql.Open("sqlite", uriSQLite(cale, "mode=rw"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
 INSERT INTO tree(id,description,status) VALUES (71001,'piano (muzică)',0),(71002,'încet (intensitate)',0),(71003,'zi-lumină',0);
 INSERT INTO tree_entry(tree_id,entry_id,tree_rank,entry_rank) VALUES (71001,91,1,1),(71003,41,1,1);
 INSERT INTO meaning(id,parent_id,kind,tree_id,text,position,breadcrumb) VALUES
 (72002,72001,2,71001,'Exemplu inventat.',2,'1.1'),
 (72001,0,0,71001,'Sens de test.',1,'1'),
 (72003,0,0,71003,NULL,1,'1');
 INSERT INTO meaning_source(meaning_id,source_id,meaning_rank,source_rank) VALUES (72001,1,1,1),(72002,7,1,1);
 INSERT INTO relation(meaning_id,tree_id,kind) VALUES (72001,71002,1),(72003,71001,2);`)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	simplu, err := d.Cauta(ctx, "piano")
	if err != nil || len(simplu.Leme) != 2 || len(simplu.Leme[0].Sensuri) != 0 {
		t.Fatalf("implicit: %+v %v", simplu, err)
	}
	r, err := d.CautaCuSensuri(ctx, "piano")
	if err != nil || len(r.Leme) != 2 {
		t.Fatalf("%+v %v", r, err)
	}
	for _, l := range r.Leme {
		if l.ID != 12 {
			if len(l.Sensuri) != 0 {
				t.Errorf("sens atribuit altui omonim: %+v", l)
			}
			continue
		}
		s := l.Sensuri
		if len(s) != 2 || s[0].ID != 72001 || s[0].Titlu != "piano (muzică)" || s[0].Text != "Sens de test." || !slices.Equal(s[0].Surse, []string{"DEX '98"}) || s[1].Parinte != s[0].ID || s[1].Tip != "exemplu" || len(s[1].Relatii) != 0 {
			t.Fatalf("ierarhie: %+v", s)
		}
		if !slices.Equal(s[0].Relatii, []Relatie{{Tip: "sinonim", Arbore: 71002, Descriere: "încet (intensitate)"}}) {
			t.Errorf("relații: %+v", s)
		}
	}
	r, err = d.CautaCuSensuri(ctx, "zi-lumină")
	if err != nil || len(r.Leme) != 1 || len(r.Leme[0].Sensuri) != 1 || r.Leme[0].Sensuri[0].Text != "" || len(r.Leme[0].Sensuri[0].Relatii) != 1 || r.Leme[0].Sensuri[0].Relatii[0].Tip != "antonim" {
		t.Fatalf("fără lexem: %+v %v", r, err)
	}
	_, err = db.Exec(`WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<?)
	 INSERT INTO meaning(id,parent_id,kind,tree_id,text,position,breadcrumb)
	 SELECT 73000+i,0,0,71001,'Sens inventat',2+i,'' FROM n`, maxNoduri)
	if err != nil {
		t.Fatal(err)
	}
	r, err = d.CautaCuSensuri(ctx, "piano")
	if err != nil || len(r.Leme) != 2 || !r.Leme[0].SensuriTrunchiate || len(r.Leme[0].Sensuri) != maxNoduri || r.Leme[1].SensuriTrunchiate {
		t.Fatalf("limită per lemă: %v %+v", err, r)
	}
}

func TestSensuriBazaReala(t *testing.T) {
	d := deschideBazaReala(t)
	r, err := d.CautaCuSensuri(context.Background(), "case")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range r.Leme {
		if l.Forma != "casă" {
			continue
		}
		for _, s := range l.Sensuri {
			for _, rel := range s.Relatii {
				if s.Tip == "sens" && s.ID > 0 && rel.Tip == "sinonim" && rel.Arbore > 0 && rel.Descriere != "" {
					return
				}
			}
		}
	}
	t.Fatal("lipsește legătura dintre forma flexionată, lemă, sens și arborele sinonim")
}

func TestSensuriFaraNoduriGoale(t *testing.T) {
	d, _ := importaTest(t, false)
	r, err := d.CautaCuSensuri(t.Context(), "case")
	if err != nil || len(r.Leme) != 1 || len(r.Leme[0].Sensuri) != 2 {
		t.Fatalf("noduri fără text și fără legături: %+v %v", r, err)
	}
}
