package security

import (
	"reflect"
	"testing"
)

func TestBajas4AprobacionesOrdenYHash(t *testing.T) {
	a := NuevasAprobaciones()
	for _, n := range []string{"c", "a", "b"} {
		a.Conceder("herr", n, n)
	}
	var got []string
	for _, s := range a.Pendientes() {
		got = append(got, s.ClaveAccion)
	}
	if !reflect.DeepEqual(got, []string{"c", "a", "b"}) {
		t.Fatalf("orden pendientes %q", got)
	}
	x := ClaveAccionCanonica("h", "e", map[string]any{"f": func() {}})
	y := ClaveAccionCanonica("h", "e", map[string]any{"g": make(chan int)})
	if x == y {
		t.Fatalf("no serializables comparten hash %s", x)
	}
}
