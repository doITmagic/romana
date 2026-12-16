// Package accent recuperează accentul tipografic, când geometria PDF îl confirmă.
package accent

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const primaPagina, ultimaPagina, marimeLot = 215, 1140, 64

type dreptunghi struct{ x, y, w, h float64 }
type punct struct{ x, y float64 }
type linie struct{ stanga, dreapta, y float64 }
type geometrie struct {
	glife []punct
	linii []linie
}

func atribut(e xml.StartElement, nume string) string {
	for _, a := range e.Attr {
		if a.Name.Local == nume {
			return a.Value
		}
	}
	return ""
}

func numar(e xml.StartElement, nume string) float64 {
	v, err := strconv.ParseFloat(atribut(e, nume), 64)
	if err != nil {
		return math.NaN()
	}
	return v
}

func subliniere(e xml.StartElement) (linie, bool) {
	grosime := numar(e, "stroke-width")
	if !(math.Abs(grosime-0.5) <= 0.001 || math.Abs(grosime-0.453) <= 0.001) || atribut(e, "fill") != "none" {
		return linie{}, false
	}
	var x0, y0, x1, y1 float64
	if v := strings.Fields(atribut(e, "d")); len(v) != 6 {
		return linie{}, false
	}
	if n, _ := fmt.Sscanf(atribut(e, "d"), "M %f %f L %f %f", &x0, &y0, &x1, &y1); n != 4 {
		return linie{}, false
	}
	var a, b, c, d, x, y float64
	transform := strings.NewReplacer("matrix(", "", ")", "", ",", " ").Replace(atribut(e, "transform"))
	if n, _ := fmt.Sscan(transform, &a, &b, &c, &d, &x, &y); n != 6 || b != 0 || c != 0 || a <= 0 || math.Abs(y0-y1) > 0.005 {
		return linie{}, false
	}
	l := linie{x + a*x0, x + a*x1, y + d*y0}
	if l.dreapta-l.stanga < 1 || l.dreapta-l.stanga > 8 {
		return linie{}, false
	}
	return l, true
}

func citesteLotSVG(r io.Reader) ([]geometrie, error) {
	dec := xml.NewDecoder(r)
	var pagini []geometrie
	var pagina geometrie
	var ignorate []bool
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch e := tok.(type) {
		case xml.StartElement:
			ascuns := len(ignorate) > 0 && ignorate[len(ignorate)-1]
			ignorate = append(ignorate, ascuns || e.Name.Local == "defs" || (e.Name.Local == "g" && atribut(e, "transform") != ""))
			if ascuns {
				continue
			}
			switch e.Name.Local {
			case "use":
				if !strings.HasPrefix(atribut(e, "href"), "#glyph-") && atribut(e, "href") != "" {
					continue
				}
				x, y := numar(e, "x"), numar(e, "y")
				if !math.IsNaN(x) && !math.IsNaN(y) {
					pagina.glife = append(pagina.glife, punct{x, y})
				}
			case "path":
				if l, ok := subliniere(e); ok {
					pagina.linii = append(pagina.linii, l)
				}
			}
		case xml.EndElement:
			ignorate = ignorate[:len(ignorate)-1]
			if e.Name.Local == "page" {
				pagini = append(pagini, pagina)
				pagina = geometrie{}
			}
		}
	}
	if len(pagini) == 0 {
		pagini = append(pagini, pagina)
	}
	for i := range pagini {
		sort.Slice(pagini[i].glife, func(a, b int) bool { return pagini[i].glife[a].y < pagini[i].glife[b].y })
	}
	return pagini, nil
}

// accent răspunde cu indexul în rune, numai când o singură subliniere
// confirmă o vocală într-un fragment aliniat glif cu glif.
func (g geometrie) accent(text string, b dreptunghi) int {
	if b.w <= 0 || b.h < 4 || strings.ContainsRune(text, '\u0301') {
		return -1
	}
	r := []rune(text)
	if len(r) == 0 {
		return -1
	}
	gasit := -1
	for _, l := range g.linii {
		if !(l.stanga >= b.x-0.51 && l.dreapta <= b.x+b.w+0.51 && l.y >= b.y+b.h*0.55 && l.y <= b.y+b.h+0.51) {
			continue
		}
		start := sort.Search(len(g.glife), func(i int) bool { return g.glife[i].y >= l.y-1.7 })
		var xs []float64
		for _, p := range g.glife[start:] {
			if p.y > l.y-1.3 {
				break
			}
			if p.x >= b.x-0.51 && p.x < b.x+b.w-0.51 {
				xs = append(xs, p.x)
			}
		}
		if len(xs) != len(r) {
			continue
		}
		sort.Float64s(xs)
		if math.Abs(xs[0]-b.x) > 0.51 {
			continue
		}
		for i, x := range xs {
			if math.Abs(l.stanga-x) > 0.04 || (i > 0 && x-xs[i-1] < 1) || !strings.ContainsRune("aeiouăâîAEIOUĂÂÎ", r[i]) {
				continue
			}
			if i+1 < len(xs) && math.Abs(l.dreapta-xs[i+1]) > 0.15 {
				continue
			}
			if i+1 == len(xs) && math.Abs(l.dreapta-(b.x+b.w)) > 0.55 {
				continue
			}
			if gasit != -1 {
				return -1
			}
			gasit = i
		}
	}
	return gasit
}

