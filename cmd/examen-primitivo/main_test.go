package main

import (
	"bytes"
	"testing"

	"igor/internal/brain"
)

// Medias repasada: el examen que falla sale con código de fallo.
func TestCorrerExamenCuentaFallas(t *testing.T) {
	casos := []casoExamen{
		{brain.Evento{Texto: "bien"}, "normal"},
		{brain.Evento{Texto: "mal"}, "correo"},
		{brain.Evento{Texto: "sin motor"}, "normal"},
	}
	var salida bytes.Buffer
	fallas := correrExamen(casos, func(ev brain.Evento) (brain.Veredicto, bool) {
		switch ev.Texto {
		case "bien":
			return brain.Veredicto{Clase: "normal"}, true
		case "mal":
			return brain.Veredicto{Clase: "anomalia"}, true
		default:
			return brain.Veredicto{}, false
		}
	}, &salida)
	if fallas != 2 {
		t.Fatalf("fallas=%d, quiero 2; salida:\n%s", fallas, salida.String())
	}
}
