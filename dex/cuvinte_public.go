package dex

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
)

// CuvintePublic citește indexul construit separat de dicționarul de lucru.
type CuvintePublic struct{ db *sql.DB }

type RaspunsCuvantPublic struct {
	Cuvant    string        `json:"cuvant"`
	Leme      []LemaPublica `json:"leme"`
	SursaDOOM string        `json:"sursa_doom,omitempty"`
	Atribuire string        `json:"atribuire_dex,omitempty"`
	Licenta   string        `json:"licenta_dex,omitempty"`
	Limite    string        `json:"limite"`
	Trunchiat bool          `json:"trunchiat,omitempty"`
}

type LemaPublica struct {
	Forma     string             `json:"forma"`
	DOOM      []ArticolDOOM      `json:"doom,omitempty"`
	DEX       []DefinitiePublica `json:"dex,omitempty"`
	Forme     []FormaPublica     `json:"forme,omitempty"`
	Relatii   []LegaturaPublica  `json:"relatii,omitempty"`
	Trunchiat bool               `json:"trunchiat,omitempty"`
}

type FormaPublica struct {
	Text     string `json:"text"`
	Functie  string `json:"functie"`
	Varianta bool   `json:"varianta,omitempty"` // formă nerecomandată în dexonline
}

type LegaturaPublica struct {
	Arbore string `json:"arbore"`
	Sens   int64  `json:"sens"`
	Numar  string `json:"numar,omitempty"`
	Tip    string `json:"tip"`
	Tinta  string `json:"tinta"`
}

func DeschideCuvintePublic(cale string) (*CuvintePublic, error) {
	abs, err := filepath.Abs(cale)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", uriSQLite(abs, "mode=ro"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	var ok bool
	err = db.QueryRow(`SELECT (SELECT valoare FROM meta WHERE cheie='schema_cuvinte')='1'
 AND EXISTS(SELECT 1 FROM articol) AND EXISTS(SELECT 1 FROM forma)
 AND NOT EXISTS(SELECT 1 FROM sqlite_schema WHERE type IN ('table','view') AND name NOT IN
 ('meta','articol','lema','forma','functie','legatura','norma','norma_data','norma_idx','norma_content','norma_docsize','norma_config'))
 AND (SELECT count(*) FROM sqlite_schema WHERE type='table' AND name IN ('lema','functie','legatura','norma'))=4`).Scan(&ok)
	if err != nil || !ok {
		db.Close()
		return nil, errors.New("index de cuvinte incompatibil sau incomplet")
	}
	return &CuvintePublic{db}, nil
}

func (d *CuvintePublic) Close() error { return d.db.Close() }

