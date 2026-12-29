package dex

import (
	"context"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	trimitereGrafie = regexp.MustCompile(`^§[[:blank:]]*([0-9]+\.[0-9]+(?:\.[0-9]+)*)(?:[[:blank:]]+(?:pct\.[[:blank:]]+[0-9]+|[IVXLCDM]+(?:\.[0-9]+)?))?`)
	legaturaGrafie  = regexp.MustCompile(`^(?:[[:blank:]]*,[[:blank:]]*|[[:blank:]]+și[[:blank:]]+)`)
)

// SectiuniGrafie întoarce cel mult două titluri ale secțiunilor citate din
// DOOM 3. Fiecare sursă din șir este delimitată prin punct și virgulă.
func (d *CuvintePublic) SectiuniGrafie(ctx context.Context, sursa string) ([]string, error) {
	var titluri []string
	vazute := map[string]bool{}
	for fragment := range strings.SplitSeq(sursa, ";") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(fragment), "DOOM 3")
		if !ok {
			continue
		}
		rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), ","))
		for {
			m := trimitereGrafie.FindStringSubmatchIndex(rest)
			if m == nil {
				break
			}
			numar := rest[m[2]:m[3]]
			rest = rest[m[1]:]
			r, _ := utf8.DecodeRuneInString(rest)
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				break
			}
			if !vazute[numar] {
				vazute[numar] = true
				titlu, err := d.titluSectiuneGrafie(ctx, numar)
				if err != nil {
					return nil, err
				}
				if titlu != "" {
					titluri = append(titluri, titlu)
					if len(titluri) == 2 {
						return titluri, nil
					}
				}
			}
			m = legaturaGrafie.FindStringIndex(rest)
			if m == nil {
				break
			}
			rest = rest[m[1]:]
		}
	}
	return titluri, nil
}

func (d *CuvintePublic) titluSectiuneGrafie(ctx context.Context, numar string) (string, error) {
	parti := strings.SplitN(numar, ".", 3)
	ancora := parti[0] + "." + parti[1]
	prefix := numar + ". "
	const maxTitlu = 100
	randuri, err := d.db.QueryContext(ctx, `SELECT text FROM norma
 WHERE sectiune = ? AND text GLOB ? AND length(text) <= ? ORDER BY rowid`, ancora, prefix+"*", maxTitlu)
	if err != nil {
		return "", err
	}
	defer randuri.Close()
	for randuri.Next() {
		var text string
		if err := randuri.Scan(&text); err != nil {
			return "", err
		}
		titlu := strings.TrimPrefix(text, prefix)
		r, _ := utf8.DecodeRuneInString(titlu)
		// Subpunctele enumerate pot avea același număr. Căutăm o
		// formulare scurtă de titlu, cu majusculă și fără final de enunț.
		if unicode.IsUpper(r) && !strings.ContainsAny(titlu, ":;!?\r\n") && !strings.HasSuffix(titlu, ".") {
			return text, nil
		}
	}
	return "", randuri.Err()
}
