// El planificador: divide la intención en etapas con dependencias.
package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"igor/internal/brain"
	"igor/internal/tools"
	"igor/internal/tools/storage"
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

// PlanRevisionCasa es el plan cerrado de vigilar la casa: tomar
// los sentidos locales, el SMART de los discos de esta máquina,
// las instantáneas que la Legion dejó por procesar y sus
// servicios con el veredicto de Jellyfin. Lo cerrado va a regla,
// no al modelo.
func PlanRevisionCasa() TareaPlan {
	pasos := []Paso{
		{Herramienta: "discos.lista", Descripcion: "Volúmenes y su espacio"},
		{Herramienta: "sistema.cpu", Descripcion: "Uso de CPU"},
		{Herramienta: "sistema.ram", Descripcion: "Uso de RAM"},
		{Herramienta: "sistema.uptime", Descripcion: "Tiempo encendida y carga"},
		{Herramienta: "remoto.instantaneas", Descripcion: "Instantáneas de la Legion por procesar"},
		{Herramienta: "remoto.servicios", Descripcion: "Servicios de la Legion y el veredicto de Jellyfin"},
	}
	// El SMART de los discos de esta máquina (R-6): un paso por
	// disco descubierto, cada uno con su disco nombrado. El de
	// la Legion viaja dentro de sus instantáneas y lo evalúa el
	// coordinador al procesarlas.
	for _, disco := range storage.DiscosDelSistema() {
		pasos = append(pasos, Paso{
			Herramienta: "discos.smart",
			Argumentos:  tools.Argumentos{"disco": disco},
			Descripcion: "Salud SMART de " + disco,
		})
	}
	return TareaPlan{
		Titulo:   "Revisión de la casa",
		Objetivo: "Observar el estado de la casa con los sentidos de solo lectura",
		Pasos:    pasos,
	}
}

// PlanServicios es el plan cerrado de consultar los servicios
// de la Legion: un solo paso, la herramienta que los lee por el
// brazo con el veredicto cruzado de Jellyfin. El estado de un
// servicio se consulta, no se delibera.
func PlanServicios() TareaPlan {
	return TareaPlan{
		Titulo:   "Servicios de la Legion",
		Objetivo: "Consultar el estado de los servicios de la Legion por el brazo",
		Pasos: []Paso{
			{Herramienta: "remoto.servicios", Descripcion: "Servicios de la Legion y el veredicto de Jellyfin"},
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
	tarea := "Objetivo: " + objetivo +
		"\nDevuelve SOLO un JSON con esta forma, sin texto alrededor:\n" +
		`{"titulo": "...", "pasos": [{"herramienta": "nombre", "argumentos": {}, "descripcion": "...", "clave_accion": "...", "verificar_con": "herramienta de lectura", "verificar_args": {}, "verificar_espera": "valor exacto que la verificación debe rendir: su estado o su texto completo"}]}` +
		"\nUsa únicamente herramientas de la lista (están en tu memoria, como referencia). Si el objetivo se cumple solo observando, usa herramientas de lectura." +
		"\nTodo paso que escriba o destruya debe declarar verificar_con y verificar_espera: sin efecto comprobado, el plan se detiene. Todo plan con pasos que escriban o destruyan abre observando: al menos un paso de lectura antes del primer efecto (OBSERVAR); sin observación previa en el mismo plan, el supervisor lo detiene."
	return p.pedirPlan(ctx, brain.Partes{
		Tarea:   tarea,
		Memoria: "Herramientas disponibles:\n" + p.catalogo(),
	}, objetivo, false)
}

// catalogo rinde las herramientas del registro como la
// lista que el cerebro ve al planificar.
func (p *Planificador) catalogo() string {
	var sb strings.Builder
	for _, h := range p.registro.Lista() {
		fmt.Fprintf(&sb, "- %s (%s): %s\n", h.Nombre(), h.Permiso(), h.Descripcion())
	}
	return sb.String()
}

// pedirPlan ensambla las partes en la arena, lo piensa y
// valida el plan devuelto: el camino común de planificar y
// replanificar. Las partes llegan repartidas por su
// naturaleza (B04-5): el catálogo es referencia y viaja en
// la región de memoria; el informe de la vuelta anterior
// es lo observado y viaja en la de observación; en la de
// tarea quedan el objetivo y las instrucciones, que sí
// caben en sus 192.
func (p *Planificador) pedirPlan(ctx context.Context, partes brain.Partes, objetivo string, permiteFinal bool) (TareaPlan, error) {
	partes.Identidad = p.identidad
	sistema, mensajes := p.arena.EnsamblarCtx(ctx, partes)
	resp, err := p.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: p.arena.Reserva})
	if err != nil {
		return TareaPlan{}, err
	}
	plan, err := p.interpretarPlan(resp.Texto, objetivo)
	if err != nil {
		return plan, err
	}
	if len(plan.Pasos) == 0 && !permiteFinal {
		// El plan inicial vacío con «final» declaraba el
		// objetivo cumplido sin ejecutar nada: el final
		// solo vale al replanificar sobre hechos (medias
		// repasada 2026-12-15).
		return TareaPlan{}, fmt.Errorf("plan vacío: el objetivo no se declara cumplido sin pasos")
	}
	return plan, nil
}

// Replanificar devuelve el informe de una ejecución al
// cerebro y le pide el veredicto del ciclo (B-04): o el
// objetivo ya quedó cumplido — un plan sin pasos y el
// campo «final» con el resumen para Esequiel — o falta
// algo, y propone SOLO los pasos siguientes. El informe
// sale de las manos (lo rindió el ejecutor), no del
// modelo: el cerebro decide sobre hechos.
func (p *Planificador) Replanificar(ctx context.Context, objetivo, informe string) (TareaPlan, error) {
	if p.cerebro == nil {
		return TareaPlan{}, fmt.Errorf("sin cerebro: no se puede replanificar")
	}
	tarea := "Objetivo: " + objetivo +
		"\nSi el objetivo YA está cumplido con lo ejecutado, devuelve un plan sin pasos y el campo \"final\" con el resumen para Esequiel." +
		"\nSi falta algo, propón SOLO los pasos siguientes: no repitas los ya ejecutados." +
		"\nDevuelve SOLO un JSON con esta forma, sin texto alrededor:\n" +
		`{"titulo": "...", "final": "...", "pasos": [{"herramienta": "nombre", "argumentos": {}, "descripcion": "...", "clave_accion": "...", "verificar_con": "herramienta de lectura", "verificar_args": {}, "verificar_espera": "valor exacto que la verificación debe rendir: su estado o su texto completo"}]}` +
		"\nUsa únicamente herramientas de la lista (están en tu memoria, como referencia). Todo paso que escriba o destruya debe declarar verificar_con y verificar_espera: sin efecto comprobado, el plan se detiene. Todo plan con pasos que escriban o destruyan abre observando: al menos un paso de lectura antes del primer efecto (OBSERVAR); sin observación previa en el mismo plan, el supervisor lo detiene."
	return p.pedirPlan(ctx, brain.Partes{
		Tarea:       tarea,
		Memoria:     "Herramientas disponibles:\n" + p.catalogo(),
		Observacion: "Informe de la ejecución anterior:\n" + informe,
	}, objetivo, true)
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
	if len(plan.Pasos) == 0 && plan.Final == "" {
		// Un plan sin pasos y sin declaración no es un plan
		// (B04-1): la ausencia de trabajo no prueba el
		// cumplimiento de nada.
		return TareaPlan{}, fmt.Errorf("plan vacío: sin pasos y sin declaración de cumplimiento")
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
