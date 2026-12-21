package core

import "testing"

// El examen de la captura: reconoce el dictado sin
// tragar preguntas ni órdenes.

func TestHechoDictado(t *testing.T) {
	si := []string{
		"Atlas es el servidor futuro de Igor, con una RTX 3090 de 24 GB.",
		"La Legion es el servidor de la casa y espera su batería nueva.",
	}
	for _, texto := range si {
		if !hechoDictado(texto) {
			t.Fatalf("debió reconocer: %s", texto)
		}
	}
	no := []string{
		"¿Qué es Atlas?",
		"revisa la casa",
		"bien",
		"esto es corto",
		"cuando puedas revisa si el disco es el de siempre y me dices",
		"Cuál es el promedio de consumo diario de la corriente",
		"Cuánto es el consumo de corriente de ayer en la casa",
		"Cómo es el consumo de la casa en este ciclo nuevo",
	}
	for _, texto := range no {
		if hechoDictado(texto) {
			t.Fatalf("no debió tragar: %s", texto)
		}
	}
}

func TestRespuestaDeConfirmacion(t *testing.T) {
	if confirma, _ := respuestaDeConfirmacion("bien"); !confirma {
		t.Fatal("bien confirma")
	}
	if _, descarta := respuestaDeConfirmacion("no"); !descarta {
		t.Fatal("no descarta")
	}
	if confirma, descarta := respuestaDeConfirmacion("¿cómo está la casa?"); confirma || descarta {
		t.Fatal("una pregunta no confirma ni descarta")
	}
}
