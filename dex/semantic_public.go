package dex

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PotrivireSemantica este un indiciu contextual din dicționar.
type PotrivireSemantica struct {
	Titlu string `json:"titlu"`
	Text  string `json:"text"`
	Sursa string `json:"sursa"`
	Motiv string `json:"motiv"`
}

type pistaSemantica struct {
	forma string
	motiv string
}

// Semantica caută definiții după termen, lemele sale și sinonimele consemnate,
// apoi ordonează rezultatele după cuvintele comune cu fragmentul din jur.
func (d *CuvintePublic) Semantica(ctx context.Context, dict *DictionarPublic, termen, contextLocal string) ([]PotrivireSemantica, error) {
	if len(tokenuriSemantice(termen)) == 0 {
		return nil, nil
	}
	piste, antonime, err := d.pisteSemantice(ctx, termen, contextLocal)
	if err != nil {
		return nil, err
	}
	chei := make([][2]string, 0, len(piste))
	motive := make(map[string]string, len(piste))
	prioritati := make(map[string]int, len(piste))
	var expresii []string
	for i, p := range piste {
		cheie := Cheie(p.forma)
		chei = append(chei, [2]string{cheie, Normalizeaza(p.forma)})
		motive[cheie] = p.motiv
		prioritati[cheie] = i
		t := strings.Join(tokenuriSemantice(p.forma), " ")
		if len(expresii) < 8 && utf8.RuneCountInString(t) >= 3 {
			expresii = append(expresii, `"`+t+`"`)
		}
	}
	lista, err := json.Marshal(chei)
	if err != nil {
		return nil, err
	}
	definitii, _, err := citesteLista(ctx, dict.db, len(piste)*5, `
	 WITH chei AS (
	   SELECT json_extract(value,'$[0]') AS cheie,json_extract(value,'$[1]') AS norm FROM json_each(?)
	 ), potrivite AS (
	   SELECT d.lexicon,d.source,d.text,d.cheie,d.norm=c.norm AS exacta,
	          max(d.norm=c.norm) OVER (PARTITION BY d.cheie) AS are_exacta,
	          row_number() OVER (PARTITION BY d.cheie ORDER BY (d.norm=c.norm) DESC,d.source DESC,d.rowid) AS pozitie
	   FROM chei c CROSS JOIN definition d ON d.cheie=c.cheie
	   WHERE d.source IN ('DEX ''96','DEX ''98')
	 )
	 SELECT lexicon,source,text FROM potrivite WHERE pozitie<=5 AND (exacta=1 OR are_exacta=0)
	 ORDER BY pozitie,cheie LIMIT ?`, []any{string(lista)}, func(v *DefinitiePublica) []any {
		return []any{&v.Titlu, &v.Sursa, &v.Text}
	})
	if err != nil {
		return nil, err
	}
	indicii := indiciiSemantice(contextLocal, termen)
	type candidat struct {
		PotrivireSemantica
		puncte     int
		prioritate int
	}
	var candidati []candidat
	adauga := func(a DefinitiePublica, motiv string, prioritate int) {
		cheie := Cheie(a.Titlu)
		if antonime[cheie] && motive[cheie] == "" {
			return
		}
		potrivite := map[string]struct{}{}
		puncteTitlu := 0
		if len(indicii) > 0 {
			for _, cuvant := range tokenuriSemantice(a.Text) {
				if _, gasit := indicii[cuvant]; gasit {
					potrivite[cuvant] = struct{}{}
				}
			}
			titlu := map[string]struct{}{}
			for _, cuvant := range tokenuriSemantice(a.Titlu) {
				if _, gasit := indicii[cuvant]; gasit {
					titlu[cuvant] = struct{}{}
				}
			}
			puncteTitlu = 2 * len(titlu)
		}
		candidati = append(candidati, candidat{
			PotrivireSemantica: PotrivireSemantica{Titlu: a.Titlu, Text: fragmentSemantic(a.Text), Sursa: a.Sursa, Motiv: motiv},
			puncte:             len(potrivite) + puncteTitlu,
			prioritate:         prioritate,
		})
	}
	for _, a := range definitii {
		k := Cheie(a.Titlu)
		adauga(a, motive[k], prioritati[k])
	}
	if len(expresii) > 0 {
		fts, err := dict.citeste(ctx, `SELECT d.lexicon,d.source,d.text FROM cautare
		 JOIN definition d ON d.rowid=cautare.rowid
		 WHERE cautare MATCH ? AND d.source IN ('DEX ''96','DEX ''98')
		 ORDER BY rank,d.rowid LIMIT ?`, strings.Join(expresii, " OR "))
		if err != nil {
			return nil, err
		}
		for _, a := range fts.Definitii {
			if motive[Cheie(a.Titlu)] != "" {
				continue
			}
			text := " " + strings.Join(tokenuriSemantice(a.Text), " ") + " "
			for _, p := range piste {
				expresie := " " + strings.Join(tokenuriSemantice(p.forma), " ") + " "
				if strings.Contains(text, expresie) {
					adauga(a, fmt.Sprintf("Definiția conține „%s”. %s", p.forma, p.motiv), len(piste))
					break
				}
			}
		}
	}
	sort.SliceStable(candidati, func(i, j int) bool {
		a, b := candidati[i], candidati[j]
		if a.puncte != b.puncte {
			return a.puncte > b.puncte
		}
		return a.prioritate < b.prioritate
	})
	rezultat := make([]PotrivireSemantica, 0, 3)
	vazute := map[string]bool{}
	for _, a := range candidati {
		titlu := Normalizeaza(a.Titlu)
		if vazute[titlu] {
			continue
		}
		rezultat = append(rezultat, a.PotrivireSemantica)
		if len(rezultat) == 3 {
			break
		}
		vazute[titlu] = true
	}
	return rezultat, nil
}

