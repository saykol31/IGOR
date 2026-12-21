package main

import "testing"

// Puerta de identidad 2026-12-16: el «Hola» de Ezekiel (iPhone)
// entró cuando el par aún era cycle31 y se descartó en silencio.
func TestEsParAutorizado(t *testing.T) {
	par := "0x0403ffb45c061c88106c0708a6ac18a8bf5c9b9b34b8221f1ed5db2de8bd687ed149bed3babf42d369124d25fb6fb62eb0371c856cf42d4e3295e3d188d38366d7"
	if !esParAutorizado(par, par) {
		t.Fatal("el par exacto debe pasar")
	}
	if esParAutorizado("0x04d88d0f0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000d070", par) {
		t.Fatal("otro remitente no debe pasar")
	}
	if esParAutorizado("", par) || esParAutorizado(par, "") {
		t.Fatal("vacío nunca pasa")
	}
}
