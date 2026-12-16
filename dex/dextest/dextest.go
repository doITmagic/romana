// Pachetul dextest oferă fixture-ul comun de test: un export SQL mic, în formatul
// dexonline, cu date inventate de noi.
package dextest

import (
	"strings"
)

// Fixture-ul de test: un export SQL mic în formatul dexonline, cu date
// inventate de noi (nicio definiție nu e copiată din export). Textele
// „TEXT-DOOM3-UNIC” și „TEXT-DEX09-UNIC” nu trebuie să iasă niciodată din
// pachet, pentru că DOOM 3 și DEX ’09 au can_distribute=0.

const (
	SubsirDoom3 = "TEXT-DOOM3-UNIC"
	SubsirDex09 = "TEXT-DEX09-UNIC"
)

// tuplu face un rând cu n coloane, implicit '0', cu valorile date (deja în
// sintaxa SQL).
func tuplu(n int, v map[int]string) string {
	c := make([]string, n)
	for i := range c {
		c[i] = "'0'"
		if x, ok := v[i]; ok {
			c[i] = x
		}
	}
	return "(" + strings.Join(c, ",") + ")"
}

func insert(tabel string, randuri ...string) string {
	return "INSERT INTO `" + tabel + "` VALUES " + strings.Join(randuri, ",") + ";\n"
}

