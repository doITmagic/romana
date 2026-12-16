package dex

import (
	"bufio"
	"context"
	"database/sql"
	"io"
	"strings"
	"unicode"
)

type NormaDOOM struct {
	Sectiune string `json:"sectiune"`
	Text     string `json:"text"`
}

// scrieNorme citește paragrafele studiului introductiv cu ancorele originale.
func scrieNorme(ctx context.Context, tx *sql.Tx, r io.Reader) error {
	sectiune := "Preambul"
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		s := strings.TrimSpace(sc.Text())
		if dupa, ok := strings.CutPrefix(s, "[[ancora sectiunea-"); ok {
			if nr, rest, ok := strings.Cut(dupa, "]]"); ok {
				sectiune = nr
				s = strings.TrimSpace(rest)
			}
		}
		if s == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO norma VALUES(?,?)", sectiune, s); err != nil {
			return err
		}
	}
	return sc.Err()
}

// CautaNorme oferă fragmente scurte, însoțite de numărul secțiunii.
func (d *CuvintePublic) CautaNorme(ctx context.Context, q string, maxim int) ([]NormaDOOM, error) {
	if maxim <= 0 {
		maxim = 3
	}
	termeni := strings.FieldsFunc(Normalizeaza(q), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	if len(termeni) == 0 {
		return []NormaDOOM{}, nil
	}
	for i, s := range termeni {
		termeni[i] = `"` + s + `"`
	}
	norme, _, err := citesteLista(ctx, d.db, min(maxim, 5), `SELECT sectiune,snippet(norma,1,'','','…',48)
 FROM norma WHERE norma MATCH ? ORDER BY rank,rowid LIMIT ?`, []any{strings.Join(termeni, " AND ")}, func(n *NormaDOOM) []any { return []any{&n.Sectiune, &n.Text} })
	if norme == nil {
		norme = []NormaDOOM{}
	}
	return norme, err
}
