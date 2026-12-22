// Comanda romana-v2: construiește baza, pornește serviciul MCP, verifică un text, măsoară un folder.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/doITmagic/romana/v2/internal/baza"
	"github.com/doITmagic/romana/v2/internal/verifica"
)

const folosire = `Folosire:
  romana-v2 baza -dex <dexonline.sqlite> -doom3 <doom3.sqlite> [-iesire <v2.sqlite>]
  romana-v2 serviciu [-baza <v2.sqlite>] [-asculta host:port,…] [-gazde host:port,…]
  romana-v2 verifica [-baza <v2.sqlite>] < text
  romana-v2 masoara [-baza <v2.sqlite>] <folder cu .md sau .txt>`

func main() {
	if err := ruleaza(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "eroare:", err)
		os.Exit(1)
	}
}

func ruleaza(arg []string) (err error) {
	if len(arg) == 0 {
		return errors.New("lipsește comanda\n" + folosire)
	}
	acasa, _ := os.UserHomeDir()
	date := filepath.Join(acasa, ".local/share/romana")
	fs := flag.NewFlagSet(arg[0], flag.ExitOnError)
	cale := fs.String("baza", filepath.Join(date, "v2.sqlite"), "baza serviciului")
	switch arg[0] {
	case "baza":
		dex := fs.String("dex", filepath.Join(date, "dexonline.sqlite"), "exportul dexonline, ca SQLite")
		doom := fs.String("doom3", filepath.Join(date, "proba-doom3/doom3.sqlite"), "articolele DOOM 3")
		iesire := fs.String("iesire", filepath.Join(date, "v2.sqlite"), "fișierul nou")
		if err := fs.Parse(arg[1:]); err != nil {
			return err
		}
		return baza.Construieste(*dex, *doom, *iesire)
	case "serviciu", "verifica", "masoara":
		asculta := fs.String("asculta", "127.0.0.1:18751", "adresele pe care ascultă, cu virgulă")
		gazde := fs.String("gazde", "", "alte nume (host:port) la care răspunde, cu virgulă")
		if err := fs.Parse(arg[1:]); err != nil {
			return err
		}
		b, err := baza.Deschide(*cale)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, b.Inchide()) }()
		v := verifica.Nou(b)
		switch arg[0] {
		case "serviciu":
			return serveste(v, *asculta, *gazde)
		case "masoara":
			return masoara(v, fs.Arg(0))
		}
		text, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		e := json.NewEncoder(os.Stdout)
		e.SetEscapeHTML(false)
		e.SetIndent("", " ")
		r, err := v.Verifica(context.Background(), string(text), fs.Args())
		if err != nil {
			return err
		}
		return e.Encode(r)
	}
	return errors.New("comandă necunoscută\n" + folosire)
}
