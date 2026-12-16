package dex

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ArticolDOOM păstrează textul unei singure intrări și pagina ediției tipărite.
type ArticolDOOM struct {
	Titlu  string `json:"titlu"`
	Text   string `json:"text"`
	Pagina int    `json:"pagina"`
}

// Copiem numai câmpurile necesare identificării formei și relațiilor.
// Nu importăm aici PDF-ul, definițiile surselor sau fragmentele trunchiate.
const schemaCuvinte = `
 CREATE TABLE meta(cheie TEXT PRIMARY KEY,valoare TEXT NOT NULL);
 INSERT INTO meta VALUES('schema_cuvinte','1');
 CREATE TABLE articol(titlu TEXT,norm TEXT,cheie TEXT,text TEXT,pagina INTEGER);
 CREATE TABLE lema(id INTEGER PRIMARY KEY,forma TEXT,descriere TEXT);
 INSERT INTO lema SELECT id,form,coalesce(description,'') FROM local.lexeme;
 CREATE INDEX lema_forma ON lema(forma);
 CREATE VIRTUAL TABLE norma USING fts5(sectiune UNINDEXED,text,tokenize='unicode61 remove_diacritics 2');
 CREATE TABLE functie(id INTEGER PRIMARY KEY,nume TEXT);
 INSERT INTO functie SELECT id,description FROM local.inflection;
 CREATE TABLE forma(cheie TEXT,norm TEXT,lema INTEGER,functie INTEGER,varianta INTEGER,recomandata INTEGER,
  PRIMARY KEY(cheie,norm,lema,functie)) WITHOUT ROWID;
 INSERT INTO forma SELECT cheie,norm,lexeme_id,inflection_id,variant,recommended FROM local.form;
 CREATE INDEX forma_lema ON forma(lema,functie);
 CREATE TABLE legatura(lema INTEGER,arbore TEXT,sens INTEGER,numar TEXT,tip INTEGER,tinta TEXT);
 INSERT INTO legatura SELECT DISTINCT el.lexeme_id,t.description,m.id,m.breadcrumb,r.kind,d.description
 FROM local.relation r JOIN local.meaning m ON m.id=r.meaning_id
 JOIN local.tree t ON t.id=m.tree_id JOIN local.tree d ON d.id=r.tree_id
 JOIN local.tree_entry te ON te.tree_id=t.id JOIN local.entry_lexeme el ON el.entry_id=te.entry_id
 WHERE m.kind=0 AND r.kind BETWEEN 1 AND 4 AND t.status=0 AND d.status=0;
 CREATE INDEX legatura_lema ON legatura(lema,sens,tip,tinta);`

// ExportaCuvinte construiește atomic indexul pentru consultări punctuale.
// Funcția de citire trebuie să întoarcă eroare dacă sursa este incompletă.
func ExportaCuvinte(ctx context.Context, sursa, destinatie string, citeste func(func(ArticolDOOM) error) error, norme ...io.Reader) (err error) {
	if _, err := os.Lstat(destinatie); err == nil {
		return os.ErrExist
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	abs, err := filepath.Abs(sursa)
	if err != nil {
		return err
	}
	d, err := Deschide(abs)
	if err != nil {
		return err
	}
	if err = d.Close(); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(destinatie), ".romana-cuvinte-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() { err = errors.Join(err, os.Remove(tmp)) }()
	if err = f.Close(); err != nil {
		return err
	}
	cale, err := filepath.Abs(tmp)
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uriSQLite(cale, "mode=rw"))
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	if _, err = db.ExecContext(ctx, "ATTACH DATABASE ? AS local", uriSQLite(abs, "mode=ro")); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, schemaCuvinte); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, "INSERT INTO articol VALUES(?,?,?,?,?)")
	if err != nil {
		return err
	}
	defer stmt.Close()
	n := 0
	err = citeste(func(a ArticolDOOM) error {
		a.Titlu = strings.TrimSpace(a.Titlu)
		a.Text = strings.TrimSpace(a.Text)
		if a.Titlu == "" || a.Text == "" || a.Pagina < 215 || a.Pagina > 1140 {
			return fmt.Errorf("articol DOOM invalid la pagina %d", a.Pagina)
		}
		if _, err := stmt.ExecContext(ctx, a.Titlu, Normalizeaza(a.Titlu), Cheie(a.Titlu), a.Text, a.Pagina); err != nil {
			return err
		}
		n++
		return nil
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("lipsesc articolele DOOM")
	}
	for _, r := range norme {
		if err := scrieNorme(ctx, tx, r); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "CREATE INDEX articol_cheie ON articol(cheie,norm); CREATE INDEX articol_norm ON articol(norm)"); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if err = db.Close(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Link(tmp, destinatie)
}
