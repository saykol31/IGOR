package core

import (
	"strings"
	"testing"
	"time"
)

// El examen del parte de actualizaciones: la pregunta se
// reconoce sin tragar la orden de aplicar, y el parte
// dice la cerca.

func TestPreguntaDeActualizaciones(t *testing.T) {
	si := []string{
		"¿cuántas actualizaciones hay pendientes?",
		"¿quedan actualizaciones en el servidor?",
	}
	for _, pregunta := range si {
		if !preguntaDeActualizaciones(pregunta) {
			t.Fatalf("debió reconocer: %s", pregunta)
		}
	}
	no := []string{
		"actualiza el servidor",
		"aplica las actualizaciones",
		"¿cómo está la casa?",
	}
	for _, pregunta := range no {
		if preguntaDeActualizaciones(pregunta) {
			t.Fatalf("no debió tragar: %s", pregunta)
		}
	}
}

func TestTextoParteActualizaciones(t *testing.T) {
	parte := textoParteActualizaciones([]string{"tailscale", "openmediavault"},
		time.Date(2026, 12, 11, 0, 20, 0, 0, time.Local))
	for _, palabra := range []string{"2 paquetes pendientes", "tailscale",
		"Aplicarlas es orden de Esequiel"} {
		if !strings.Contains(parte, palabra) {
			t.Fatalf("el parte no dice %q: %s", palabra, parte)
		}
	}
	vacio := textoParteActualizaciones(nil, time.Now())
	if !strings.Contains(vacio, "ningún paquete pendiente") {
		t.Fatalf("el parte vacío miente: %s", vacio)
	}
}
