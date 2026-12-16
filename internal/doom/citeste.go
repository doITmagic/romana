// Package doom citește articolele din XML-ul obținut din ediția tipărită DOOM 3.
package doom

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"
)

// Articol este o intrare, cu pagina fizică din PDF la care începe.
type Articol struct {
	Titlu  string
	Text   string
	Pagina int
}

// Pozițiile corespund PDF-ului ediției din 2021, la pdftohtml -zoom 1.
const (
	primaPagina  = 215
	ultimaPagina = 1140
	primaLinie   = 80
)

type paginaXML struct {
	Numar     int        `xml:"number,attr"`
	Fonturi   []fontXML  `xml:"fontspec"`
	Fragmente []fragment `xml:"text"`
}

type fontXML struct {
	ID     int `xml:"id,attr"`
	Marime int `xml:"size,attr"`
}

type fragment struct {
	Sus             int
	Stanga          int
	Latime          int
	Font            int
	Text            string
	IntroducereBold string
	NumaiBold       bool
}

func (f *fragment) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var nod struct {
		Sus      int    `xml:"top,attr"`
		Stanga   int    `xml:"left,attr"`
		Latime   int    `xml:"width,attr"`
		Font     int    `xml:"font,attr"`
		Continut string `xml:",innerxml"`
	}
	if err := d.DecodeElement(&nod, &start); err != nil {
		return err
	}
	f.Sus, f.Stanga, f.Latime, f.Font = nod.Sus, nod.Stanga, nod.Latime, nod.Font
	inline := xml.NewDecoder(strings.NewReader(nod.Continut))
	var text, bold strings.Builder
	nivelBold, subliniat := 0, 0
	inceput := true
	for {
		t, err := inline.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch t := t.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "b":
				nivelBold++
			case "u":
				subliniat++
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "b":
				nivelBold--
			case "u":
				subliniat--
			}
		case xml.CharData:
			s := string(t)
			if subliniat > 0 && len([]rune(s)) == 1 && strings.Contains("aeiouăâîAEIOUĂÂÎ", s) {
				s += "\u0301"
			}
			text.WriteString(s)
			if nivelBold == 0 && strings.TrimSpace(s) != "" {
				inceput = false
			}
			if inceput {
				bold.WriteString(s)
			}
		}
	}
	f.Text, f.IntroducereBold, f.NumaiBold = text.String(), bold.String(), inceput
	return nil
}

// Citeste parcurge XML produs de pdftohtml -xml -i -stdout -zoom 1.
// Emite articolele în ordinea din carte, câte o coloană și o pagină pe rând.
func Citeste(r io.Reader, emit func(Articol) error) error {
	d := xml.NewDecoder(r)
	fonturi := make(map[int]int)
	var articol Articol
	inRadacina := false
	for {
		t, err := d.Token()
		if err == io.EOF {
			return errors.New("doom: lipsește sfârșitul documentului XML")
		}
		if err != nil {
			return fmt.Errorf("doom: XML: %w", err)
		}
		switch t := t.(type) {
		case xml.StartElement:
			if !inRadacina {
				if t.Name.Local != "pdf2xml" {
					return errors.New("doom: aștept XML produs de pdftohtml")
				}
				inRadacina = true
				continue
			}
			if t.Name.Local != "page" {
				if err := d.Skip(); err != nil {
					return err
				}
				continue
			}
			var p paginaXML
			if err := d.DecodeElement(&p, &t); err != nil {
				return fmt.Errorf("doom: pagina XML: %w", err)
			}
			for _, font := range p.Fonturi {
				fonturi[font.ID] = font.Marime
			}
			if p.Numar < primaPagina || p.Numar > ultimaPagina {
				continue
			}
			if err := prelucreazaPagina(p, fonturi, &articol, emit); err != nil {
				return err
			}
		case xml.EndElement:
			if t.Name.Local == "pdf2xml" {
				if articol.Titlu == "" {
					return errors.New("doom: XML-ul nu conține articole din ediția tipărită 2021")
				}
				return emit(articol)
			}
		}
	}
}

