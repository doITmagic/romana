// Comanda cuvinte pregătește indexul offline pentru MCP. Documentele originale
// și fișierele XML rămân pe calculatorul pe care se construiește indexul.
package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/doITmagic/romana/dex"
	"github.com/doITmagic/romana/internal/accent"
	"github.com/doITmagic/romana/internal/doom"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	baza := flag.String("baza", "", "baza locală importată")
	pdf := flag.String("pdf", "", "ediția tipărită 2021")
	xml := flag.String("xml", "", "XML deja procesat, cu accente")
	norme := flag.String("norme", "", "studiul introductiv cu ancore")
	dst := flag.String("destinatie", "", "index nou")
	flag.Parse()
	if *baza == "" || *norme == "" || *dst == "" || (*pdf == "") == (*xml == "") {
		flag.Usage()
		os.Exit(2)
	}
	if err := pregateste(context.Background(), *baza, *pdf, *xml, *norme, *dst); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func pregateste(ctx context.Context, baza, pdf, xml, norme, dst string) error {
	n, err := os.Open(norme)
	if err != nil {
		return err
	}
	defer n.Close()
	info, err := n.Stat()
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return fmt.Errorf("studiu gol")
	}
	if pdf != "" {
		f, err := os.CreateTemp("", "romana-*.xml")
		if err != nil {
			return err
		}
		defer os.Remove(f.Name())
		abs, err := filepath.Abs(pdf)
		if err != nil {
			f.Close()
			return err
		}
		cmd := exec.CommandContext(ctx, "pdftohtml", "-f", "215", "-l", "1140", "-xml", "-i", "-stdout", "-zoom", "1", abs)
		pipe, err := cmd.StdoutPipe()
		if err != nil {
			f.Close()
			return err
		}
		if err := cmd.Start(); err != nil {
			f.Close()
			return err
		}
		err = accent.Marcheaza(ctx, abs, pipe, f)
		pipe.Close()
		asteptare := cmd.Wait()
		inchidere := f.Close()
		if err != nil {
			return err
		}
		if asteptare != nil {
			return asteptare
		}
		if inchidere != nil {
			return inchidere
		}
		xml = f.Name()
	}
	x, err := os.Open(xml)
	if err != nil {
		return err
	}
	defer x.Close()
	return dex.ExportaCuvinte(ctx, baza, dst, func(emit func(dex.ArticolDOOM) error) error { return citeste(x, emit) }, n)
}
func citeste(r io.Reader, emit func(dex.ArticolDOOM) error) error {
	pag := map[int]bool{}
	err := doom.Citeste(r, func(a doom.Articol) error {
		pag[a.Pagina] = true
		return emit(dex.ArticolDOOM{Titlu: a.Titlu, Text: a.Text, Pagina: a.Pagina})
	})
	if err != nil {
		return err
	}
	for i := 215; i <= 1140; i++ {
		if !pag[i] {
			return fmt.Errorf("DOOM 3: lipsesc articole la pagina %d", i)
		}
	}
	return nil
}
