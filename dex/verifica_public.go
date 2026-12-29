package dex

import (
	"context"
)

// StareForma deosebește o grafie necunoscută de una pe care dexonline o are
// doar ca nerecomandată. O formă nerecomandată nu este automat o greșeală.
// Coloana „varianta” nu contează aici: e numărul de ordine al formei în
// căsuța paradigmei, de exemplu „mie”, „mi”, „îmi”.
func (d *CuvintePublic) StareForma(ctx context.Context, s string) (exista, nerecomandata bool, err error) {
	norm := Normalizeaza(s)
	var v int
	err = d.db.QueryRowContext(ctx, `SELECT coalesce(
 (SELECT min(recomandata=0) FROM forma WHERE cheie=? AND norm=?),
 (SELECT 0 FROM articol WHERE norm=? LIMIT 1),-1)`, Cheie(norm), norm, norm).Scan(&v)
	return v >= 0, v == 1, err
}

func (d *CuvintePublic) Sugestii(ctx context.Context, s string, maxim int) ([]string, error) {
	if maxim <= 0 {
		return nil, nil
	}
	norm := Normalizeaza(s)
	rows, err := d.db.QueryContext(ctx, `SELECT norm FROM forma WHERE cheie=? AND norm<>?
 UNION SELECT norm FROM articol WHERE cheie=? AND norm<>? ORDER BY norm LIMIT ?`, Cheie(norm), norm, Cheie(norm), norm, maxim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var r []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		r = append(r, t)
	}
	return r, rows.Err()
}
