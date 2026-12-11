package core

import (
	"strings"
	"testing"
	"time"

	"igor/internal/tools/remote"
)

// El examen del parte del correo: el texto dice la
// cuenta con su fecha, y la ruta medular reconoce la
// pregunta por la cuenta sin tragar las órdenes.

func TestTextoParteCorreo(t *testing.T) {
	fecha := time.Date(2026, 12, 10, 23, 30, 0, 0, time.UTC)
	parte := textoParteCorreo([]remote.BuzonCorreo{
		{Usuario: "ezekiel", Total: 177, Hoy: 48, SinLeer: 97},
		{Usuario: "yolaymis", Total: 1, Hoy: 0, SinLeer: 0},
	}, fecha)
	for _, esperado := range []string{
		"parte vigente del 2026-12-10 23:30",
		"ezekiel 177 correos (hoy 48, sin leer 97)",
		"total 178 correos en los buzones (hoy 48, sin leer 97)",
	} {
		if !strings.Contains(parte, esperado) {
			t.Fatalf("al parte le falta %q:\n%s", esperado, parte)
		}
	}
}

func TestPreguntaDeCorreo(t *testing.T) {
	si := []string{
		"¿cuántos correos tengo?",
		"cuantos correos hay sin leer",
		"¿llegaron correos hoy?",
	}
	for _, pregunta := range si {
		if !preguntaDeCorreo(pregunta) {
			t.Fatalf("debió reconocer: %s", pregunta)
		}
	}
	no := []string{
		"envía un correo a yolaymis",
		"¿cuántas películas hay?",
		"revisa el correo de smart-tag",
	}
	for _, pregunta := range no {
		if preguntaDeCorreo(pregunta) {
			t.Fatalf("no debió tragar: %s", pregunta)
		}
	}
}
