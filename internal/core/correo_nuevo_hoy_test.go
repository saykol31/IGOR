package core

import (
	"context"
	"strings"
	"testing"
)

// Fallo de Esequiel, 2026-12-20: «algún correo nuevo» se
// responde corto y natural con el total entrado hoy, no
// con el parte entero ni números viejos de memoria.
func TestCorreoNuevoHoyRespuestaCorta(t *testing.T) {
	si := []string{
		"¿tengo algún correo nuevo?",
		"algún correo nuevo",
		"¿hay correos nuevos hoy?",
		"cuántos correos nuevos tengo hoy",
		"¿llegaron correos hoy?",
	}
	for _, texto := range si {
		if !pideCorreoNuevoHoy(texto) {
			t.Errorf("debió pedir correo nuevo de hoy: %q", texto)
		}
		if r := rutaRealAproximada(Peticion{Quien: QuienEsequiel}, texto, texto); r != "reflejo-medular" {
			t.Errorf("%q ruta=%q, quiero reflejo-medular", texto, r)
		}
	}
	no := []string{
		"¿tengo algún correo importante nuevo?",
		"dame el resumen del correo nuevo",
		"¿tengo correo nuevo de killough?",
		"envía un correo nuevo",
	}
	for _, texto := range no {
		if pideCorreoNuevoHoy(texto) {
			t.Errorf("no debió pedir solo la cuenta de hoy: %q", texto)
		}
	}

	c, _ := coordinadorCorreoResumen(t) // ezekiel: hoy 37
	resp, err := c.responder(context.Background(), Peticion{Quien: QuienEsequiel}, 0, "¿tengo algún correo nuevo?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Sí. Hoy tienes 37 correos nuevos." {
		t.Fatalf("respuesta=%q", resp)
	}
	for _, prohibido := range []string{"total", "sin leer", "America/Chicago", "uid"} {
		if strings.Contains(resp, prohibido) {
			t.Errorf("respuesta corta no debe traer %q: %q", prohibido, resp)
		}
	}
}
