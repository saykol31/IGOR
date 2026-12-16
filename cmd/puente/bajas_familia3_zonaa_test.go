package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Bajas familia 3, zona A (UTF-8): recortar un cuerpo de
// error no parte la runa que cae en el borde.
func TestRecortarNoParteUTF8(t *testing.T) {
	s := strings.Repeat("a", 199) + "á" + strings.Repeat("b", 100)
	got := recortar(s)
	if !utf8.ValidString(got) {
		t.Fatalf("recortar partió una runa: %q", got)
	}
	if got != strings.Repeat("a", 199)+"á…" {
		t.Fatalf("recortar = %q, quiero 200 runas y la elipsis", got)
	}
	if recortar("corto á") != "corto á" {
		t.Fatal("un texto corto no se recorta")
	}
}