func marcheazaFragment(tokens []xml.Token, g geometrie, b dreptunghi) {
	var text strings.Builder
	for _, tok := range tokens {
		if c, ok := tok.(xml.CharData); ok {
			text.Write(c)
		}
	}
	index := g.accent(text.String(), b)
	if index < 0 {
		return
	}
	for i, tok := range tokens {
		c, ok := tok.(xml.CharData)
		if !ok {
			continue
		}
		for pos, r := range string(c) {
			if index == 0 {
				final := pos + len(string(r))
				if final < len(c) {
					for _, urmator := range string(c[final:]) {
						if unicode.Is(unicode.M, urmator) {
							return
						}
						break
					}
				}
				tokens[i] = xml.CharData(string(c[:final]) + "\u0301" + string(c[final:]))
				return
			}
			index--
		}
	}
}

// Marcheaza copiază XML-ul pdftohtml (-zoom 1), inserând accentul numai când
// sublinierea PDF și glifele confirmă aceeași vocală.
func Marcheaza(ctx context.Context, pdf string, in io.Reader, out io.Writer) error {
	dec, enc := xml.NewDecoder(in), xml.NewEncoder(out)
	var pagini []geometrie
	prima := 0
	var g geometrie
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		tok, err := dec.Token()
		if err == io.EOF {
			return enc.Flush()
		}
		if err != nil {
			return err
		}
		if e, ok := tok.(xml.StartElement); ok {
			switch e.Name.Local {
			case "page":
				g = geometrie{}
				num := int(numar(e, "number"))
				if num >= primaPagina && num <= ultimaPagina {
					if num < prima || num >= prima+len(pagini) {
						prima = num
						ultima := min(num+marimeLot-1, ultimaPagina)
						cmd := exec.CommandContext(ctx, "pdftocairo", "-f", strconv.Itoa(prima), "-l", strconv.Itoa(ultima), "-svg", pdf, "-")
						stdout, err := cmd.StdoutPipe()
						if err != nil {
							return err
						}
						if err := cmd.Start(); err != nil {
							return err
						}
						pagini, err = citesteLotSVG(stdout)
						stdout.Close()
						asteptare := cmd.Wait()
						if err != nil {
							return fmt.Errorf("SVG de la pagina %d: %w", prima, err)
						}
						if asteptare != nil {
							return fmt.Errorf("pdftocairo de la pagina %d: %w", prima, asteptare)
						}
						if len(pagini) != ultima-prima+1 {
							return fmt.Errorf("SVG de la pagina %d: %d pagini", prima, len(pagini))
						}
					}
					g = pagini[num-prima]
				}
			case "text":
				if len(g.linii) > 0 {
					continut, err := citesteFragment(dec)
					if err != nil {
						return err
					}
					marcheazaFragment(continut[:len(continut)-1], g, dreptunghi{numar(e, "left"), numar(e, "top"), numar(e, "width"), numar(e, "height")})
					if err := enc.EncodeToken(tok); err != nil {
						return err
					}
					for _, t := range continut {
						if err := enc.EncodeToken(t); err != nil {
							return err
						}
					}
					continue
				}
			}
		}
		if err := enc.EncodeToken(tok); err != nil {
			return err
		}
	}
}

func citesteFragment(dec *xml.Decoder) ([]xml.Token, error) {
	var tokens []xml.Token
	for nivel := 1; nivel > 0; {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch tok.(type) {
		case xml.StartElement:
			nivel++
		case xml.EndElement:
			nivel--
		}
		tokens = append(tokens, xml.CopyToken(tok))
	}
	return tokens, nil
}
