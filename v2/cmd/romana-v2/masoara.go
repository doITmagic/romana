package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/doITmagic/romana/v2/internal/verifica"
)

var reAntet = regexp.MustCompile(`(?s)\A---\n.*?\n---\n`)

// masoara trece un folder cu texte prin verificare și scrie fiecare semnal, cu locul lui, ca să poată fi citit de om.
func masoara(v *verifica.Verificator, folder string) error {
	var fisiere []string
	if err := filepath.WalkDir(folder, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && slices.Contains([]string{".md", ".txt"}, filepath.Ext(p)) {
			fisiere = append(fisiere, p)
		}
		return err
	}); err != nil {
		return err
	}
	var (
		mu          sync.Mutex
		wg          sync.WaitGroup
		randuri     []string
		pe          = map[string]int{}
		texte, cuv  int
		celMaiLent  time.Duration
		lucru       = make(chan string)
		primaEroare error
	)
	for range min(6, runtime.NumCPU()) {
		wg.Go(func() {
			for f := range lucru {
				o, err := os.ReadFile(f)
				t := reAntet.ReplaceAllString(string(o), "")
				n := len(strings.Fields(t))
				if err == nil && n < 50 {
					continue
				}
				t0 := time.Now()
				r, errV := v.Verifica(context.Background(), t, nil)
				err = errors.Join(err, errV)
				dt := time.Since(t0)
				lit := []rune(t)
				mu.Lock()
				if err != nil && primaEroare == nil {
					primaEroare = err
				}
				texte, cuv, celMaiLent = texte+1, cuv+n, max(celMaiLent, dt)
				for _, s := range r.Semnale {
					pe[s.Fel]++
					loc := string(lit[max(0, s.Inceput-50):min(len(lit), s.Sfarsit+50)])
					randuri = append(randuri, fmt.Sprintf("%s\t%s\t%s\t%s\t…%s…", s.Fel, s.Gasit, strings.Join(s.Recomandat, "/"), s.Motiv, strings.ReplaceAll(loc, "\n", " ")))
				}
				pe["alege_dupa_sens"] += len(r.Alege)
				pe["poate_nume"] += len(r.Nume)
				pe["lipsesc_DOOM3"] += len(r.Lipsesc)
				mu.Unlock()
			}
		})
	}
	for _, f := range fisiere {
		lucru <- f
	}
	close(lucru)
	wg.Wait()
	slices.Sort(randuri)
	for _, r := range randuri {
		fmt.Println(r)
	}
	fmt.Fprintln(os.Stderr, texte, "texte;", cuv, "cuvinte; semnale:", pe, "; cel mai lent text:", celMaiLent)
	return primaEroare
}
