package security

import (
	"context"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// P0: un nivel de permiso que la ley no conoce no pasa la
// puerta con ninguna aprobación — ni la bandera de la
// petición ni una expresa vigente. Fail-closed.
func TestPuertaNivelDesconocidoNoPasa(t *testing.T) {
	rara := tools.HerramientaFunc{
		NombreH:  "prueba.rara",
		PermisoH: tools.Permiso(99),
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "no debió correr"}, nil
		},
	}
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	aprobada := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	v := p.Autorizar(aprobada, rara, "")
	if v.Permitido {
		t.Fatal("con la petición aprobada, el nivel desconocido pasó la puerta")
	}
	if !strings.Contains(v.Motivo, "desconocido") {
		t.Errorf("el motivo no nombra el nivel desconocido: %s", v.Motivo)
	}
	ap.Conceder("prueba.rara", "clave", "prueba")
	sinBandera := contrato.Peticion{Quien: contrato.QuienMuse}
	if v := p.Autorizar(sinBandera, rara, "clave"); v.Permitido {
		t.Fatal("con aprobación expresa vigente, el nivel desconocido pasó la puerta")
	}
}
