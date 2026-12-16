package dex

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
)

// DictionarPublic citește exclusiv exportul filtrat, fără acces la baza locală.
type DictionarPublic struct {
	db                           *sql.DB
	atribuire, licenta, conditii string
}

type DefinitiePublica struct {
	Titlu string `json:"titlu"`
	Sursa string `json:"sursa"`
	Text  string `json:"text"`
}

type RezultatPublic struct {
	Definitii []DefinitiePublica `json:"definitii"`
	Trunchiat bool               `json:"trunchiat,omitempty"`
	Atribuire string             `json:"atribuire"`
	Licenta   string             `json:"licenta"`
	Conditii  string             `json:"conditii"`
}

// DeschidePublic verifică formatul, sursele și atribuirea înainte de prima cerere.
func DeschidePublic(cale string) (*DictionarPublic, error) {
	abs, err := filepath.Abs(cale)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", uriSQLite(abs, "mode=ro"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	d := &DictionarPublic{db: db}
	var valid bool
	err = db.QueryRow(`SELECT
 (SELECT valoare FROM meta WHERE cheie='atribuire'),
 (SELECT valoare FROM meta WHERE cheie='licenta'),
 (SELECT valoare FROM meta WHERE cheie='conditii'),
 (SELECT valoare FROM meta WHERE cheie='schema_publica')='2'
 AND NOT EXISTS (SELECT 1 FROM sqlite_schema WHERE type IN ('table','view') AND name NOT IN
 ('definition','meta','cautare','cautare_data','cautare_idx','cautare_docsize','cautare_config'))
 AND EXISTS (SELECT 1 FROM cautare_idx)
 AND EXISTS (SELECT 1 FROM definition)
 AND NOT EXISTS (SELECT 1 FROM definition WHERE source IS NULL OR source NOT IN ('DEX ''96','DEX ''98')
 OR norm IS NULL OR cheie IS NULL OR lexicon IS NULL OR text IS NULL)`).Scan(&d.atribuire, &d.licenta, &d.conditii, &valid)
	if err != nil || !valid || d.atribuire == "" || d.licenta == "" || d.conditii == "" {
		db.Close()
		if err != nil {
			return nil, fmt.Errorf("dex: citirea exportului public: %w", err)
		}
		return nil, errors.New("dex: export public incompatibil sau incomplet")
	}
	return d, nil
}

func (d *DictionarPublic) Close() error { return d.db.Close() }

// Cauta caută doar după titlu și pune mai întâi potrivirile cu grafia cerută.
func (d *DictionarPublic) Cauta(ctx context.Context, cuvant string) (RezultatPublic, error) {
	cuvant = strings.TrimSpace(cuvant)
	return d.citeste(ctx, `SELECT lexicon,source,text FROM definition
 WHERE cheie=? AND source IN ('DEX ''96','DEX ''98')
 ORDER BY (norm=?) DESC,lexicon,source DESC,rowid LIMIT ?`, Cheie(cuvant), Normalizeaza(cuvant))
}

// CautaInDefinitii caută termenii în orice ordine. Operatorii FTS nu sunt
// interpretați dacă apar în cuvintele trimise de cititor.
func (d *DictionarPublic) CautaInDefinitii(ctx context.Context, text string) (RezultatPublic, error) {
	termeni := strings.FieldsFunc(Normalizeaza(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	if len(termeni) == 0 {
		return d.rezultat(), nil
	}
	for i, t := range termeni {
		termeni[i] = `"` + t + `"`
	}
	return d.citeste(ctx, `SELECT d.lexicon,d.source,d.text FROM cautare
 JOIN definition d ON d.rowid=cautare.rowid
 WHERE cautare MATCH ? AND d.source IN ('DEX ''96','DEX ''98')
 ORDER BY rank,d.rowid LIMIT ?`, strings.Join(termeni, " AND "))
}

func (d *DictionarPublic) rezultat() RezultatPublic {
	return RezultatPublic{Definitii: []DefinitiePublica{}, Atribuire: d.atribuire, Licenta: d.licenta, Conditii: d.conditii}
}

func (d *DictionarPublic) citeste(ctx context.Context, q string, args ...any) (RezultatPublic, error) {
	const limita = 10
	r := d.rezultat()
	rows, err := d.db.QueryContext(ctx, q, append(args, limita+1)...)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(r.Definitii) == limita {
			r.Trunchiat = true
			break
		}
		var v DefinitiePublica
		if err := rows.Scan(&v.Titlu, &v.Sursa, &v.Text); err != nil {
			return r, err
		}
		r.Definitii = append(r.Definitii, v)
	}
	return r, rows.Err()
}
