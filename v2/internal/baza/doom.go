package baza

import (
	"database/sql"
	"errors"
	"regexp"
	"strings"
)

// ReCuvant prinde un cuvânt, cu tot cu cratimele din interior.
var ReCuvant = regexp.MustCompile(`[\p{L}\p{M}\p{N}]+(?:[-‑’'][\p{L}\p{M}\p{N}]+)*`)

type Scriere struct{ Forma, Articol string }

// Doom ține articolele DOOM 3 întregi. Din articol se folosește titlul; restul se caută doar ca text.
type Doom struct {
	dupaTitlu map[string][]string
	dupaCheie map[string][]Scriere
	Prefixe   map[string]bool // „printr-”
}

var (
	reSpatiiCratime = regexp.MustCompile(`[\s-]+`)
	reCifreFinale   = regexp.MustCompile(`\d+$`)
	reLocutiune     = regexp.MustCompile(`^([\p{L}\p{N}_-]+) \(([\p{L}\p{N}_ ]*~[\p{L}\p{N}_ ]*)\).*? loc\. `)
	reDespartire    = regexp.MustCompile(`\((?:desp|pron)\..*?\)|\[.*?\]`)
	reParteCompus   = regexp.MustCompile(`\b(?:s\. (?:propriu )?[mfn]|adj|adv|num|interj)\.`)
)

// Cheie e scrierea fără spații și cratime: „termen limită” și „termen-limită” au aceeași cheie.
func Cheie(s string) string { return reSpatiiCratime.ReplaceAllString(strings.ToLower(s), "") }

// ECompus: „termen-limită s. n.” e un compus; „și-a conjcț. + vb. aux.” e doar o legare cu cratimă.
func ECompus(s Scriere) bool {
	return strings.Contains(s.Forma, "-") && !strings.Contains(s.Articol, " + ") &&
		!strings.HasPrefix(s.Forma, "-") && reParteCompus.MatchString(s.Articol)
}

func incarcaDoom(db *sql.DB) (_ *Doom, err error) {
	d := &Doom{map[string][]string{}, map[string][]Scriere{}, map[string]bool{}}
	r, err := db.Query(`SELECT titlu, text FROM doom ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	for r.Next() {
		var titlu, text string
		if err := r.Scan(&titlu, &text); err != nil {
			return nil, err
		}
		d.adauga(titlu, text)
	}
	return d, r.Err()
}

func (d *Doom) adauga(titlu, text string) {
	for _, t := range strings.Split(titlu, "/") {
		t = strings.TrimSpace(reCifreFinale.ReplaceAllString(strings.TrimSpace(strings.Trim(strings.TrimSpace(t), "*")), ""))
		if t == "" {
			continue
		}
		t = strings.ToLower(t)
		d.dupaTitlu[t] = append(d.dupaTitlu[t], text)
		scurt := strings.TrimRight(t, "-")
		d.scriere(Cheie(t), scurt, text)
		if scurt != t {
			d.Prefixe[scurt] = true
		}
	}
	if m := reLocutiune.FindStringSubmatch(text); m != nil { // „altfel (de ~) … loc. adv.” dă „de altfel”
		loc := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(m[2], "~", m[1])))
		d.scriere(Cheie(loc), loc, text)
	}
	if n := strings.Count(titlu, "-"); n > 0 { // și formele din articol: „termene-limită”
		for _, m := range ReCuvant.FindAllString(reDespartire.ReplaceAllString(text, ""), -1) {
			if strings.Count(m, "-") >= n {
				d.scriere(Cheie(m), strings.ToLower(m), text)
			}
		}
	}
}

func (d *Doom) scriere(cheie, forma, articol string) {
	for _, s := range d.dupaCheie[cheie] {
		if s.Forma == forma {
			return
		}
	}
	d.dupaCheie[cheie] = append(d.dupaCheie[cheie], Scriere{forma, articol})
}

func (d *Doom) Articole(cuvant string) []string  { return d.dupaTitlu[strings.ToLower(cuvant)] }
func (d *Doom) Scrieri(cuvinte string) []Scriere { return d.dupaCheie[Cheie(cuvinte)] }
