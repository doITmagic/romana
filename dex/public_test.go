package dex

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func bazaExportTest(t *testing.T, cale string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", uriSQLite(cale, "mode=rwc"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}

func TestExportaPublic(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "privat.sqlite"), filepath.Join(dir, "public #1.sqlite")
	db := bazaExportTest(t, src)
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO meta VALUES('schema',?)", fmt.Sprint(VersiuneSchema)); err != nil {
		t.Fatal(err)
	}
	// Date inventate, inclusiv o sursă cu marcaj permis dar absentă din lista publică.
	if _, err := db.Exec(`
 INSERT INTO source VALUES (1,'DEX ''98','PRIVAT',1),(2,'DEX ''96','PRIVAT',1),
 (3,'DOOM 3','PRIVAT',0),(4,'Alta','PRIVAT',1),(5,'DEX ''98','PRIVAT',NULL),
 (6,'DEX ''96','PRIVAT',0);
 INSERT INTO definition VALUES
 (1,1,'Șablon','PRIVAT','@Model@ inventat.'),(2,2,'șablon','PRIVAT','Alt model.'),
 (3,3,'Șablon','secret','PRIVAT-DOOM'),(4,4,'PRIVAT','x','PRIVAT-ALTA'),
 (5,5,'PRIVAT','x','PRIVAT-NULL'),(6,1,'PRIVAT','x',NULL),
 (7,404,'PRIVAT','x','PRIVAT-ORFAN'),(8,2,'','x','PRIVAT-GOL'),
 (9,6,'PRIVAT','x','PRIVAT-INTERZIS');
 INSERT INTO form VALUES ('PRIVAT-FORMA','x',1,1,1,1);`); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := ExportaPublic(ctx, src, dst); !errors.Is(err, context.Canceled) {
		t.Fatalf("anulare: %v", err)
	}
	t.Run("destinație concurentă", func(t *testing.T) {
		cale := filepath.Join(t.TempDir(), "unic.sqlite")
		rez := make(chan error, 2)
		for range 2 {
			go func() { _, err := ExportaPublic(t.Context(), src, cale); rez <- err }()
		}
		a, b := <-rez, <-rez
		if b == nil {
			a, b = b, a
		}
		if a != nil || !errors.Is(b, os.ErrExist) {
			t.Fatalf("aștept exact un export reușit: %v, %v", a, b)
		}
	})
	n, err := ExportaPublic(t.Context(), src, dst)
	if err != nil || n != 2 {
		t.Fatalf("export %d: %v", n, err)
	}
	for _, path := range []string{src, dst} {
		if _, err := ExportaPublic(t.Context(), src, path); !errors.Is(err, os.ErrExist) {
			t.Fatalf("suprascriere %s: %v", path, err)
		}
	}
	after, err := os.ReadFile(src)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatalf("sursa modificată: %v", err)
	}
	raw, err := os.ReadFile(dst)
	if err != nil || bytes.Contains(raw, []byte("PRIVAT")) {
		t.Fatalf("date private în fișier: %v", err)
	}
	public := bazaExportTest(t, dst)
	var count int
	if err := public.QueryRow(`SELECT count(*) FROM definition WHERE norm='șablon' AND cheie='sablon' AND
 ((source='DEX ''98' AND text='Model inventat.') OR (source='DEX ''96' AND text='Alt model.'))`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("definiții %d: %v", count, err)
	}
	if err := public.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name NOT IN ('definition','meta','cautare','cautare_data','cautare_idx','cautare_docsize','cautare_config')`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("tabele suplimentare %d: %v", count, err)
	}
	if err := public.QueryRow(`SELECT count(*) FROM meta WHERE cheie IN ('schema_publica','licenta','atribuire') AND valoare<>''`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("metadate %d: %v", count, err)
	}
}

func TestExportaPublicEsuat(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "baza.sqlite"), filepath.Join(dir, "public.sqlite")
	verifica := func() {
		t.Helper()
		n, err := ExportaPublic(t.Context(), src, dst)
		if n != 0 || err == nil {
			t.Fatal("export invalid acceptat")
		}
		if _, err := os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("destinație rămasă: %v", err)
		}
	}
	verifica()
	db := bazaExportTest(t, src)
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	verifica()
	if _, err := db.Exec("INSERT INTO meta VALUES('schema',?)", fmt.Sprint(VersiuneSchema)); err != nil {
		t.Fatal(err)
	}
	verifica()
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatalf("fișiere rămase %v: %v", files, err)
	}
}
