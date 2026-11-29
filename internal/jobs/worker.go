// El trabajador que ejecuta un trabajo sin bloquear la conversación.
package jobs

import (
	"context"
	"time"

	"igor/internal/planner"
)

// Registro es lo que el trabajador necesita de la bitácora.
type Registro interface {
	Evento(tipo, detalle string)
	Aviso(formato string, args ...any)
	Error(formato string, args ...any)
}

// Trabajador consume la cola: reclama, ejecuta por el ejecutor
// (que aplica la puerta) y mueve la tarea por sus estados. La
// verificación del plan completo es el paso que cierra el trabajo.
type Trabajador struct {
	cola     *Cola
	ejecutor *planner.Ejecutor
	bitacora Registro
}

// NuevoTrabajador crea el trabajador con sus piezas.
func NuevoTrabajador(c *Cola, e *planner.Ejecutor, b Registro) *Trabajador {
	return &Trabajador{cola: c, ejecutor: e, bitacora: b}
}

// Servir atiende la cola hasta que el contexto se cancela. Cuando
// no hay aviso, despierta cada cierto tiempo por si algo quedó.
func (t *Trabajador) Servir(ctx context.Context) {
	for {
		hubo, err := t.atenderUno(ctx)
		if err != nil && t.bitacora != nil {
			t.bitacora.Error("trabajador: %v", err)
		}
		if hubo {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-t.cola.Aviso():
		case <-time.After(10 * time.Second):
		}
	}
}

// atenderUno reclama y ejecuta un trabajo, si lo hay.
func (t *Trabajador) atenderUno(ctx context.Context) (bool, error) {
	trabajo, ok, err := t.cola.Reclamar(ctx)
	if err != nil || !ok {
		return false, err
	}
	id := trabajo.Plan.ID
	if t.bitacora != nil {
		t.bitacora.Evento("trabajo", "empieza «"+trabajo.Plan.Titulo+"»")
	}
	inf := t.ejecutor.Ejecutar(ctx, trabajo.Peticion, trabajo.Plan)
	if inf.Completo {
		_, _ = t.cola.MarcarEjecutada(ctx, id, inf.Texto())
		_, _ = t.cola.MarcarVerificada(ctx, id, "plan completo y verificado paso a paso")
		if t.bitacora != nil {
			t.bitacora.Evento("trabajo", "verificado «"+trabajo.Plan.Titulo+"»")
		}
	} else {
		_, _ = t.cola.MarcarFallida(ctx, id, inf.Texto())
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo detenido «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
	}
	return true, nil
}
