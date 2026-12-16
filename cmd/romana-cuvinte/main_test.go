package main

import (
	"github.com/doITmagic/romana/dex"
	"strings"
	"testing"
)

func TestNuAcceptaXMLPartial(t *testing.T) {
	if citeste(strings.NewReader("<pdf2xml></pdf2xml>"), func(dex.ArticolDOOM) error { return nil }) == nil {
		t.Fatal("XML gol acceptat")
	}
}
