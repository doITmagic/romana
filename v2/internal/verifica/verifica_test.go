package verifica

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/doITmagic/romana/v2/internal/baza"
)

// Testele de aici cer baza adevărată, care nu stă în repo. Calea: ROMANA_V2_BAZA sau locul obișnuit.
func verificator(t testing.TB) *Verificator {
	t.Helper()
	cale := os.Getenv("ROMANA_V2_BAZA")
	if cale == "" {
		acasa, err := os.UserHomeDir()
		if err != nil {
			t.Skip("fără folderul utilizatorului")
		}
		cale = filepath.Join(acasa, ".local/share/romana/v2.sqlite")
	}
	if _, err := os.Stat(cale); err != nil {
		t.Skip("baza serviciului nu e construită")
	}
	b, err := baza.Deschide(cale)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := b.Inchide(); err != nil {
			t.Error(err)
		}
	})
	return Nou(b)
}

func TestSemnale(t *testing.T) {
	v := verificator(t)
	for _, c := range []struct{ text, fel, gasit, recomandat string }{
		{"Maria este o medic bună.", FelAcord, "o medic", "un medic"},
		{"Am citit într-o ziar vechi.", FelAcord, "într-o ziar", "într-un ziar"},
		{"A cumpărat un casă mare.", FelAcord, "un casă", "o casă"},
		{"Au venit doi fete.", FelAcord, "doi fete", "două fete"},
		{"Este o fragment din ziar.", FelAcord, "o fragment", "un fragment"},
		{"A venit o femeie gravida la spital.", FelAcord, "femeie gravida", "femeie gravidă"},
		{"Este o **femeie** gravida.", FelAcord, "femeie** gravida", "femeie gravidă"},
		{"Copiii merge la școală.", FelAcord, "Copiii merge", "Copiii merg"},
		{"Băieții a plecat devreme.", FelAcord, "Băieții a", "Băieții au"},
		{"Vecinii a plecat devreme.", FelAcord, "Vecinii a", "Vecinii au"},
		{"Părinții nu a oprit-o.", FelAcord, "Părinții nu a", "Părinții nu au"},
		{"Fetele nu s-a dus acolo.", FelAcord, "Fetele nu s-a", "Fetele nu s-au"},
		{"Atunci cînd plouă.", FelScriere, "cînd", "când"},
		{"Am pus un termen limită scurt.", FelScriere, "termen limită", "termen-limită"},
		{"A respectat termenul limită.", FelScriere, "termenul limită", "termenul-limită"},
		{"Dealtfel, nu știa.", FelScriere, "Dealtfel", "de altfel"},
		{"Au scumpit arenzile.", FelForma, "arenzile", "arendele"},
		{"O știu pe Martha. Fiul Marthai a plecat, iar Martha nu.", FelForma, "Marthai", "Marthei"},
		{"Este un conflict generațional.", FelNecunoscut, "generațional", ""},
	} {
		t.Run(c.gasit, func(t *testing.T) {
			r, err := v.Verifica(t.Context(), c.text, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range r.Semnale {
				if s.Gasit == c.gasit && s.Fel == c.fel {
					if c.recomandat != "" && !slices.Contains(s.Recomandat, c.recomandat) {
						t.Errorf("recomandat %q, voiam %q", s.Recomandat, c.recomandat)
					}
					return
				}
			}
			t.Errorf("lipsește; am primit %+v", r.Semnale)
		})
	}
}

// Fraze bune: orice semnal de aici ar strica un text corect.
func TestFrazeBune(t *testing.T) {
	v := verificator(t)
	for _, text := range []string{
		"O ajută mereu. O fac bine. O casă frumoasă, un medic bun, două fete și doi băieți.",
		"Un pic mai târziu, o dată pe an, o mie de lei, un fel de mâncare.",
		"Scufundarea pune în pericol mediul. Pe 21 octombrie noul roman apare în librării.",
		"Într-o zi mașina s-a stricat. La ora două noaptea a sunat telefonul.",
		"Copiii merg la școală. Cărțile le-a citit Ana. Zilele trecute a plouat. Băieții au plecat.",
		"Un sfert din oameni au venit, iar o parte au rămas acasă. Majoritatea sunt tineri.",
		"Aceste probleme, acei oameni, alte cărți, această temă, niciun om, nicio femeie.",
		"O tânără medică și un tânăr actor au fost la o manifestare.",
		"Spun ei că vin peste doi ani.",
		"Criticii îi spune că a greșit. Vecinii au plecat. Părinții a doi copii au venit.",
		"Doi vin mâine, acei care cad. Vreo doi au plecat, iar două fete mari au rămas.",
		"Un bilet de o zi, o oră și un minut. O sută de oameni, un fost ministru.",
		"| Nume | Oraș |\n|---|---|\n| **Ana** | *Iași* |\n\n- `func main()` rulează\n- vezi [pagina](https://exemplu.ro/pagina-cu-litere)",
	} {
		r, err := v.Verifica(t.Context(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !r.Curat || len(r.Semnale) > 0 {
			t.Errorf("%s\n→ %+v", text, r.Semnale)
		}
	}
}

// O potrivire doar după diacritice nu e formă sigură: „minerițe” nu e ce voia să spună „muncii minerite”.
func TestDiacriticeNesigure(t *testing.T) {
	v := verificator(t)
	for _, c := range []struct{ text, gasit, posibil string }{
		{"Ei defineșc termenul.", "defineșc", "definesc"},
		{"Amenințarea constantă a muncii minerite.", "minerite", "minerițe"},
		{"Are o poziție înclinață.", "înclinață", "înclinată"},
	} {
		r, err := v.Verifica(t.Context(), c.text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Semnale) != 1 {
			t.Fatalf("%s: %+v", c.text, r.Semnale)
		}
		s := r.Semnale[0]
		if s.Gasit != c.gasit || s.Fel != FelNecunoscut || len(s.Recomandat) != 0 || !slices.Contains(s.Diacritice, c.posibil) {
			t.Errorf("%s: %+v", c.text, s)
		}
	}
}

func TestExplica(t *testing.T) {
	r, err := verificator(t).Verifica(t.Context(), "Un text bun.", []string{"casele", "xyzq"})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Definitii["casă"]) == 0 {
		t.Errorf("„casele” trebuia explicat prin „casă”: %v", r.Definitii)
	}
	if d, ok := r.Definitii["xyzq"]; !ok || len(d) != 0 {
		t.Error("un cuvânt necunoscut se întoarce cu lista goală")
	}
}

// Pozițiile trebuie să ducă exact la fragmentul semnalat, orice semne ar fi în text.
func FuzzPozitii(f *testing.F) {
	v := verificator(f)
	f.Add("🙂 **o medic** a venit; ei defineşc ce-i cînd.")
	f.Add("a\u0306 `o medic` {{x}} casa\u0306 termen limită\xff o fragment")
	f.Fuzz(func(t *testing.T, text string) {
		r, err := v.Verifica(t.Context(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		lit := []rune(text)
		for _, s := range r.Semnale {
			if string(lit[s.Inceput:s.Sfarsit]) != s.Gasit && !strings.ContainsRune(s.Gasit, '\uFFFD') {
				t.Fatalf("%q la %d-%d nu e %q", string(lit[s.Inceput:s.Sfarsit]), s.Inceput, s.Sfarsit, s.Gasit)
			}
		}
	})
}

func BenchmarkVerifica3000(b *testing.B) {
	v := verificator(b)
	text := strings.Repeat("Maria este o medic cunoscută, iar copiii ei merg la școala din oraș. ", 43)
	for b.Loop() {
		if _, err := v.Verifica(b.Context(), text, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func TestListe(t *testing.T) {
	r, err := verificator(t).Verifica(t.Context(), "Copiii au plătit arendele. O dată pe an schimbă acumulatorii.", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.Corecte, []string{"arendele"}) {
		t.Errorf("corecte: %v", r.Corecte)
	}
	gasite := []string{}
	for _, a := range r.Alege {
		gasite = append(gasite, a.Gasit)
	}
	if !slices.Contains(gasite, "O dată") || !slices.Contains(gasite, "acumulatorii") {
		t.Errorf("alege după sens: %v", gasite)
	}
}
