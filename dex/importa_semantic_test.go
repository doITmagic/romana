package dex

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/doITmagic/romana/dex/dextest"
)

func TestImportaSemantica(t *testing.T) {
	cale := filepath.Join(t.TempDir(), "dex.sqlite")
	if _, err := Importa(context.Background(), strings.NewReader(dextest.Export()), cale); err != nil {
		t.Fatal(err)
	}
	d, err := Deschide(cale)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	for _, caz := range []struct {
		interogare string
		vrea       int
	}{
		{"SELECT count(*) FROM tree WHERE id=101 AND description='casă'", 1},
		{"SELECT count(*) FROM tree WHERE id=104", 0},
		{"SELECT count(*) FROM tree_entry WHERE tree_id=101 AND entry_id=10 AND tree_rank=2 AND entry_rank=4", 1},
		{"SELECT count(*) FROM tree_entry WHERE tree_id=103 AND entry_id=41", 1},
		{"SELECT count(*) FROM tree_entry WHERE tree_id=999 OR entry_id=999", 0},
		{"SELECT count(*) FROM tree_entry WHERE tree_id=104", 0},
		{"SELECT count(*) FROM meaning WHERE id IN (1009,1010,1011,1012,1013,1014)", 0},
		{"SELECT count(*) FROM meaning WHERE id=1002 AND parent_id=1001 AND kind=0 AND position=2 AND breadcrumb='1.1.'", 1},
		{"SELECT count(*) FROM meaning_source WHERE meaning_id=1001 AND source_id=1 AND meaning_rank=3 AND source_rank=5", 1},
		{"SELECT count(*) FROM meaning_source WHERE meaning_id=999 OR source_id IN (45,999)", 0},
		{"SELECT count(*) FROM meaning_source WHERE meaning_id=1003", 2},
		{"SELECT count(*) FROM relation WHERE meaning_id=1001 AND tree_id=102 AND kind=1", 1},
		{"SELECT count(*) FROM relation WHERE meaning_id=999 OR tree_id=999", 0},
		{"SELECT count(*) FROM relation WHERE meaning_id=1014 OR tree_id=104", 0},
	} {
		var got int
		if err := d.db.QueryRow(caz.interogare).Scan(&got); err != nil || got != caz.vrea {
			t.Errorf("%s: rezultat %d, eroare %v; vreau %d", caz.interogare, got, err, caz.vrea)
		}
	}
	for id := 1001; id <= 1008; id++ {
		var got sql.NullString
		err := d.db.QueryRow("SELECT text FROM meaning WHERE id=?", id).Scan(&got)
		if err != nil || got.Valid != (id <= 1002) {
			t.Errorf("sens %d: text valid=%t, eroare %v", id, got.Valid, err)
		}
	}
}

func TestSensMixtAtestat(t *testing.T) {
	for _, c := range []struct {
		text string
		vrea bool
	}{
		{"@Clădire@ de locuit", true},
		{"@Clădire@ {{ascuns/3}}de locuit", true},
		{"Clădire de locuit cu text suplimentar", false},
		{"Formă veche pentru a voi.", false},
	} {
		cale := filepath.Join(t.TempDir(), "dex.sqlite")
		dump := strings.Replace(dextest.Export(), "SENS-MIXT-RESTRICTIONAT", c.text, 1)
		if _, err := Importa(t.Context(), strings.NewReader(dump), cale); err != nil {
			t.Fatal(err)
		}
		d, err := Deschide(cale)
		if err != nil {
			t.Fatal(err)
		}
		var valid bool
		var text sql.NullString
		err = d.db.QueryRow("SELECT text FROM meaning WHERE id=1003").Scan(&text)
		valid = text.Valid
		if valid && text.String != "Clădire de locuit" {
			t.Errorf("text neconfirmat: %q", text.String)
		}
		d.Close()
		if err != nil || valid != c.vrea {
			t.Errorf("%q: %v, %v", c.text, valid, err)
		}
	}
}
