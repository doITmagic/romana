package dex

import (
	"context"
	"database/sql"
	"encoding/json"
)

// GrafiiAtestate verifică în lot grafii exacte, inclusiv grupuri. Cheia fără
// diacritice restrânge căutarea în index, dar nu ține loc de potrivire.
func (d *CuvintePublic) GrafiiAtestate(ctx context.Context, dict *DictionarPublic, grafii []string) (map[string]bool, error) {
	type pereche struct{ Norm, Cheie string }
	lista := make([]pereche, 0, len(grafii))
	for _, s := range grafii {
		lista = append(lista, pereche{Normalizeaza(s), Cheie(s)})
	}
	b, err := json.Marshal(lista)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, q := range []struct {
		db  *sql.DB
		sql string
	}{
		{dict.db, `SELECT value->>'Norm' FROM json_each(?) j WHERE EXISTS
 (SELECT 1 FROM definition WHERE norm=j.value->>'Norm')`},
		{d.db, `SELECT value->>'Norm' FROM json_each(?) j WHERE EXISTS
 (SELECT 1 FROM articol WHERE norm=j.value->>'Norm') OR EXISTS
 (SELECT 1 FROM forma WHERE cheie=j.value->>'Cheie' AND norm=j.value->>'Norm')`},
	} {
		rows, err := q.db.QueryContext(ctx, q.sql, string(b))
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				rows.Close()
				return nil, err
			}
			out[s] = true
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}
