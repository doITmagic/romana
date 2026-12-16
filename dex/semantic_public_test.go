package dex

import (
	"database/sql"
	"strings"
	"testing"
)

func TestSemanticaPublica(t *testing.T) {
	cuvinte := bazaSemanticaTest(t, `
	 CREATE TABLE lema(id INTEGER PRIMARY KEY, forma TEXT);
	 CREATE TABLE forma(cheie TEXT,norm TEXT,lema INTEGER);
	 CREATE TABLE legatura(lema INTEGER,arbore TEXT,sens INTEGER,numar TEXT,tip INTEGER,tinta TEXT);
	 INSERT INTO lema VALUES (1,'văluritor');
	 INSERT INTO forma VALUES ('valuritorul','văluritorul',1);
	 INSERT INTO legatura VALUES
	  (1,'văluritor (construcție)',5,'1',1,'arcadă (construcție)'),
	  (1,'văluritor (muzică)',6,'2',1,'refren'),
	  (1,'văluritor (muzică)',6,'2',1,'ecou'),
	  (1,'văluritor (muzică)',6,'2',2,'tăcere');`)
	public := bazaSemanticaTest(t, schemaPublica+`
	 INSERT INTO definition VALUES
	  ('DEX ''98','arcadă','arcadă','arcada','Deschidere boltită în zidul fațadei.'),
	  ('DEX ''98','arcada','arcada','arcada','Altă grafie, cu un exercițiu vocal în context.'),
	  ('DEX ''96','refren','refren','refren','Fragment scurt repetat într-un cântec.'),
	  ('DEX ''98','ecou','ecou','ecou','Vocal, vocal, vocal.'),
	  ('DEX ''98','lecție','lecție','lectie','Un refren poate organiza exercițiul vocal.'),
	  ('DEX ''98','tăcere','tăcere','tacere','Absența unui refren în cântec ori în exercițiul vocal.');
	 CREATE VIRTUAL TABLE cautare USING fts5(text,content='definition',tokenize='unicode61 remove_diacritics 2');
	 INSERT INTO cautare(cautare) VALUES('rebuild');`)
	d, dict := &CuvintePublic{cuvinte}, &DictionarPublic{db: public}
	for _, caz := range []struct {
		context string
		titlu   string
		motiv   string
	}{
		{"În cântec au auzit văluritorul.", "refren", "sinonim"},
		{"Au cercetat zidul fațadei lângă văluritorul indicat.", "arcadă", "construcție"},
		{"Au discutat despre exercițiul vocal.", "lecție", "conține"},
	} {
		r, err := d.Semantica(t.Context(), dict, "valuritorul", caz.context)
		if err != nil || len(r) == 0 || len(r) > 3 || r[0].Titlu != caz.titlu || !strings.Contains(r[0].Motiv, caz.motiv) {
			t.Fatalf("context %q: %+v, %v", caz.context, r, err)
		}
		for _, x := range r {
			if x.Sursa == "" || x.Titlu == "tăcere" || strings.Contains(x.Text, "văluritor") {
				t.Fatalf("potrivire neașteptată: %+v", x)
			}
			if x.Titlu == "arcada" {
				t.Fatalf("altă grafie în locul titlului exact al relației: %+v", x)
			}
		}
	}
	r, err := d.Semantica(t.Context(), dict, "%%%", "indiciu")
	if err != nil || len(r) != 0 {
		t.Fatalf("căutare fără termen: %+v, %v", r, err)
	}
	if _, err := cuvinte.Exec(`
	 UPDATE legatura SET sens=500 WHERE tinta='refren';
	 WITH RECURSIVE n(i) AS (VALUES(10) UNION ALL SELECT i+1 FROM n WHERE i<30)
	 INSERT INTO legatura SELECT 1,'sens de probă',i,'1',1,'candidat '||i FROM n;`); err != nil {
		t.Fatal(err)
	}
	r, err = d.Semantica(t.Context(), dict, "valuritorul", "Refren repetat într-un cântec.")
	if err != nil || len(r) == 0 || r[0].Titlu != "refren" {
		t.Fatalf("indiciu direct într-o listă lungă de sinonime: %+v, %v", r, err)
	}
}

func bazaSemanticaTest(t *testing.T, schema string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	return db
}
