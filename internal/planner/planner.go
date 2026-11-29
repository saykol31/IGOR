// El planificador: divide la intención en etapas con dependencias.
package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"igor/internal/brain"
	"igor/internal/tools"
)

// Planificador convierte un objetivo en un plan de pasos. Tiene
// dos manos: las reglas de la casa para lo conocido (revisar la
// casa entera es siempre el mismo plan) y el cerebro para lo
// abierto, que propone pasos en JSON y el registro los valida:
// una herramienta que no existe no entra en el plan.
type Planificador struct {
	cerebro   brain.Cerebro
	registro  *tools.Registro
	arena     brain.Presupuesto
	identidad string
}

// NuevoPlanificador crea el planificador con sus piezas.
func NuevoPlanificador(c brain.Cerebro, r *tools.Registro, arena brain.Presupuesto, identidad string) *Planificador {
	return &Planificador{cerebro: c, registro: r, arena: arena, identidad: identidad}
}

// PlanRevisionCasa es el plan cerrado de vigilar la casa: leer la
// última instantánea y tomar los sentidos locales. Lo cerrado va
// a regla, no al modelo.
func PlanRevisionCasa() TareaPlan {
	return TareaPlan{
		Titulo:   "Revisión de la casa",
		Objetivo: "Observar el estado de la casa con los sentidos de solo lectura",
		Pasos: []Paso{
			{Herramienta: "discos.lista", Descripcion: "Volúmenes y su espacio"},
			{Herramienta: "sistema.cpu", Descripcion: "Uso de CPU"},
			{Herramienta: "sistema.ram", Descripcion: "Uso de RAM"},
			{Herramienta: "sistema.uptime", Descripcion: "Tiempo encendida y carga"},
			{Herramienta: "servicios.docker", Descripcion: "Contenedores"},
		},
	}
}

// Planificar pide al cerebro un plan para un objetivo abierto y lo
// valida contra el registro. Si el cerebro no responde, devuelve
// el error: el coordinador decide degradar a modo script.
func (p *Planificador) Planificar(ctx context.Context, objetivo string) (TareaPlan, error) {
	if p.cerebro == nil {
		return TareaPlan{}, fmt.Errorf("sin cerebro: no se puede planificar lo abierto")
	}
	var catalogo strings.Builder
	for _, h := range p.registro.Lista() {
		fmt.Fprintf(&catalogo, "- %s (%s): %s\n", h.Nombre(), h.Permiso(), h.Descripcion())
	}
	tarea := "Objetivo: " + objetivo + "\n\nHerramientas disponibles:\n" + catalogo.String() +
		"\nDevuelve SOLO un JSON con esta forma, sin texto alrededor:\n" +
		`{"titulo": "...", "pasos": [{"herramienta": "nombre", "argumentos": {}, "descripcion": "..."}]}` +
		"\nUsa únicamente herramientas de la lista. Si el objetivo se cumple solo observando, usa herramientas de lectura."
	sistema, mensajes := p.arena.Ensamblar(brain.Partes{Identidad: p.identidad, Tarea: tarea})
	resp, err := p.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: p.arena.Reserva})
	if err != nil {
		return TareaPlan{}, err
	}
	return p.interpretarPlan(resp.Texto, objetivo)
}

// interpretarPlan extrae y valida el JSON del plan propuesto.
func (p *Planificador) interpretarPlan(texto, objetivo string) (TareaPlan, error) {
	inicio := strings.Index(texto, "{")
	fin := strings.LastIndex(texto, "}")
	if inicio < 0 || fin <= inicio {
		return TareaPlan{}, fmt.Errorf("el cerebro no devolvió un plan legible")
	}
	var plan TareaPlan
	if err := json.Unmarshal([]byte(texto[inicio:fin+1]), &plan); err != nil {
		return TareaPlan{}, fmt.Errorf("plan ilegible: %w", err)
	}
	if plan.Titulo == "" {
		plan.Titulo = objetivo
	}
	plan.Objetivo = objetivo
	for i, paso := range plan.Pasos {
		if _, ok := p.registro.Obtener(paso.Herramienta); !ok {
			return TareaPlan{}, fmt.Errorf("el plan propone una herramienta que no existe: %s (paso %d)", paso.Herramienta, i+1)
		}
	}
	return plan, nil
}