func prelucreazaPagina(p paginaXML, fonturi map[int]int, articol *Articol, emit func(Articol) error) error {
	margini := [2]int{54, 258}
	if p.Numar%2 == 1 {
		margini = [2]int{60, 264}
	}
	var coloane [2][]fragment
	for _, f := range p.Fragmente {
		if f.Sus < primaLinie || fonturi[f.Font] > 8 || f.Text == "" {
			continue
		}
		col := 0
		if f.Stanga >= margini[1]-2 {
			col = 1
		}
		if marime := fonturi[f.Font]; marime > 0 && marime <= 6 && f.NumaiBold {
			f.Text = exponent(f.Text)
			f.IntroducereBold = f.Text
		}
		coloane[col] = append(coloane[col], f)
	}
	for i, col := range coloane {
		sort.SliceStable(col, func(i, j int) bool { return col[i].Sus < col[j].Sus })
		for len(col) > 0 {
			n := 1
			for n < len(col) && col[n].Sus-col[0].Sus <= 3 {
				n++
			}
			linie := col[:n]
			sort.SliceStable(linie, func(i, j int) bool { return linie[i].Stanga < linie[j].Stanga })
			col = col[n:]
			titlu, text := prelucreazaLinie(linie, margini[i])
			if titlu != "" {
				if articol.Titlu != "" {
					if err := emit(*articol); err != nil {
						return err
					}
				}
				*articol = Articol{Titlu: titlu, Text: text, Pagina: p.Numar}
			} else if articol.Titlu != "" && text != "" {
				articol.Text += " " + text
			}
		}
	}
	return nil
}

func prelucreazaLinie(linie []fragment, margine int) (string, string) {
	for len(linie) > 0 && strings.TrimSpace(linie[0].Text) == "" {
		linie = linie[1:]
	}
	if len(linie) == 0 {
		return "", ""
	}
	var titlu, text strings.Builder
	citesteTitlu := linie[0].Stanga >= margine-2 && linie[0].Stanga <= margine+2
	for i, f := range linie {
		spatiu := i > 0 && f.Stanga-linie[i-1].Stanga-linie[i-1].Latime > 2
		if spatiu {
			text.WriteByte(' ')
		}
		text.WriteString(f.Text)
		if citesteTitlu {
			if spatiu {
				titlu.WriteByte(' ')
			}
			titlu.WriteString(f.IntroducereBold)
			citesteTitlu = f.NumaiBold
		}
	}
	return titluSimplu(titlu.String()), spatii(text.String())
}

func exponent(s string) string {
	for _, c := range strings.TrimSpace(s) {
		if c < '0' || c > '9' {
			return s
		}
	}
	cifre := []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return cifre[r-'0']
		}
		return r
	}, s)
}

func titluSimplu(s string) string {
	s = strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("!+*", r)
	})
	if strings.HasPrefix(s, "(") {
		prefix, rest, gasit := strings.Cut(s, ")")
		if gasit && strings.Contains(prefix, "~") {
			s = strings.TrimSpace(rest)
		}
	}
	if n := strings.IndexByte(s, '('); n >= 0 {
		s = s[:n]
	}
	s = strings.Map(func(r rune) rune {
		if r == '\u0301' || strings.ContainsRune("⁰¹²³⁴⁵⁶⁷⁸⁹", r) {
			return -1
		}
		return r
	}, spatii(s))
	if !strings.ContainsFunc(s, unicode.IsLetter) {
		return ""
	}
	return strings.TrimSpace(s)
}

var diacritice = strings.NewReplacer("ş", "ș", "ţ", "ț", "Ş", "Ș", "Ţ", "Ț")

func spatii(s string) string {
	return strings.Join(strings.Fields(diacritice.Replace(s)), " ")
}
