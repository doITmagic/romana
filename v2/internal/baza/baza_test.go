package baza

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
)

// exportMic face un export dexonline și un DOOM 3 de câteva rânduri, scrise de noi, cu tabelele pe care le citește construcția.
func exportMic(t *testing.T) (dex, doom string) {
	t.Helper()
	dir := t.TempDir()
	dex, doom = filepath.Join(dir, "dex.sqlite"), filepath.Join(dir, "doom.sqlite")
	ruleaza := func(cale string, comenzi ...string) {
		db, err := sql.Open("sqlite", cale)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := db.Close(); err != nil {
				t.Error(err)
			}
		}()
		for _, c := range comenzi {
			if _, err := db.Exec(c); err != nil {
				t.Fatalf("%s: %v", c, err)
			}
		}
	}
	ruleaza(dex,
		`CREATE TABLE Lexeme(id, formNoAccent, modelType, frequency)`,
		`INSERT INTO Lexeme VALUES (1,'casă','F',0.99),(2,'lui','T',1),(3,'caso','F',0.5),(4,'masă','F',0.98),(5,'casare','F',0.9),(6,'casarele','F',0.1)`,
		`CREATE TABLE Inflection(id, description, modelType, gender, number, "case", article)`,
		`INSERT INTO Inflection VALUES (9,'Substantiv feminin, Nominativ-Acuzativ, singular, nearticulat','F',2,1,1,1),(85,'Formă unică','T',0,0,0,0)`,
		`CREATE TABLE InflectedForm(formNoAccent, lexemeId, inflectionId, recommended, apheresis, apocope)`,
		`INSERT INTO InflectedForm VALUES ('casă',1,9,1,0,0),('casă',1,9,1,0,0),('i',2,85,1,1,0),('caso',3,9,1,0,0),('masă',4,9,1,0,0),
			('casare',5,9,1,0,0),('casarele',6,9,1,0,0)`,
		`CREATE TABLE EntryLexeme(lexemeId, entryId, entryRank)`, `INSERT INTO EntryLexeme VALUES (1,7,1)`,
		`CREATE TABLE Source(id, shortName, name, displayOrder)`, `INSERT INTO Source VALUES (1,'Al nostru','Dicționarul nostru',1)`,
		`CREATE TABLE Definition(id, sourceId, internalRep, status)`,
		`INSERT INTO Definition VALUES (1,1,'@CASĂ@ Loc[123] în care $stai$.',0),(2,1,'ștearsă',2)`,
		`CREATE TABLE EntryDefinition(entryId, definitionId, definitionRank)`, `INSERT INTO EntryDefinition VALUES (7,1,1),(7,2,2)`,
		`CREATE TABLE TreeEntry(entryId, treeId)`, `CREATE TABLE Meaning(treeId, displayOrder, type, breadcrumb, internalRep)`)
	ruleaza(doom, `CREATE TABLE doom3(id, titlu, text)`, `INSERT INTO doom3 VALUES (1,'cuvânt-probă','cuvânt-probă s. n., pl. cuvinte-probă'),(2,'*nou1','nou1 adj. m.')`)
	return dex, doom
}

func deschide(t *testing.T, cale string) *Baza {
	t.Helper()
	b, err := Deschide(cale)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := b.Inchide(); err != nil {
			t.Error(err)
		}
	})
	return b
}

func TestConstruieste(t *testing.T) {
	dex, doom := exportMic(t)
	iesire := filepath.Join(t.TempDir(), "v2.sqlite")
	if err := Construieste(dex, doom, iesire); err != nil {
		t.Fatal(err)
	}
	b := deschide(t, iesire)
	c := b.Cititor(t.Context())
	if x := c.Citiri("Casă"); len(x) != 1 || x[0].Lema != "casă" || x[0].F.Gen != Feminin {
		t.Errorf("Citiri(Casă) = %+v", x)
	}
	if x := c.Intregi("i"); len(x) != 0 {
		t.Errorf("„i” există doar legat: %+v", x)
	}
	if x := c.DoarDiacritice("casa"); !slices.Equal(x, []string{"casă"}) {
		t.Errorf("DoarDiacritice(casa) = %v", x)
	}
	// La o literă distanță, cuvântul mai des folosit vine întâi; greșeala poate fi și în prima literă.
	if x, _, aproape := c.Apropiate("casî", 5); !slices.Equal(x, []string{"casă", "caso"}) || !aproape {
		t.Errorf("Apropiate(casî) = %v", x)
	}
	if x, _, _ := c.Apropiate("vasă", 5); !slices.Equal(x, []string{"casă", "masă"}) {
		t.Errorf("Apropiate(vasă) = %v", x)
	}
	// La trei litere distanță intră numai cuvintele foarte des folosite.
	if x, _, _ := c.Apropiate("casaxyzle", 5); len(x) != 0 {
		t.Errorf("Apropiate(casaxyzle) = %v", x)
	}
	if x := c.Definitii("casă", 5); len(x) != 1 || x[0].Text != "CASĂ Loc în care stai." || x[0].Sursa != "Al nostru" {
		t.Errorf("Definitii(casă) = %+v", x)
	}
	if x := b.Doom.Scrieri("cuvinte probă"); len(x) != 1 || x[0].Forma != "cuvinte-probă" || !ECompus(x[0]) {
		t.Errorf("Scrieri(cuvinte probă) = %+v", x)
	}
	if x := b.Doom.Articole("nou"); len(x) != 1 {
		t.Errorf("titlul fără asterisc și fără cifra omonimului: %v", x)
	}
	if err := c.Err(); err != nil {
		t.Error(err)
	}
}

func TestCititorTineMinteEroarea(t *testing.T) {
	dex, doom := exportMic(t)
	iesire := filepath.Join(t.TempDir(), "v2.sqlite")
	if err := Construieste(dex, doom, iesire); err != nil {
		t.Fatal(err)
	}
	b := deschide(t, iesire)
	ctx, anuleaza := context.WithCancel(t.Context())
	anuleaza()
	c := b.Cititor(ctx)
	if c.Citiri("casă"); c.Err() == nil {
		t.Fatal("o căutare întreruptă trebuie să lase eroare")
	}
	if x := b.Cititor(t.Context()).Citiri("casă"); len(x) != 1 {
		t.Errorf("căutarea întreruptă a rămas în memorie ca „nu există”: %v", x)
	}
}

func TestConstruiesteFaraSurse(t *testing.T) {
	if err := Construieste("lipseste.sqlite", "lipseste.sqlite", filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("trebuia eroare")
	}
}

func TestDistanta(t *testing.T) {
	for _, c := range []struct {
		a, b string
		d    int
	}{
		{"semalați", "semnalați", 1}, {"contractale", "contractuale", 1}, {"frigorice", "frigorifice", 2}, {"piersit", "pierdut", 2},
		{"asca", "casa", 2}, {"csaa", "casa", 1}, {"casa", "casa", 0}, {"casă", "casa", 1}, {"a", "abcd", 3}, {"masă", "birou", 3},
	} {
		if d := distanta([]rune(c.a), []rune(c.b), 2); d != c.d {
			t.Errorf("distanta(%q, %q) = %d, voiam %d", c.a, c.b, d, c.d)
		}
	}
}
