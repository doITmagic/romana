package doom

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const xmlInventat = `<?xml version="1.0"?>
<!DOCTYPE pdf2xml SYSTEM "pdf2xml.dtd">
<pdf2xml>
<page number="214" width="510">
 <text top="83" left="54" width="35" height="11" font="0"><b>prefață</b></text>
</page>
<page number="215" width="510">
 <fontspec id="0" size="8"/>
 <fontspec id="1" size="5"/>
 <text top="62" left="60" width="35" height="11" font="0"><b>antet</b></text>
 <text top="83" left="60" width="38" height="11" font="0"><b>!+luminel</b></text>
 <text top="85" left="98" width="3" height="6" font="1"><b>1</b></text>
 <text top="82" left="101" width="25" height="11" font="0"> (a ~) </text>
 <text top="82" left="126" width="49" height="11" font="0">verb inventat</text>
 <text top="83" left="264" width="36" height="11" font="0"><b>noruleţ</b></text>
 <text top="82" left="300" width="65" height="11" font="0"> alt articol</text>
 <text top="92" left="68" width="96" height="11" font="0">cu o continuare</text>
 <text top="104" left="60" width="34" height="11" font="0"><b>lumin<u>e</u>l</b></text>
 <text top="104" left="94" width="3" height="6" font="1"><b>2</b></text>
 <text top="103" left="97" width="62" height="11" font="0"> substantiv</text>
 <text top="114" left="60" width="13" height="11" font="0"><b>mal</b></text>
 <text top="114" left="73" width="2" height="11" font="0"><b> </b></text>
 <text top="114" left="75" width="21" height="11" font="0"><b>stelar</b></text>
 <text top="113" left="96" width="12" height="11" font="0"> s. n.</text>
</page>
<page number="216" width="510">
 <text top="83" left="62" width="80" height="11" font="0">continuă pe pagina următoare</text>
 <text top="94" left="54" width="26" height="11" font="0"><b>vântel</b></text>
 <text top="94" left="80" width="45" height="11" font="0"> s. m.</text>
 <text top="104" left="54" width="56" height="11" font="0"><b>(a ~) înnoruci</b></text>
 <text top="104" left="110" width="45" height="11" font="0"> vb.</text>
</page>
<page number="1141" width="510">
 <text top="83" left="60" width="35" height="11" font="0"><b>anexă</b></text>
</page>
</pdf2xml>`

func TestCitesteColoaneSiOmonime(t *testing.T) {
	var got []Articol
	err := Citeste(strings.NewReader(xmlInventat), func(a Articol) error {
		got = append(got, a)
		return nil
	})
	want := []Articol{
		{Titlu: "luminel", Text: "!+luminel¹ (a ~) verb inventat cu o continuare", Pagina: 215},
		{Titlu: "luminel", Text: "lumine\u0301l² substantiv", Pagina: 215},
		{Titlu: "mal stelar", Text: "mal stelar s. n.", Pagina: 215},
		{Titlu: "noruleț", Text: "noruleț alt articol continuă pe pagina următoare", Pagina: 215},
		{Titlu: "vântel", Text: "vântel s. m.", Pagina: 216},
		{Titlu: "înnoruci", Text: "(a ~) înnoruci vb.", Pagina: 216},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Citeste: %+v, %v; aștept %+v", got, err, want)
	}
}

func TestCitesteEroare(t *testing.T) {
	stop := errors.New("stop")
	if err := Citeste(strings.NewReader(xmlInventat), func(Articol) error { return stop }); !errors.Is(err, stop) {
		t.Errorf("eroarea apelantului: %v", err)
	}
	for _, xml := range []string{"<altceva/>", "<pdf2xml><page>", "<pdf2xml/>"} {
		if err := Citeste(strings.NewReader(xml), func(Articol) error { return nil }); err == nil {
			t.Errorf("a acceptat XML fără articole: %q", xml)
		}
	}
}
