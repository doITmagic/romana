package dex

import (
	"context"
	"encoding/json"
	"fmt"
)

// Sens este un nod din arborele original. Sursele descriu nodul, nu fiecare
// relație. Textul poate lipsi chiar dacă s-au păstrat legăturile.
type Sens struct {
	ID      int64     `json:"id"`
	Arbore  int64     `json:"arbore"`
	Titlu   string    `json:"titlu"`
	Parinte int64     `json:"parinte,omitempty"`
	Numar   string    `json:"numar,omitempty"`
	Tip     string    `json:"tip"`
	Text    string    `json:"text,omitempty"`
	Surse   []string  `json:"surse,omitempty"`
	Relatii []Relatie `json:"relatii,omitempty"`
}

// Relatie indică arborele destinație. Păstrăm titlul lui, inclusiv
// dezambiguizarea, fără a atribui relația tuturor sensurilor din acel arbore.
type Relatie struct {
	Tip       string `json:"tip"`
	Arbore    int64  `json:"arbore"`
	Descriere string `json:"descriere"`
}

const maxNoduri = 64

// CautaCuSensuri adaugă la cerere structura dexonline, în ordinea din export.
func (d *Dictionar) CautaCuSensuri(ctx context.Context, cuvant string) (Raspuns, error) {
	r, err := d.Cauta(ctx, cuvant)
	if err != nil {
		return r, err
	}
	for i := range r.Leme {
		if err := d.adaugaSensuri(ctx, &r.Leme[i]); err != nil {
			return r, fmt.Errorf("dex: sensuri: %w", err)
		}
	}
	return r, nil
}

// Folosim intrările lexemului exact, ca să nu amestecăm omonimele.
// Cele două agregări independente evită produsul dintre surse și relații.
func (d *Dictionar) adaugaSensuri(ctx context.Context, l *Lema) error {
	intrari := `SELECT entry_id FROM entry_lexeme WHERE lexeme_id=?`
	var cheie any = l.ID
	if l.ID == 0 {
		intrari = `SELECT ed.entry_id FROM definition d
 JOIN entry_definition ed ON ed.definition_id=d.id
 WHERE d.lexicon_cheie=? AND NOT EXISTS
 (SELECT 1 FROM entry_lexeme el WHERE el.entry_id=ed.entry_id)`
		cheie = Cheie(l.Forma)
	}
	rows, err := d.db.QueryContext(ctx, `
 WITH RECURSIVE arbori AS (
   SELECT tree_id, min(tree_rank) AS rang FROM tree_entry
   WHERE entry_id IN (`+intrari+`) GROUP BY tree_id
 ), utile(id,parinte) AS (
   SELECT m.id,m.parent_id FROM meaning m
   WHERE m.tree_id IN (SELECT tree_id FROM arbori)
     AND (coalesce(trim(m.text),'')<>'' OR EXISTS
       (SELECT 1 FROM relation r WHERE r.meaning_id=m.id))
   UNION
   SELECT p.id,p.parent_id FROM utile u JOIN meaning p ON p.id=u.parinte
 )
 SELECT m.id,m.tree_id,origine.description,m.parent_id,m.breadcrumb,m.kind,coalesce(m.text,''),
   (SELECT json_group_array(s.short_name ORDER BY ms.source_rank,s.id)
    FROM meaning_source ms JOIN source s ON s.id=ms.source_id
    WHERE ms.meaning_id=m.id),
   (SELECT json_group_array(json_object('tip',CASE r.kind
       WHEN 1 THEN 'sinonim' WHEN 2 THEN 'antonim' WHEN 3 THEN 'diminutiv'
       WHEN 4 THEN 'augmentativ' ELSE 'necunoscut' END,
       'arbore',t.id,'descriere',t.description) ORDER BY r.kind,t.description,t.id)
    FROM relation r JOIN tree t ON t.id=r.tree_id WHERE r.meaning_id=m.id)
 FROM utile u JOIN meaning m ON m.id=u.id JOIN arbori a ON a.tree_id=m.tree_id
 JOIN tree origine ON origine.id=m.tree_id
 ORDER BY a.rang,m.tree_id,m.position,m.id LIMIT ?`, cheie, maxNoduri+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	tipuri := [...]string{"sens", "etimologie", "exemplu", "comentariu", "diferențiere", "expresie"}
	for rows.Next() {
		if len(l.Sensuri) == maxNoduri {
			l.SensuriTrunchiate = true
			break
		}
		var s Sens
		var tip int
		var surse, relatii []byte
		if err := rows.Scan(&s.ID, &s.Arbore, &s.Titlu, &s.Parinte, &s.Numar, &tip, &s.Text, &surse, &relatii); err != nil {
			return err
		}
		s.Tip = "necunoscut"
		if tip >= 0 && tip < len(tipuri) {
			s.Tip = tipuri[tip]
		}
		if err := json.Unmarshal(surse, &s.Surse); err != nil {
			return err
		}
		if err := json.Unmarshal(relatii, &s.Relatii); err != nil {
			return err
		}
		l.Sensuri = append(l.Sensuri, s)
	}
	return rows.Err()
}
