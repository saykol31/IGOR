package main

import "testing"

// H: solo «accept» sube; lo desconocido es un fallo con
// nombre, nunca una subida por descarte.
func TestDestinoDeVeredicto(t *testing.T) {
	if d, _ := destinoDe(resultadoChequeo{Action: "accept"}); d != destinoSubir {
		t.Fatalf("accept debió subir: %v", d)
	}
	if d, _ := destinoDe(resultadoChequeo{Action: "reject", Reason: "duplicate"}); d != destinoYaEstaba {
		t.Fatalf("reject por duplicate debió contar como ya estaba: %v", d)
	}
	if d, m := destinoDe(resultadoChequeo{Action: "reject", Reason: "unsupported-format"}); d != destinoFallo || m == "" {
		t.Fatalf("reject con motivo debió ser fallo nombrado: %v %q", d, m)
	}
	if d, m := destinoDe(resultadoChequeo{Action: "quarantine"}); d != destinoFallo || m == "" {
		t.Fatalf("un veredicto desconocido debió ser fallo nombrado, no subida: %v %q", d, m)
	}
	if d, _ := destinoDe(resultadoChequeo{Action: ""}); d != destinoFallo {
		t.Fatalf("un veredicto vacío debió ser fallo: %v", d)
	}
}
