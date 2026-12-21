package core

import (
	"context"
	"strings"
	"testing"
)

// Fallo de Esequiel, 2026-12-20: «cuántos correos tengo
// sin leer» se responde corto con el total sin leer del
// buzón, sin parte entero y sin andamiaje interno
// («cuenta exacta de la mano» es para consumo de Igor).
func TestCorreoSinLeerRespuestaCorta(t *testing.T) {
	si := []string{
		"¿cuántos correos tengo sin leer?",
		"cuantos correos hay sin leer",
		"¿tengo algún correo sin leer?",
		"correos sin leer en mi buzón",
	}
	for _, texto := range si {
		if !pideCorreoSinLeer(texto) {
			t.Errorf("debió pedir solo la cuenta sin leer: %q", texto)
		}
		if r := rutaRealAproximada(Peticion{Quien: QuienEsequiel}, texto, texto); r != "reflejo-medular" {
			t.Errorf("%q ruta=%q, quiero reflejo-medular", texto, r)
		}
	}
	no := []string{
		"¿tengo algún correo importante sin leer?",
		"dame el resumen de los correos sin leer",
		"marca los correos sin leer como leídos",
		"¿cuántos correos sin leer tengo de hoy?",
		"¿tengo correo sin leer de killough?",
	}
	for _, texto := range no {
		if pideCorreoSinLeer(texto) {
			t.Errorf("no debió pedir solo la cuenta sin leer: %q", texto)
		}
	}

	c, _ := coordinadorCorreoResumen(t) // ezekiel: sin leer 181
	resp, err := c.responder(context.Background(), Peticion{Quien: QuienEsequiel}, 0, "¿cuántos correos tengo sin leer?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Tienes 181 correos sin leer." {
		t.Fatalf("respuesta=%q", resp)
	}
	for _, prohibido := range []string{"cuenta exacta", "total", "hoy", "America/Chicago", "uid"} {
		if strings.Contains(resp, prohibido) {
			t.Errorf("respuesta corta no debe traer %q: %q", prohibido, resp)
		}
	}
}