// Export întoarce textul SQL al fixture-ului. Imită exportul: comentarii, CREATE TABLE, tabele de prisos și
// ordinea reală (Source și Definition la urmă, dumpuri lipite).
func Export() string {
	q := func(s string) string { return "'" + s + "'" }
	src := func(id, nume, dist string) string {
		return tuplu(29, map[int]string{0: id, 1: q(nume), 3: q("Dicționar inventat"), 18: "NULL", 19: dist})
	}
	// Definition: 0 id, 2 sourceId, 3 lexicon, 4 internalRep, 5 status
	def := func(id, sursa, lexicon, status, text string) string {
		return tuplu(14, map[int]string{0: id, 2: sursa, 3: q(lexicon), 4: q(text), 5: status})
	}
	// Lexeme: 0 id, 2 formNoAccent, 6 description, 14 modelType
	lex := func(id, forma, tip string) string {
		return tuplu(23, map[int]string{0: id, 1: q(forma), 2: q(forma), 5: "NULL", 6: "''", 10: "NULL", 14: q(tip)})
	}
	// InflectedForm: 2 formNoAccent, 4 lexemeId, 5 inflectionId, 6 variant, 7 recommended
	ifl := func(forma, lexem, infl, varianta, recomandat string) string {
		return tuplu(10, map[int]string{2: q(forma), 4: lexem, 5: infl, 6: varianta, 7: recomandat})
	}
	el := func(intrare, lexem string) string { return tuplu(8, map[int]string{1: intrare, 2: lexem}) }
	ed := func(intrare, def, rang string) string { return tuplu(7, map[int]string{1: intrare, 2: def, 4: rang}) }
	infl := func(id, descriere string) string { return tuplu(9, map[int]string{0: id, 1: q(descriere)}) }
	tip := func(id, cod, descriere string) string {
		return tuplu(4, map[int]string{0: id, 1: q(cod), 2: q(descriere)})
	}
	lsrc := func(lexem, sursa string) string { return tuplu(7, map[int]string{1: lexem, 2: sursa}) }

	var b strings.Builder
	b.WriteString("-- MySQL dump 10.19\nSET NAMES utf8mb4;\nCREATE TABLE `Lexeme` (\n  `id` int\n);\n")
	b.WriteString(insert("FullTextIndex", "(1,2,3)", "(4,'x),(y',6)"))
	b.WriteString(insert("ModelType", tip("2", "M", "substantiv masculin"), tip("3", "F", "substantiv feminin"),
		tip("8", "V", "verb"), tip("9", "VT", "verb")))
	b.WriteString(insert("Inflection",
		infl("1", "Substantiv feminin, Nominativ-Acuzativ, singular, nearticulat"),
		infl("3", "Substantiv feminin, Nominativ-Acuzativ, plural, nearticulat"),
		infl("5", "Substantiv feminin, Nominativ-Acuzativ, singular, articulat"),
		infl("50", "Verb, Infinitiv"),
		infl("51", "Verb, Indicativ, prezent, persoana I, singular"),
		infl("52", "Verb, Indicativ, imperfect, persoana I, singular")))
	// 1 casă (F), 2 vroi (V), 3 dejivra (VT), 4 caz-limită (F, fără forme în tabelă), 5 degivra (VT)
	b.WriteString(insert("Lexeme", lex("1", "casă", "F"), lex("2", "vroi", "V"), lex("3", "dejivra", "VT"), lex("4", "caz-limită", "F"),
		lex("5", "degivra", "VT")))
	b.WriteString(insert("InflectedForm",
		ifl("casă", "1", "1", "0", "1"), ifl("case", "1", "3", "0", "1"), ifl("casa", "1", "5", "0", "NULL"),
		ifl("Casă", "1", "1", "0", "1"), // dublură cu literă mare: se contopește
		ifl("vroi", "2", "50", "0", "1"), ifl("vroiam", "2", "52", "1", "0"),
		ifl("dejivra", "3", "50", "0", "1"), ifl("dejivrez", "3", "51", "0", "1"),
		ifl("degivra", "5", "50", "0", "1")))
	b.WriteString(insert("LexemeSource", lsrc("3", "88")))
	// intrările: 10 casă, 20 vroi, 30 dejivra, 31 degivra, 40 caz-limită, 41 zi-lumină (fără lexem), 50 din sursa ascunsă
	b.WriteString(insert("EntryLexeme", el("10", "1"), el("20", "2"), el("30", "3"), el("31", "5"), el("40", "4"), el("50", "1")))
	b.WriteString(insert("EntryDefinition",
		ed("10", "1", "1"), ed("10", "2", "2"), ed("10", "3", "3"), ed("20", "4", "1"), ed("30", "5", "1"),
		ed("40", "6", "1"), ed("41", "7", "1"), ed("10", "8", "4"), ed("50", "9", "1"), ed("31", "11", "1")))
	b.WriteString("-- Dump completed\n-- MySQL dump 10.19\n")
	b.WriteString(insert("Source", src("1", `DEX \'98`, "1"), src("7", "DCR2", "1"), src("27", `DEX \'09`, "0"),
		src("88", "DOOM 3", "0"),
		// can_distribute necunoscut (NULL): se tratează ca nedistribuibil
		src("46", "NECUNOSCUT", "NULL"),
		// sursă ascunsă de dexonline (hidden, coloana 12): nu intră, nici definițiile ei
		tuplu(29, map[int]string{0: "45", 1: "'ASCUNS'", 3: "'x'", 12: "1", 18: "NULL", 19: "1"})))
	b.WriteString(insert("Definition",
		def("1", "1", "casă", "0", `@CASĂ@ #s. f.# Clădire de locuit (a),(b) \"x\". - Din #lat.# @casa@.`),
		def("2", "88", "casă", "0", `@casă@ `+SubsirDoom3+` forma corectă`),
		def("3", "27", "casă", "0", `@CASĂ@ `+SubsirDex09+` alt text`),
		def("4", "1", "vroi", "0", `@VROI@ #vb.# Formă veche pentru a voi.`),
		def("5", "88", "dejivra", "0", `@dejivra@ `+SubsirDoom3+` verb de conjugarea I`),
		def("6", "7", "caz-limită", "0", `@CAZ-LIMITĂ@ #s. n.# Situație la limită, inventată.`),
		def("7", "7", "zi-lumină", "0", `@ZI-LUMINĂ@ #s. f.# Fără lexem legat.`),
		def("8", "1", "casă", "2", "ștearsă"),
		def("9", "45", "casă", "0", "din sursa ascunsă"),
		def("10", "46", "casă", "0", `@casă@ TEXT-LICENTA-NECUNOSCUTA`),
		// o definiție care doar trimite la altă lemă
		def("11", "1", "degivra", "0", `@DEGIVR\'A@ #vb.# I #v.# @dejivra.@`)))
	b.WriteString("-- Dump completed\n")
	return b.String() + ExportSemantic()
}