// Cauta separă grafiile cu aceeași cheie. O formă flexionară identifică
// lema, iar la fiecare lemă articolele sunt grupate după grafia ei exactă.
func (d *CuvintePublic) Cauta(ctx context.Context, dict *DictionarPublic, cuvant string, sectiuni ...string) (RaspunsCuvantPublic, error) {
	vrea := func(s string) bool { return len(sectiuni) == 0 || slices.Contains(sectiuni, s) }
	r := RaspunsCuvantPublic{Cuvant: cuvant, Leme: []LemaPublica{}, Limite: "Absența unei intrări nu dovedește o greșeală."}
	if vrea("doom") {
		r.SursaDOOM = "DOOM 3, Institutul de Lingvistică „Iorgu Iordan – Alexandru Rosetti”, ediția tipărită 2021. Extragere automată. Accentul poate lipsi."
	}
	if vrea("forme") || vrea("relatii") {
		r.Limite += " Formele și relațiile provin din dexonline. Verifică sensul și norma separat."
	}
	cheie, norm := Cheie(cuvant), Normalizeaza(cuvant)
	if cheie == "" {
		return r, nil
	}
	rows, err := d.db.QueryContext(ctx, `SELECT titlu,min(prioritate) FROM (
 SELECT DISTINCT a.titlu, CASE WHEN a.norm=? THEN 0 ELSE 2 END prioritate FROM articol a WHERE a.cheie=?
 UNION ALL SELECT l.forma,CASE WHEN f.norm=? THEN 1 ELSE 3 END FROM forma f JOIN lema l ON l.id=f.lema WHERE f.cheie=?
 UNION ALL SELECT forma,0 FROM lema WHERE forma=?
 ) GROUP BY titlu ORDER BY 2,1 LIMIT 12`, norm, cheie, norm, cheie, norm)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	var titluri []string
	for rows.Next() {
		var t string
		var rang int
		if err := rows.Scan(&t, &rang); err != nil {
			return r, err
		}
		titluri = append(titluri, t)
	}
	if err := rows.Err(); err != nil {
		return r, err
	}
	if vrea("dex") {
		r.Atribuire = dict.atribuire
		r.Licenta = dict.licenta + " " + dict.conditii
		res, err := dict.Cauta(ctx, cuvant)
		if err != nil {
			return r, err
		}
		for _, a := range res.Definitii {
			titluri = append(titluri, a.Titlu)
		}
	}
	vazut := map[string]bool{}
	for _, t := range titluri {
		k := Normalizeaza(t)
		if vazut[k] {
			continue
		}
		vazut[k] = true
		l := LemaPublica{Forma: t}
		if vrea("doom") {
			l.DOOM, l.Trunchiat, err = citesteLista(ctx, d.db, 10, `SELECT titlu,text,pagina FROM articol WHERE norm=? ORDER BY pagina,rowid LIMIT ?`, []any{k}, func(v *ArticolDOOM) []any { return []any{&v.Titlu, &v.Text, &v.Pagina} })
			if err != nil {
				return r, err
			}
		}
		if vrea("dex") {
			res, err := dict.Cauta(ctx, t)
			if err != nil {
				return r, err
			}
			for _, a := range res.Definitii {
				if Normalizeaza(a.Titlu) == k {
					l.DEX = append(l.DEX, a)
				}
			}
			l.Trunchiat = l.Trunchiat || res.Trunchiat
		}
		var mai bool
		if vrea("forme") {
			l.Forme, mai, err = citesteLista(ctx, d.db, 32, `SELECT DISTINCT f.norm,coalesce(i.nume,''),f.recomandata=0 FROM lema l
 JOIN forma f ON f.lema=l.id LEFT JOIN functie i ON i.id=f.functie WHERE l.forma=?
 ORDER BY (f.norm=?) DESC,f.functie,f.norm LIMIT ?`, []any{t, norm}, func(v *FormaPublica) []any { return []any{&v.Text, &v.Functie, &v.Varianta} })
			if err != nil {
				return r, err
			}
			l.Trunchiat = l.Trunchiat || mai
		}
		if vrea("relatii") {
			l.Relatii, mai, err = citesteLista(ctx, d.db, 20, `SELECT DISTINCT g.arbore,g.sens,g.numar,
 CASE g.tip WHEN 1 THEN 'sinonim' WHEN 2 THEN 'antonim' WHEN 3 THEN 'diminutiv' WHEN 4 THEN 'augmentativ' END,g.tinta
 FROM lema l JOIN legatura g ON g.lema=l.id WHERE l.forma=? ORDER BY g.sens,g.tip,g.tinta LIMIT ?`, []any{t}, func(v *LegaturaPublica) []any { return []any{&v.Arbore, &v.Sens, &v.Numar, &v.Tip, &v.Tinta} })
			if err != nil {
				return r, err
			}
			l.Trunchiat = l.Trunchiat || mai
		}
		if len(l.DOOM)+len(l.DEX)+len(l.Forme)+len(l.Relatii) == 0 {
			continue
		}
		if len(r.Leme) == 5 {
			r.Trunchiat = true
			break
		}
		r.Leme = append(r.Leme, l)
	}
	return r, nil
}

func citesteLista[T any](ctx context.Context, db *sql.DB, max int, q string, args []any, campuri func(*T) []any) ([]T, bool, error) {
	rows, err := db.QueryContext(ctx, q, append(args, max+1)...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var rez []T
	for rows.Next() {
		if len(rez) == max {
			return rez, true, nil
		}
		var v T
		if err := rows.Scan(campuri(&v)...); err != nil {
			return nil, false, err
		}
		rez = append(rez, v)
	}
	return rez, false, rows.Err()
}
