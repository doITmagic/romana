package verifica

import (
	"os"
	"path/filepath"
	"regexp"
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

// „sînt” nu are voie să dea „sânt”, care e alt cuvânt.
func TestGrafieVecheAFi(t *testing.T) {
	v := verificator(t)
	for text, vreau := range map[string]string{
		"Eu sînt aici.": "sunt", "Sînt sigur.": "Sunt", "Noi sîntem acasă.": "suntem", "Voi sînteți gata.": "sunteți",
	} {
		t.Run(vreau, func(t *testing.T) {
			r, err := v.Verifica(t.Context(), text, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Semnale) != 1 || r.Semnale[0].Fel != FelScriere || !slices.Equal(r.Semnale[0].Recomandat, []string{vreau}) {
				t.Errorf("voiam un singur semnal cu %q; am primit %+v", vreau, r.Semnale)
			}
		})
	}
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

// Textul corectat primește numai formele sigure; restul textului rămâne literă cu literă.
func TestTextCorectat(t *testing.T) {
	v := verificator(t)
	for _, c := range []struct{ text, vreau string }{
		{"Cînd a venit, sînt sigur că un rudă a plecat.", "Când a venit, sunt sigur că o rudă a plecat."},
		{"Maria este o medic bună.\n\nVecinii a plecat – „devreme”.", "Maria este un medic bună.\n\nVecinii au plecat – „devreme”."},
		{"Copiii merg la școală.", ""},                                      // nimic de pus
		{"Este un conflict generațional.", ""},                              // necunoscut: fără formă sigură
		{"Este o **femeie** gravida.", ""},                                  // semne Markdown în interior: rămâne semnal
		{"Am văzut minerite și o medic.", "Am văzut minerite și un medic."}, // posibilitățile după diacritice nu se pun
	} {
		r, err := v.Verifica(t.Context(), c.text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if r.Corectat != c.vreau {
			t.Errorf("%q\n→ %q\nvoiam %q\n%+v", c.text, r.Corectat, c.vreau, r.Semnale)
		}
		for _, s := range r.Semnale {
			if s.Aplicat != (c.vreau != "" && len(s.Recomandat) == 1) {
				t.Errorf("%q: semnalul %q are aplicat=%v", c.text, s.Gasit, s.Aplicat)
			}
		}
	}
}

// Cuvintele apropiate sunt ghicite: stau în câmpul lor, niciodată în „recomandat” și niciodată în textul corectat.
func TestApropiate(t *testing.T) {
	v := verificator(t)
	for text, vreau := range map[string]string{
		"Voi semalați greșelile.": "semnalați", "Sunt clauzele contractale.": "contractuale", "Sunt instalații frigorice.": "frigorifice",
	} {
		r, err := v.Verifica(t.Context(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Semnale) != 1 || r.Semnale[0].Fel != FelNecunoscut || !slices.Contains(r.Semnale[0].Apropiate, vreau) ||
			len(r.Semnale[0].Apropiate) > 8 || len(r.Semnale[0].Recomandat) > 0 || r.Corectat != "" {
			t.Errorf("%q: voiam %q între apropiate, fără formă sigură; am primit %+v, corectat %q", text, vreau, r.Semnale, r.Corectat)
		}
	}
}

// Când greșeala e în terminație, forma bună vine între formele cuvântului de bază, cu ce formă este.
func TestFormeAleBazei(t *testing.T) {
	v := verificator(t)
	for text, vreau := range map[string]string{
		"Trebuie să remediaze defectul.": "remedieze", "Costul exploatarei a crescut.": "exploatării", "Am citit două recenzi.": "recenzii",
	} {
		r, err := v.Verifica(t.Context(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		gasit := false
		for _, s := range r.Semnale {
			for _, b := range s.FormeBaza {
				for _, f := range b.Forme {
					gasit = gasit || f.Forma == vreau && f.Ce != ""
				}
			}
		}
		if !gasit || r.Corectat != "" {
			t.Errorf("%q: voiam %q între formele bazei; am primit %+v", text, vreau, r.Semnale)
		}
	}
}

// Potrivirea e slabă când niciun cuvânt apropiat nu e la o singură literă distanță.
func TestPotrivireSlaba(t *testing.T) {
	v := verificator(t)
	for text, slaba := range map[string]bool{"Voi semalați greșelile.": false, "Sunt instalații frigorice.": false, "Sunt mai recunoștitoare.": true, "Este un conflict generațional.": true} {
		r, err := v.Verifica(t.Context(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Semnale) != 1 || r.Semnale[0].Slaba != slaba {
			t.Errorf("%q: voiam potrivire slabă = %v; am primit %+v", text, slaba, r.Semnale)
		}
	}
}

// La un cuvânt cu cratimă se caută partea necunoscută, iar restul se lipește la loc.
func TestApropiateCuCratima(t *testing.T) {
	v := verificator(t)
	r, err := v.Verifica(t.Context(), "L-am văzut izoland-o de restul.", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Semnale) != 1 || !slices.Contains(r.Semnale[0].Apropiate, "izolând-o") {
		t.Errorf("voiam „izolând-o” între apropiate; am primit %+v", r.Semnale)
	}
}

// Un cuvânt stâlcit nu trece drept prescurtare sau derivat.
func TestStalciteRamanSemnalate(t *testing.T) {
	v := verificator(t)
	for _, text := range []string{"A fost o piesă inv. Apoi a plecat.", "A fost o nevoe mare.", "Au lucrile gata. apoi pleacă.", "Voi reîntregeți lista.", "Este neînregistrte."} {
		r, err := v.Verifica(t.Context(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Semnale) != 1 || r.Semnale[0].Fel != FelNecunoscut {
			t.Errorf("%q: voiam un cuvânt necunoscut; am primit %+v", text, r.Semnale)
		}
	}
}

// douaVariante ține locul unui tipar care se construia pentru fiecare cuvânt; trebuie să dea același răspuns.
func TestDouaVariante(t *testing.T) {
	for _, p := range []string{"coperți", "coperte", "arende", "pl", "a", "ă-b", "s."} {
		q := regexp.QuoteMeta(p)
		tipar := regexp.MustCompile(`(?:^|[^\p{L}\p{N}_-])` + q + `\s*/\s*\p{L}|\p{L}\s*/\s*` + q + `(?:$|[^\p{L}\p{N}_-])`)
		for _, a := range []string{
			"copertă s. f., g.-d. art. coperții/copertei; pl. coperți/coperte", "pl. coperte / coperți", "pl. coperte/\tcoperți.",
			"coperți", "coperți/", "/coperți", "xcoperți/coperte", "coperte/coperților", "coperți/ 3", "3/coperți", "coperte-/coperți",
			"arendă s. f., pl. arende", "pl. arende/arenzi; arende", "a/a", "a /ă-b", "ă-b/ a", "s./s.", "pl/pl", "", "ș/coperte ș",
		} {
			if am, vreau := douaVariante(a, p), tipar.MatchString(a); am != vreau {
				t.Errorf("douaVariante(%q, %q) = %v, tiparul dă %v", a, p, am, vreau)
			}
		}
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
		"Factura nr. 12 din nr. crt. 3, fact. din mai, este pentru dvs. și a rămas la pct. 4.",
		"Sumele neînregistrate, avansul nerestituit, formularul necompletat și fișierul redenumit; neprimind răspuns, a plecat.",
		"Vezi autorizatie-construire.jpg, tabel_final.xlsx și pagina exemplu.ro.",
		"Vezi fact. HP 20871 și nr. inv. DC-3323. Contestatorul a scris, iar cererea contestatorului a fost primită.",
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