// ExportSemantic completează fixture-ul cu arbori și legături inventate.
func ExportSemantic() string {
	var b strings.Builder
	entry := func(id string) string { return tuplu(9, map[int]string{0: id}) }
	b.WriteString(insert("Entry", entry("10"), entry("20"), entry("30"), entry("31"),
		entry("40"), entry("41"), entry("50"), entry("60"), entry("70"), entry("80"),
		entry("90"), entry("91"), entry("92")))
	b.WriteString(insert("Tree", "(101,'casă','casă',0,0,0)", "(102,'a vroi','a vroi',0,0,0)", "(103,'zi-lumină','zi-lumină',0,0,0)", "(104,'ascuns','ascuns',1,0,0)"))
	b.WriteString(insert("TreeEntry", "(1,101,10,2,4,0,0)", "(2,102,20,0,0,0,0)", "(3,103,41,0,0,0,0)", "(4,999,10,0,0,0,0)", "(5,101,999,0,0,0,0)", "(6,104,10,0,0,0,0)"))
	b.WriteString(insert("Meaning",
		"(1001,0,0,1,'1.',0,101,'Loc construit pentru a adăposti oameni.',0,0)",
		"(1002,1001,0,2,'1.1.',0,101,'Încăpere pentru odihnă.',0,0)",
		"(1003,0,0,3,'2.',0,101,'SENS-MIXT-RESTRICTIONAT',0,0)",
		"(1004,0,0,4,'3.',0,101,'SENS-CU-SURSA-ASCUNSA',0,0)",
		"(1005,0,0,5,'4.',0,101,'SENS-CU-SURSA-ORFANA',0,0)",
		"(1006,0,0,6,'5.',0,101,'SENS-FARA-SURSE',0,0)",
		"(1007,0,0,7,'6.',0,101,'SENS-CU-LICENTA-NECUNOSCUTA',0,0)",
		"(1008,0,0,8,'7.',0,101,'SENS-RESTRICTIONAT',0,0)",
		"(1009,0,0,1,'1.',0,999,'Arbore inexistent.',0,0)",
		"(1010,999,0,1,'1.',0,101,'Părinte inexistent.',0,0)",
		"(1011,1010,0,1,'1.',0,101,'Strămoș inexistent.',0,0)",
		"(1012,1001,0,1,'1.',0,102,'Părinte din alt arbore.',0,0)",
		"(1013,1013,0,1,'1.',0,101,'Ciclu fără rădăcină.',0,0)",
		"(1014,0,0,1,'1.',0,104,'Sens ascuns.',0,0)"))
	b.WriteString(insert("MeaningSource",
		"(1,1001,1,3,5,0,0)", "(2,1001,7,0,2,0,0)", "(3,1002,1,0,0,0,0)",
		"(4,1003,1,0,0,0,0)", "(5,1003,27,0,0,0,0)",
		"(6,1004,1,0,0,0,0)", "(7,1004,45,0,0,0,0)",
		"(8,1005,1,0,0,0,0)", "(9,1005,999,0,0,0,0)", "(10,1007,46,0,0,0,0)",
		"(11,1008,27,0,0,0,0)", "(12,999,1,0,0,0,0)", "(13,1010,1,0,0,0,0)", "(14,1014,1,0,0,0,0)"))
	b.WriteString(insert("Relation", "(1,1001,102,1,0,0)", "(2,999,102,1,0,0)", "(3,1001,999,1,0,0)", "(4,1010,101,1,0,0)", "(5,1001,104,1,0,0)", "(6,1014,101,1,0,0)"))
	return b.String()
}
