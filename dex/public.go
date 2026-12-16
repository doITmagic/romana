package dex

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Baza publică are propria schemă. Nu copiem tabelele private pentru a le
// șterge ulterior: paginile eliberate ar putea păstra fragmente din ele.
const schemaPublica = `
CREATE TABLE meta(cheie TEXT PRIMARY KEY, valoare TEXT NOT NULL) WITHOUT ROWID;
INSERT INTO meta VALUES
 ('schema_publica','2'),
 ('licenta','GPL-2.0-or-later'),
 ('atribuire','Copyright © 2004-2026 dexonline — https://dexonline.ro'),
 ('conditii','https://dexonline.ro/license');
CREATE TABLE definition(
 source TEXT NOT NULL CHECK (source IN ('DEX ''96','DEX ''98')),
 lexicon TEXT NOT NULL,
 norm TEXT NOT NULL,
 cheie TEXT NOT NULL,
 text TEXT NOT NULL
);`

// ExportaPublic scrie o bază nouă cu definițiile permise și cuvintele lor
// titlu. Întoarce numărul definițiilor. Nu înlocuiește fișiere existente.
func ExportaPublic(ctx context.Context, sursa, destinatie string) (numar int, err error) {
	if _, err := os.Lstat(destinatie); err == nil {
		return 0, fmt.Errorf("dex: destinația %q: %w", destinatie, os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	d, err := Deschide(sursa)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, d.Close()) }()
	f, err := os.CreateTemp(filepath.Dir(destinatie), ".romana-public-*.sqlite")
	if err != nil {
		return 0, err
	}
	tmp := f.Name()
	defer func() {
		if e := os.Remove(tmp); e != nil {
			err = errors.Join(err, fmt.Errorf("dex: șterg fișierul temporar: %w", e))
		}
	}()
	if err := f.Close(); err != nil {
		return 0, err
	}
	abs, err := filepath.Abs(tmp)
	if err != nil {
		return 0, err
	}
	public, err := sql.Open("sqlite", uriSQLite(abs, "mode=rw"))
	if err != nil {
		return 0, err
	}
	n, err := d.scriePublic(ctx, public)
	if err = errors.Join(err, public.Close()); err != nil {
		return 0, fmt.Errorf("dex: export public: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	// Legătura apare atomic numai dacă destinația încă nu există.
	if err := os.Link(tmp, destinatie); err != nil {
		return 0, err
	}
	return n, nil
}

func (d *Dictionar) scriePublic(ctx context.Context, public *sql.DB) (numar int, err error) {
	rows, err := d.db.QueryContext(ctx, `
 SELECT s.short_name,d.lexicon,d.text FROM definition d
 JOIN source s ON s.id=d.source_id
 WHERE `+filtruLicenta+` AND s.short_name IN ('DEX ''96','DEX ''98')
 AND d.lexicon IS NOT NULL ORDER BY d.id`)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	tx, err := public.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() {
		if e := tx.Rollback(); e != nil && !errors.Is(e, sql.ErrTxDone) {
			err = errors.Join(err, e)
		}
	}()
	if _, err := tx.ExecContext(ctx, schemaPublica); err != nil {
		return 0, err
	}
	stmt, err := tx.PrepareContext(ctx, "INSERT INTO definition(source,lexicon,norm,cheie,text) VALUES(?,?,?,?,?)")
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, stmt.Close()) }()
	n := 0
	for rows.Next() {
		var sursa, titlu, text string
		if err := rows.Scan(&sursa, &titlu, &text); err != nil {
			return 0, err
		}
		titlu = strings.TrimSpace(titlu)
		text = strings.TrimSpace(textCurat(text))
		if titlu == "" || text == "" {
			continue
		}
		if _, err := stmt.ExecContext(ctx, sursa, titlu, Normalizeaza(titlu), Cheie(titlu), text); err != nil {
			return 0, err
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, errors.New("nicio definiție eligibilă pentru export")
	}
	if _, err := tx.ExecContext(ctx, `
 CREATE INDEX definition_norm ON definition(norm);
 CREATE INDEX definition_cheie ON definition(cheie);
 CREATE VIRTUAL TABLE cautare USING fts5(text,content='definition',tokenize='unicode61 remove_diacritics 2');
 INSERT INTO cautare(cautare) VALUES('rebuild');`); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}
