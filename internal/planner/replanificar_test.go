package planner

import (
	"context"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/tools"
)

// cerebroGuion es un cerebro de mentira con las respuestas
// escritas: anota lo que se le pidió pensar.
type cerebroGuion struct {
	respuestas []string
	llamadas   int
	pedidos    []string
}

func (c *cerebroGuion) Pensar(_ context.Context, p brain.Peticion) (brain.Respuesta, error) {
	var sb strings.Builder
	sb.WriteString(p.Sistema)
	for _, m := range p.Mensajes {
		sb.WriteString("\n")
		sb.WriteString(m.Contenido)
	}
	c.pedidos = append(c.pedidos, sb.String())
	r := c.respuestas[c.llamadas]
	c.llamadas++
	return brain.Respuesta{Texto: r}, nil
}

func (c *cerebroGuion) Salud(context.Context) (string, bool) { return "", false }

func planificadorDePrueba(c brain.Cerebro) *Planificador {
	r := tools.NuevoRegistro()
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	arena := brain.Presupuesto{
		VentanaTotal: 1000000, Reserva: 256,
		Regiones: map[string]int{
			brain.RegionIdentidad: 10000, brain.RegionTarea: 900000,
			brain.RegionMemoria: 10000, brain.RegionObservacion: 10000,
			brain.RegionConversacion: 10000, brain.RegionContingencia: 192,
			brain.RegionReserva: 256,
		},
	}
	return NuevoPlanificador(c, r, arena, "identidad de prueba")
}

// B-04: el informe de la ejecución vuelve en la tarea del
// replán, y la declaración de cumplimiento llega en el
// campo «final», sin pasos.
func TestReplanificarConFinal(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "cierre", "final": "La casa está en orden", "pasos": []}`,
	}}
	p := planificadorDePrueba(c)
	plan, err := p.Replanificar(context.Background(), "mirar la casa",
		"INFORME-MARCA: todo leído, sin novedad")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Final != "La casa está en orden" || len(plan.Pasos) != 0 {
		t.Fatalf("el veredicto no llegó: %+v", plan)
	}
	if !strings.Contains(c.pedidos[0], "INFORME-MARCA") {
		t.Fatalf("el informe no viajó en la tarea:\n%s", c.pedidos[0])
	}
	if plan.Objetivo != "mirar la casa" {
		t.Fatalf("el objetivo del ciclo se conserva: %q", plan.Objetivo)
	}
}

// B-04: si falta algo, el replán trae los pasos siguientes
// y ningún «final».
func TestReplanificarConPasos(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "siguiente", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer otra vez"}]}`,
	}}
	p := planificadorDePrueba(c)
	plan, err := p.Replanificar(context.Background(), "mirar la casa", "informe parcial")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Final != "" || len(plan.Pasos) != 1 || plan.Pasos[0].Herramienta != "prueba.leer" {
		t.Fatalf("el plan siguiente no llegó: %+v", plan)
	}
}