func (d *CuvintePublic) pisteSemantice(ctx context.Context, termen, contextLocal string) ([]pistaSemantica, map[string]bool, error) {
	norm, cheie := Normalizeaza(termen), Cheie(termen)
	cuvinteContext := " " + strings.Join(separaCuvinteSemantice(Normalizeaza(contextLocal)), " ") + " "
	rows, err := d.db.QueryContext(ctx, `
	 WITH origini AS (
	   SELECT id,0 AS rang FROM lema WHERE forma=?
	   UNION ALL SELECT lema,CASE WHEN norm=? THEN 1 ELSE 2 END FROM forma WHERE cheie=?
	 ), distincte AS (
	   SELECT id,min(rang) AS rang FROM origini GROUP BY id
	 ), leme AS (
	   SELECT id FROM distincte WHERE rang<2 OR NOT EXISTS(SELECT 1 FROM distincte WHERE rang<2)
	   ORDER BY rang,id LIMIT 8
	 ), legaturi AS (
	   SELECT l.forma,g.arbore,g.sens,g.numar,g.tip,g.tinta,
	          instr(?, ' '||lower(CASE WHEN instr(g.tinta,' (')>0
	            THEN substr(g.tinta,1,instr(g.tinta,' (')-1) ELSE g.tinta END)||' ') > 0 AS in_context
	   FROM leme JOIN lema l USING(id) JOIN legatura g ON g.lema=l.id
	   WHERE g.tip IN (1,2)
	 ), pe_sens AS (
	   SELECT *,row_number() OVER (PARTITION BY tip,sens ORDER BY in_context DESC,tinta) AS parte FROM legaturi
	 ), selectate AS (
	   SELECT *,row_number() OVER (PARTITION BY tip ORDER BY in_context DESC,parte,sens,tinta) AS pozitie FROM pe_sens
	 ), piste AS (
	   SELECT l.forma,'' AS arbore,0 AS sens,'' AS numar,0 AS tip,'' AS tinta,0 AS pozitie
	   FROM leme JOIN lema l USING(id)
	   UNION ALL
	   SELECT forma,arbore,sens,numar,tip,tinta,pozitie FROM selectate WHERE pozitie<=12
	 )
	 SELECT forma,arbore,sens,numar,tip,tinta FROM piste ORDER BY tip,pozitie,forma`, norm, norm, cheie, cuvinteContext)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	piste := []pistaSemantica{{forma: norm, motiv: "Cuvântul căutat."}}
	vazute := map[string]bool{cheie: true}
	antonime := map[string]bool{}
	for rows.Next() {
		var forma, arbore, numar, tinta string
		var tip, sens int64
		if err := rows.Scan(&forma, &arbore, &sens, &numar, &tip, &tinta); err != nil {
			return nil, nil, err
		}
		motiv := "Lema formei căutate."
		if tip != 0 {
			forma, _, _ = strings.Cut(tinta, " (")
			if tip == 2 {
				antonime[Cheie(forma)] = true
				continue
			}
			if numar == "" {
				numar = fmt.Sprint(sens)
			}
			motiv = fmt.Sprintf("Relație de sinonim consemnată în dexonline, sensul %s din „%s”.", numar, arbore)
		}
		k := Cheie(forma)
		if k != "" && !vazute[k] {
			piste = append(piste, pistaSemantica{forma: forma, motiv: motiv})
			vazute[k] = true
		}
	}
	return piste, antonime, rows.Err()
}

func tokenuriSemantice(s string) []string {
	return separaCuvinteSemantice(Cheie(s))
}

func separaCuvinteSemantice(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

func indiciiSemantice(local, termen string) map[string]struct{} {
	indicii := map[string]struct{}{}
	for _, c := range tokenuriSemantice(local) {
		if utf8.RuneCountInString(c) > 2 {
			indicii[c] = struct{}{}
		}
	}
	for _, c := range tokenuriSemantice(termen) {
		delete(indicii, c)
	}
	for _, frecvent := range []string{"care", "este", "sunt", "din", "prin", "pentru", "fara", "intr", "unui", "unei", "mai"} {
		delete(indicii, frecvent)
	}
	return indicii
}

func fragmentSemantic(s string) string {
	const limita = 240
	if utf8.RuneCountInString(s) <= limita {
		return s
	}
	t := string([]rune(s)[:limita])
	if i := strings.LastIndexByte(t, ' '); i >= 0 {
		t = t[:i]
	}
	return t + "…"
}
