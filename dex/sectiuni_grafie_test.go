package dex

import (
	"database/sql"
	"slices"
	"strings"
	"testing"
)

func TestSectiuniGrafie(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.ExecContext(ctx, "CREATE VIRTUAL TABLE norma USING fts5(sectiune UNINDEXED, text)"); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	text := `[[ancora sectiunea-1.20]] 1.2.3. Ancoră greșită
[[ancora sectiunea-1.2]] O explicație care menționează 1.2.3. Fragmente
1.2.3.1. Altă secțiune
1.2.3. enumerare dintr-un paragraf:
1.2.3. ` + strings.Repeat("Un paragraf prea lung. ", 10) + `
1.2.3. Încadrarea textului
1.2.6. Așezarea simbolurilor
1.2.8. Model suplimentar
[[ancora sectiunea-1.1]] 1.1.3.2. Literele unui exemplu`
	if err := scrieNorme(ctx, tx, strings.NewReader(text)); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	d := &CuvintePublic{db: db}
	for _, caz := range []struct {
		nume, sursa string
		titluri     []string
	}{
		{"surse mixte", "ghid gov-md §1.2.8; DOOM 3 §1.2.3 pct. 4 și §1.2.6 I", []string{"1.2.3. Încadrarea textului", "1.2.6. Așezarea simbolurilor"}},
		{"patru niveluri", "ghid gov-md §2.1.3 și §2.1.5; DOOM 3 §1.1.3.2", []string{"1.1.3.2. Literele unui exemplu"}},
		{"virgulă înainte de paragraf", "DOOM 3, §1.2.3", []string{"1.2.3. Încadrarea textului"}},
		{"ghid diferit", "ghid gov-md §1.2.3 și §1.2.6; ÎOOP6 §1.1.3.2", nil},
		{"ghid după DOOM", "DOOM 3 §1.2.3, ghid gov-md §1.2.6; ÎOOP6 §1.2.8", []string{"1.2.3. Încadrarea textului"}},
		{"referință fără secțiune", "DOOM 3, s.v. simbol; ghid gov-md §1.2.3", nil},
		{"citare indirectă", "ghid despre DOOM 3 §1.2.3", nil},
		{"referință inexistentă", "DOOM 3 §1.2.4", nil},
		{"limită și duplicate", "DOOM 3 §1.2.3, §1.2.3, §1.2.6 și §1.2.8", []string{"1.2.3. Încadrarea textului", "1.2.6. Așezarea simbolurilor"}},
	} {
		t.Run(caz.nume, func(t *testing.T) {
			got, err := d.SectiuniGrafie(ctx, caz.sursa)
			if err != nil || !slices.Equal(got, caz.titluri) {
				t.Fatalf("titluri %q, eroare %v, așteptate %q", got, err, caz.titluri)
			}
		})
	}
}
