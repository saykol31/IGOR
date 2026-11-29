// La cola de trabajos.
package jobs

import (
	"context"
	"sync"

	"igor/internal/memory"
	"igor/internal/planner"
)

// Cola registra los trabajos en la memoria y los sirve a los
// trabajadores. El registro en la base es la fuente de verdad de
// los estados; el plan completo viaja en un registro del proceso
// mientras el proceso vive.
type Cola struct {
	memoria *memory.Almacen
	aviso   chan struct{}

	mu     sync.Mutex
	planes map[int64]Trabajo // planes en vuelo, por id de tarea
}

// NuevaCola crea la cola sobre la memoria.
func NuevaCola(m *memory.Almacen) *Cola {
	return &Cola{memoria: m, aviso: make(chan struct{}, 1), planes: map[int64]Trabajo{}}
}

// EncolarTrabajo registra el plan como tarea pendiente, guarda el
// plan para su reclamo y despierta a los trabajadores.
func (c *Cola) EncolarTrabajo(ctx context.Context, t Trabajo) (int64, error) {
	id, err := c.memoria.CrearTarea(ctx, t.Plan.Titulo, t.Plan.Objetivo)
	if err != nil {
		return 0, err
	}
	t.Plan.ID = id
	c.mu.Lock()
	c.planes[id] = t
	c.mu.Unlock()
	select {
	case c.aviso <- struct{}{}:
	default:
	}
	return id, nil
}

// Aviso es el canal que despierta a los trabajadores.
func (c *Cola) Aviso() <-chan struct{} { return c.aviso }

// Reclamar busca la próxima tarea pendiente y la reclama de forma
// atómica. Si la tarea nació en un proceso anterior (su plan ya no
// está en este proceso), no se ejecuta a ciegas: pasa a en_espera,
// a fallo de Esequiel — la recuperación pasa por Verificar, no
// por Ejecutar (la ley del §11.3).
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
			_, _ = c.memoria.CambiarEstadoTarea(ctx, cand.ID,
				memory.TareaReclamada, memory.TareaEnEspera,
				"tarea huérfana de un proceso anterior: a fallo de Esequiel")
			continue
		}
		t.Plan.ID = cand.ID
		return t, true, nil
	}
	return Trabajo{}, false, nil
}

// PlanDesdeTitulo resuelve los planes cerrados conocidos por su
// título (lo cerrado va a regla, no al modelo).
func PlanDesdeTitulo(titulo string) (planner.TareaPlan, bool) {
	if titulo == "Revisión de la casa" {
		return planner.PlanRevisionCasa(), true
	}
	return planner.TareaPlan{}, false
}
