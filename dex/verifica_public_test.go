package dex

import (
	"database/sql"
	"testing"
)

// În dexonline, „variant” e numărul de ordine al formei într-o căsuță a
// paradigmei („mie”, „mi”, „îmi”), nu un semn că forma ar fi nerecomandată.
func TestStareFormaDupaRecomandare(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if _, err := db.ExecContext(ctx, `
 CREATE TABLE articol(titlu TEXT,norm TEXT,cheie TEXT,text TEXT,pagina INTEGER);
 CREATE TABLE lema(id INTEGER PRIMARY KEY,forma TEXT,descriere TEXT);
 CREATE TABLE functie(id INTEGER PRIMARY KEY,nume TEXT);
 CREATE TABLE forma(cheie TEXT,norm TEXT,lema INTEGER,functie INTEGER,varianta INTEGER,recomandata INTEGER);
 INSERT INTO articol VALUES('nici o','nici o','nici o','Articol de test',784);
 INSERT INTO lema VALUES(1,'eu',''),(2,'proba','');
 INSERT INTO functie VALUES(1,'Dativ'),(2,'Acuzativ');`); err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		norm                             string
		lema, functie, ordin, recomandat int
	}{
		{"mie", 1, 1, 0, 1}, {"îmi", 1, 1, 2, 1},
		{"probaseți", 2, 1, 1, 0},
		{"vă", 1, 2, 1, 0}, {"vă", 2, 2, 1, 1},
	} {
		if _, err := db.ExecContext(ctx, "INSERT INTO forma VALUES(?,?,?,?,?,?)", Cheie(f.norm), f.norm, f.lema, f.functie, f.ordin, f.recomandat); err != nil {
			t.Fatal(err)
		}
	}
	d := &CuvintePublic{db: db}
	for _, caz := range []struct {
		forma                 string
		exista, nerecomandata bool
	}{
		{"mie", true, false},
		{"Îmi", true, false},
		{"probaseți", true, true},
		{"vă", true, false}, // o singură interpretare recomandată ajunge
		{"nici o", true, false},
		{"xyzzy", false, false},
	} {
		exista, nerecomandata, err := d.StareForma(ctx, caz.forma)
		if err != nil || exista != caz.exista || nerecomandata != caz.nerecomandata {
			t.Errorf("%s: există %t, nerecomandată %t, eroare %v; aștept %t, %t", caz.forma, exista, nerecomandata, err, caz.exista, caz.nerecomandata)
		}
	}
	for forma, nerecomandata := range map[string]bool{"îmi": false, "probaseți": true} {
		r, err := d.Cauta(ctx, nil, forma, "forme")
		if err != nil || len(r.Leme) != 1 || r.Leme[0].Forme[0].Text != forma || r.Leme[0].Forme[0].Varianta != nerecomandata {
			t.Errorf("Cauta(%s): %+v, eroare %v", forma, r, err)
		}
	}
}
