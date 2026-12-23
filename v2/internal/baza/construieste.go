// Package baza construiește și citește baza de date a serviciului: formele, definițiile și sensurile
// din exportul oficial dexonline, plus articolele DOOM 3, întregi.
package baza

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

// Din export rămâne tot ce ține de dicționar. Subtitrările, paginile adunate de pe alte site-uri,
// indexul de căutare în text și datele site-ului nu se copiază.
var pasi = []string{
	// frecventa: cât de des e folosit cuvântul în textele românești, între 0 și 1, după dexonline.
	`CREATE TABLE lexem(id INTEGER PRIMARY KEY, lema TEXT NOT NULL, tip TEXT, frecventa REAL NOT NULL DEFAULT 0)`,
	`INSERT INTO lexem SELECT id, formNoAccent, modelType, coalesce(frequency, 0) FROM dex.Lexeme`,
	`CREATE TABLE flexiune(id INTEGER PRIMARY KEY, descriere TEXT, tip TEXT, gen INT, numar INT, caz INT, articol INT)`,
	`INSERT INTO flexiune SELECT id, description, modelType, gender, number, "case", article FROM dex.Inflection`,
	`CREATE TABLE forma(forma TEXT NOT NULL, lexem INT, flexiune INT, recomandat INT, lipit INT)`,
	`INSERT INTO forma SELECT DISTINCT formNoAccent, lexemeId, inflectionId, recommended, (apheresis OR apocope) FROM dex.InflectedForm`,
	`CREATE TABLE intrare_lexem(lexem INT, intrare INT, rang INT)`,
	`INSERT INTO intrare_lexem SELECT lexemeId, entryId, entryRank FROM dex.EntryLexeme`,
	`CREATE TABLE sursa(id INTEGER PRIMARY KEY, nume TEXT, titlu TEXT, ordine INT)`,
	`INSERT INTO sursa SELECT id, shortName, name, displayOrder FROM dex.Source`,
	`CREATE TABLE definitie(id INTEGER PRIMARY KEY, sursa INT, text TEXT)`,
	`INSERT INTO definitie SELECT id, sourceId, internalRep FROM dex.Definition WHERE status = 0 AND length(internalRep) > 0`,
	`CREATE TABLE intrare_definitie(intrare INT, definitie INT, rang INT)`,
	`INSERT INTO intrare_definitie SELECT ed.entryId, ed.definitionId, ed.definitionRank FROM dex.EntryDefinition ed JOIN definitie d ON d.id = ed.definitionId`,
	`CREATE TABLE sens(intrare INT, ordine INT, tip INT, numar TEXT, text TEXT)`,
	`INSERT INTO sens SELECT te.entryId, m.displayOrder, m.type, m.breadcrumb, m.internalRep FROM dex.Meaning m JOIN dex.TreeEntry te ON te.treeId = m.treeId WHERE length(m.internalRep) > 0`,
	`CREATE TABLE doom(id INTEGER PRIMARY KEY, titlu TEXT, text TEXT)`,
	`INSERT INTO doom SELECT id, titlu, text FROM d3.doom3 ORDER BY id`,
	`CREATE INDEX ix_lexem ON lexem(lema)`,
	`CREATE INDEX ix_forma ON forma(forma)`,
	`CREATE INDEX ix_forma_lexem ON forma(lexem)`,
	`CREATE INDEX ix_intrare_lexem ON intrare_lexem(lexem)`,
	`CREATE INDEX ix_intrare_definitie ON intrare_definitie(intrare)`,
	`CREATE INDEX ix_sens ON sens(intrare)`,
}

// Construieste face baza serviciului din copia SQLite a exportului dexonline și din baza DOOM 3.
// Sursele se deschid doar pentru citire; fișierul nou îl înlocuiește pe cel vechi numai la sfârșit.
func Construieste(dex, doom3, iesire string) (err error) {
	for _, f := range []string{dex, doom3} {
		if _, err := os.Stat(f); err != nil {
			return err
		}
	}
	temp := iesire + ".nou"
	if err := os.Remove(temp); err != nil && !os.IsNotExist(err) {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+temp+"?_pragma=journal_mode(off)&_pragma=synchronous(off)")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }() // a doua închidere nu face nimic
	db.SetMaxOpenConns(1)
	for nume, cale := range map[string]string{"dex": dex, "d3": doom3} {
		if _, err := db.Exec("ATTACH DATABASE ? AS "+nume, "file:"+cale+"?mode=ro"); err != nil {
			return fmt.Errorf("%s: %w", nume, err)
		}
	}
	for _, p := range pasi {
		if _, err := db.Exec(p); err != nil {
			return fmt.Errorf("%s: %w", strings.SplitN(p, "(", 2)[0], err)
		}
	}
	if err := db.Close(); err != nil {
		return err
	}
	return os.Rename(temp, iesire)
}
