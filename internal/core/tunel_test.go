package core

import "testing"

// El examen de la ruta del túnel: reconoce la pregunta
// por la salida sin tragar la del estado del servicio.

func TestPreguntaDeTunel(t *testing.T) {
	si := []string{
		"¿por qué ip sale qbittorrent?",
		"qué ip de salida tiene qbittorrent",
		"¿el túnel de qbittorrent está en pie?",
	}
	for _, pregunta := range si {
		if !preguntaDeTunel(pregunta) {
			t.Fatalf("debió reconocer: %s", pregunta)
		}
	}
	no := []string{
		"¿está qbittorrent arriba?",
		"¿cuál es la ip de la impresora?",
		"pausa qbittorrent",
	}
	for _, pregunta := range no {
		if preguntaDeTunel(pregunta) {
			t.Fatalf("no debió tragar: %s", pregunta)
		}
	}
}
