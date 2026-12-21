package core

import (
	"context"
	"strings"
	"testing"

	"igor/internal/tools/remote"
)

// Fallo de Esequiel, 2026-12-20: «cuántos correos tengo
// en total» sumó todos los buzones de la casa (554) desde
// la ficha vieja. Es su buzón (508), contado en vivo.
func TestCorreoTotalSoloSuBuzonEnVivo(t *testing.T) {
	si := []string{
		"¿cuántos correos tengo en total?",
		"¿cuántos correos tengo en mi buzón?",
		"¿cuántos correos hay en mi buzón?",
		"total de correos en mi buzón",
	}
	for _, texto := range si {
		if !pideCorreoTotal(texto) {
			t.Errorf("debió pedir solo el total de su buzón: %q", texto)
		}
		if r := rutaRealAproximada(Peticion{Quien: QuienEsequiel}, texto, texto); r != "reflejo-medular" {
			t.Errorf("%q ruta=%q, quiero reflejo-medular", texto, r)
		}
	}
	no := []string{
		"¿cuántos correos tengo sin leer?",
		"¿tengo algún correo nuevo?",
		"¿cuántos correos importantes tengo?",
		"dame el resumen del correo",
		"¿cuántos correos hay en todos los buzones?",
		"¿cuántos correos tengo de killough?",
	}
	for _, texto := range no {
		if pideCorreoTotal(texto) {
			t.Errorf("no debió pedir solo el total de su buzón: %q", texto)
		}
	}

	brazo := &brazoMentira{buzones: []remote.BuzonCorreo{
		{Usuario: "ezekiel", Total: 508, Hoy: 26, SinLeer: 172},
		{Usuario: "yolaymis", Total: 34, Hoy: 3, SinLeer: 3},
		{Usuario: "postmaster", Total: 12, Hoy: 2, SinLeer: 4},
	}}
	c, _ := coordinadorConMentira(t, brazo)
	resp, err := c.responder(context.Background(), Peticion{Quien: QuienEsequiel}, 0, "¿cuántos correos tengo en total?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Tienes 508 correos en tu buzón." {
		t.Fatalf("respuesta=%q", resp)
	}
	for _, prohibido := range []string{"554", "buzones", "hoy", "sin leer", "uid"} {
		if strings.Contains(resp, prohibido) {
			t.Errorf("respuesta corta no debe traer %q: %q", prohibido, resp)
		}
	}
}
