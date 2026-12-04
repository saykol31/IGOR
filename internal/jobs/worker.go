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
	// El ciclo abierto (B-04): el planificador al que el
	// informe vuelve. Sin él, los trabajos corren de un
	// tiro, como siempre.
	planificador *planner.Planificador
}

// NuevoTrabajador crea el trabajador con sus piezas.
func NuevoTrabajador(c *Cola, e *planner.Ejecutor, b Registro) *Trabajador {
	return &Trabajador{cola: c, ejecutor: e, bitacora: b}
}

// FijarCiclo conecta el planificador del ciclo abierto
// (B-04): los trabajos nacidos de un plan abierto vuelven
// a él con su informe, hasta que declare el objetivo
// cumplido o se alcance el tope de vueltas.
func (t *Trabajador) FijarCiclo(p *planner.Planificador) { t.planificador = p }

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
	// El resultado con el que este trabajo se cierra: el de
	// siempre, o el del ciclo abierto si el trabajo nació
	// en él (B-04) — seguirCiclo puede encolar la vuelta
	// que sigue antes de devolverlo.
	resultado := t.seguirCiclo(ctx, trabajo, inf)
	switch {
	case inf.Completo:
		// El cierre es UNA escritura (C-08): reclamada →
		// verificada, sin estado intermedio que un corte
		// pudiera dejar huérfano.
		_, _ = t.cola.MarcarCompleta(ctx, id, resultado)
		if t.bitacora != nil {
			t.bitacora.Evento("trabajo", "verificado «"+trabajo.Plan.Titulo+"»")
		}
	case inf.Detencion == planner.DetencionPuerta:
		// La puerta lo frenó por falta de permiso: la tarea
		// no fracasó — espera el fallo de Esequiel.
		_, _ = t.cola.MarcarEnEspera(ctx, id, resultado)
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo en espera de autorización «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
	case inf.Detencion == planner.DetencionVerificacion:
		// Corrió pero su resultado no se puede demostrar:
		// cierra sin veredicto, no como fracaso.
		_, _ = t.cola.MarcarNoVerificable(ctx, id, resultado)
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo no verificable «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
	default:
		_, _ = t.cola.MarcarFallida(ctx, id, resultado)
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo detenido «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
	}
	return true, nil
}

// topeVueltas es el techo del ciclo abierto (B-04): ningún
// objetivo da más vueltas que estas sin que Esequiel lo
// vuelva a pedir. En el tope el ciclo se detiene y lo dice
// en el resultado del trabajo.
const topeVueltas = 3

// seguirCiclo corre la vuelta de replán del ciclo abierto
// (B-04) y devuelve el resultado con el que ESTE trabajo se
// cierra. La puerta no se toca: la vuelta que sigue pasará
// por el ejecutor y su puerta, como esta. Sin ciclo, sin
// planificador conectado o en el tope, devuelve el
// resultado de siempre (con la nota del tope si el ciclo
// se detuvo en él).
func (t *Trabajador) seguirCiclo(ctx context.Context, trabajo Trabajo, inf planner.Informe) string {
	resultado := "plan completo y verificado paso a paso"
	if !inf.Completo {
		resultado = inf.Texto()
	}
	if !trabajo.Ciclo || t.planificador == nil {
		return resultado
	}
	if trabajo.Vuelta >= topeVueltas {
		return resultado + fmt.Sprintf(" (ciclo detenido en el tope de %d vueltas)", topeVueltas)
	}
	nuevo, err := t.planificador.Replanificar(ctx, trabajo.Plan.Objetivo, inf.Texto())
	if err != nil {
		if t.bitacora != nil {
			t.bitacora.Aviso("ciclo: la vuelta %d no se pudo replanificar: %v", trabajo.Vuelta, err)
		}
		return resultado
	}
	if len(nuevo.Pasos) == 0 {
		if nuevo.Final != "" {
			return resultado + " — el planificador declara el objetivo cumplido: " + nuevo.Final
		}
		return resultado + " — el planificador no propone más pasos: objetivo cerrado"
	}
	nuevo.ID = 0
	if _, err := t.cola.EncolarTrabajo(ctx, Trabajo{
		Plan: nuevo, Peticion: trabajo.Peticion,
		Ciclo: true, Vuelta: trabajo.Vuelta + 1,
	}); err != nil {
		if t.bitacora != nil {
			t.bitacora.Aviso("ciclo: encolar la vuelta %d: %v", trabajo.Vuelta+1, err)
		}
		return resultado
	}
	if t.bitacora != nil {
		t.bitacora.Evento("trabajo", fmt.Sprintf("ciclo «%s»: vuelta %d encolada", trabajo.Plan.Objetivo, trabajo.Vuelta+1))
	}
	return resultado + fmt.Sprintf(" — el ciclo sigue en la vuelta %d («%s»)", trabajo.Vuelta+1, nuevo.Titulo)
}
