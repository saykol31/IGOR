// La cola de trabajos.
package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"igor/internal/memory"
	"igor/internal/planner"
)

// Cola registra los trabajos en la memoria y los sirve a los
// trabajadores. El registro en la base es la fuente de verdad de
// los estados Y del plan (R-5): el plan viaja persistido con la
// tarea; el mapa del proceso es solo la vía rápida para los
// trabajos nacidos en esta vida.
type Cola struct {
	memoria  *memory.Almacen
	aviso    chan struct{}
	avisador AvisadorTrabajos

	mu     sync.Mutex
	planes map[int64]Trabajo // vía rápida: nacidos en este proceso, por id de tarea
}

// NuevaCola crea la cola sobre la memoria.
func NuevaCola(m *memory.Almacen) *Cola {
	return &Cola{memoria: m, aviso: make(chan struct{}, 1), planes: map[int64]Trabajo{}}
}

// FijarAvisador conecta el anuncio de los cambios de estado de
// las tareas (los acuses de estado). Sin avisador, los estados
// cambian como siempre, en silencio.
func (c *Cola) FijarAvisador(a AvisadorTrabajos) { c.avisador = a }

// avisar anuncia un cambio de estado si hay avisador.
func (c *Cola) avisar(id int64, titulo, estado string) {
	if c.avisador != nil {
		c.avisador.AvisarTrabajo(id, titulo, estado)
	}
}

// EncolarTrabajo registra el plan como tarea pendiente, guarda el
// plan para su reclamo y despierta a los trabajadores.
func (c *Cola) EncolarTrabajo(ctx context.Context, t Trabajo) (int64, error) {
	sobre, err := json.Marshal(sobreTrabajo{Plan: t.Plan, Peticion: t.Peticion, Ciclo: t.Ciclo, Vuelta: t.Vuelta})
	if err != nil {
		return 0, fmt.Errorf("persistir el plan: %w", err)
	}
	id, err := c.memoria.CrearTareaConPlan(ctx, t.Plan.Titulo, t.Plan.Objetivo, string(sobre))
	if err != nil {
		return 0, err
	}
	t.Plan.ID = id
	c.mu.Lock()
	c.planes[id] = t
	c.mu.Unlock()
	// El objetivo fue reconocido (el plan existe) y el trabajo
	// quedó registrado: los dos primeros acuses de su vida.
	c.avisar(id, t.Plan.Titulo, EstadoAceptado)
	c.avisar(id, t.Plan.Titulo, EstadoEnCola)
	select {
	case c.aviso <- struct{}{}:
	default:
	}
	return id, nil
}

// Aviso es el canal que despierta a los trabajadores.
func (c *Cola) Aviso() <-chan struct{} { return c.aviso }

// Reclamar busca la próxima tarea pendiente y la reclama de forma
// atómica. Si la tarea nació en un proceso anterior, su plan se
// levanta de la base con su diario (R-5): no se ejecuta a ciegas
// — los pasos del diario no se repiten y cada paso restante pasa
// su puerta y su verificación. Solo la tarea sin plan persistido
// (anterior a la R-5) pasa a en_espera, a fallo de Esequiel.
func (c *Cola) Reclamar(ctx context.Context) (Trabajo, bool, error) {
	candidatas, err := c.memoria.TareasPorEstado(ctx, memory.TareaPendiente, 20)
	if err != nil {
		return Trabajo{}, false, err
	}
	for _, cand := range candidatas {
		ok, err := c.memoria.ReclamarTarea(ctx, cand.ID)
		if err != nil {
			return Trabajo{}, false, err
		}
		if !ok {
			continue
		}
		c.mu.Lock()
		t, existe := c.planes[cand.ID]
		if existe {
			delete(c.planes, cand.ID)
		}
		c.mu.Unlock()
		if !existe {
			// Recuperación (R-5): el plan se levanta de la base.
			// Sin plan persistido (tareas anteriores a la R-5) la
			// huérfana va a fallo de Esequiel, como siempre.
			var sobre sobreTrabajo
			if cand.Plan == "" || json.Unmarshal([]byte(cand.Plan), &sobre) != nil {
				_, _ = c.memoria.CambiarEstadoTarea(ctx, cand.ID,
					memory.TareaReclamada, memory.TareaEnEspera,
					"tarea huérfana sin plan persistido: a fallo de Esequiel")
				c.avisar(cand.ID, cand.Titulo, EstadoEsperandoAutorizacion)
				continue
			}
			t = Trabajo{Plan: sobre.Plan, Peticion: sobre.Peticion, Ciclo: sobre.Ciclo, Vuelta: sobre.Vuelta}
			// La aprobación no sobrevive al proceso que la vio
			// nacer: lo recuperado vuelve sin ella. La vuelta
			// existe (S-06): la puerta acepta la aprobación
			// expresa nueva del registro también para escribir,
			// no solo para lo destructivo.
			t.Peticion.ConAprobacion = false
		}
		t.Plan.ID = cand.ID
		t.PasosHechos = cand.PasosHechos
		c.avisar(cand.ID, t.Plan.Titulo, EstadoEjecutando)
		return t, true, nil
	}
	return Trabajo{}, false, nil
}

// Recuperar devuelve a la cola las tareas que un proceso
// muerto dejó reclamadas (R-5): se llama al arrancar el
// trabajador, antes de atender.
func (c *Cola) Recuperar(ctx context.Context) (int64, error) {
	return c.memoria.RecuperarReclamadas(ctx)
}

// AnotarPaso escribe en el diario de la tarea cuántos pasos ya
// terminaron (R-5).
func (c *Cola) AnotarPaso(ctx context.Context, id int64, hechos int) error {
	return c.memoria.RegistrarPasoTarea(ctx, id, hechos)
}

// El diario por paso (S-05 completo): la cola lo ata a la
// tarea en curso y el ejecutor lo consume por su interfaz.

// PasosRegistrados levanta los pasos que el diario guarda de
// la tarea.
func (c *Cola) PasosRegistrados(ctx context.Context, id int64) (map[int]memory.PasoRegistrado, error) {
	return c.memoria.PasosDeTarea(ctx, id)
}

// AnotarInicioPaso registra el inicio de un paso antes de que
// toque el mundo.
func (c *Cola) AnotarInicioPaso(ctx context.Context, id int64, indice int, huella string) error {
	return c.memoria.IniciarPasoTarea(ctx, id, indice, huella)
}

// AnotarCierrePaso registra el cierre verificado de un paso.
func (c *Cola) AnotarCierrePaso(ctx context.Context, id int64, indice int, verificado bool) error {
	return c.memoria.CerrarPasoTarea(ctx, id, indice, verificado)
}

// PlanDesdeTitulo resuelve los planes cerrados conocidos por su
// título (lo cerrado va a regla, no al modelo).
func PlanDesdeTitulo(titulo string) (planner.TareaPlan, bool) {
	if titulo == "Revisión de la casa" {
		return planner.PlanRevisionCasa(), true
	}
	return planner.TareaPlan{}, false
}
