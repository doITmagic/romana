package main

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFeedbackConcurent(t *testing.T) {
	cale := filepath.Join(t.TempDir(), "feedback.jsonl")
	salveaza, err := deschideFeedback(cale)
	if err != nil {
		t.Fatal(err)
	}
	var acceptate atomic.Int32
	var wg sync.WaitGroup
	ctx := contextFeedback(t.Context(), "192.0.2.1")
	for range 24 {
		wg.Go(func() {
			if salveaza(ctx, "cauta_dex", "util", "") == nil {
				acceptate.Add(1)
			}
		})
	}
	wg.Wait()
	if got := acceptate.Load(); got != 10 {
		t.Fatalf("mesaje acceptate: %d", got)
	}
	if err := salveaza(contextFeedback(t.Context(), "192.0.2.2"), "verifica_text", "util", "casă"); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(cale)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("permisiuni: %v %v", st, err)
	}
	scan := bufio.NewScanner(f)
	n := 0
	for scan.Scan() {
		var r map[string]string
		if err := json.Unmarshal(scan.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		zi, err := time.Parse(time.RFC3339Nano, r["data"])
		if err != nil || zi.Location() != time.UTC || r["parere"] != "util" || r["unealta"] == "" {
			t.Fatalf("date înregistrate: %#v %v", r, err)
		}
		if r["unealta"] == "verifica_text" {
			if len(r) != 4 || r["cuvant"] != "casă" {
				t.Fatalf("cuvântul lipsește din feedback: %#v", r)
			}
		} else if _, existaCuvant := r["cuvant"]; len(r) != 3 || existaCuvant {
			t.Fatalf("cuvântul trebuia omis din feedback: %#v", r)
		}
		n++
	}
	if scan.Err() != nil || n != 11 {
		t.Fatalf("fișier: %d linii, %v", n, scan.Err())
	}
}

func TestFeedbackLimitaSiAnulare(t *testing.T) {
	cale := filepath.Join(t.TempDir(), "feedback.jsonl")
	salveaza, err := deschideFeedback(cale)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(cale, 10<<20); err != nil {
		t.Fatal(err)
	}
	ctx := contextFeedback(t.Context(), "192.0.2.3")
	if err := salveaza(ctx, "cauta_regula", "util", ""); err == nil {
		t.Fatal("fișierul plin a permis scrierea")
	}
	if st, err := os.Stat(cale); err != nil || st.Size() != 10<<20 {
		t.Fatalf("fișier modificat: %v %v", st, err)
	}
	if err := os.Truncate(cale, 0); err != nil {
		t.Fatal(err)
	}
	anulat, anuleaza := context.WithCancel(ctx)
	anuleaza()
	if err := salveaza(anulat, "cauta_regula", "util", ""); err == nil {
		t.Fatal("context anulat acceptat")
	}
	if err := salveaza(ctx, "cauta_regula", "util", ""); err != nil {
		t.Fatal(err)
	}
}

func TestFeedbackRefuzaLegatura(t *testing.T) {
	dir := t.TempDir()
	tinta := filepath.Join(dir, "tinta")
	if err := os.WriteFile(tinta, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	legatura := filepath.Join(dir, "feedback")
	if err := os.Symlink(tinta, legatura); err != nil {
		t.Skip(err)
	}
	if _, err := deschideFeedback(legatura); err == nil {
		t.Fatal("legătura simbolică acceptată")
	}
}
