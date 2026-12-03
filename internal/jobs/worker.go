// El trabajador que ejecuta un trabajo sin bloquear la conversación.
package jobs

import (
	"context"
	"fmt"
	"time"

	"igor/internal/memory"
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
	// Recuperación al arrancar (R-5): lo que un proceso muerto
	// dejó reclamado vuelve a la cola con su plan y su diario.
	if n, err := t.cola.Recuperar(ctx); err != nil {
		if t.bitacora != nil {
			t.bitacora.Error("trabajador: recuperar reclamadas: %v", err)
		}
	} else if n > 0 && t.bitacora != nil {
		t.bitacora.Evento("trabajo", fmt.Sprintf("%d tarea(s) recuperada(s) de un proceso anterior", n))
	}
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

// diarioDeTarea ata el diario por paso del ejecutor a la
// tarea concreta que el trabajador está corriendo (S-05
// completo): cada inicio y cada cierre van a su registro.
type diarioDeTarea struct {
	cola *Cola
	id   int64
}

func (d diarioDeTarea) Registrados(ctx context.Context) (map[int]memory.PasoRegistrado, error) {
	return d.cola.PasosRegistrados(ctx, d.id)
}

func (d diarioDeTarea) AnotarInicio(ctx context.Context, indice int, huella string) error {
	return d.cola.AnotarInicioPaso(ctx, d.id, indice, huella)
}

func (d diarioDeTarea) AnotarCierre(ctx context.Context, indice int, verificado bool) error {
	return d.cola.AnotarCierrePaso(ctx, d.id, indice, verificado)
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
	inf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan,
		diarioDeTarea{cola: t.cola, id: id})
	if inf.Completo {
		// El cierre es UNA escritura (C-08): reclamada →
		// verificada, sin estado intermedio que un corte
		// pudiera dejar huérfano.
		_, _ = t.cola.MarcarCompleta(ctx, id, "plan completo y verificado paso a paso")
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
