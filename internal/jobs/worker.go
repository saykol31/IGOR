// El trabajador que ejecuta un trabajo sin bloquear la conversación.
package jobs

import (
	"context"
	"fmt"
	"sync"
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
	// tiro, como siempre. muCiclo guarda su fijación y
	// lectura (familia 8).
	muCiclo      sync.RWMutex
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
func (t *Trabajador) FijarCiclo(p *planner.Planificador) {
	t.muCiclo.Lock()
	defer t.muCiclo.Unlock()
	t.planificador = p
}

// ciclo devuelve el planificador fijado, bajo llave.
func (t *Trabajador) ciclo() *planner.Planificador {
	t.muCiclo.RLock()
	defer t.muCiclo.RUnlock()
	return t.planificador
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

func (d diarioDeTarea) AnotarInicio(ctx context.Context, indice int, huella string, previo string) error {
	return d.cola.AnotarInicioPaso(ctx, d.id, indice, huella, previo)
}

func (d diarioDeTarea) AnotarCierre(ctx context.Context, indice int, verificado bool) error {
	return d.cola.AnotarCierrePaso(ctx, d.id, indice, verificado)
}

// marcar aplica una transición de estado y devuelve su
// error si no aterrizó: antes el trabajador ignoraba el
// veredicto de Marcar* y anunciaba el cierre como hecho
// aunque la tarea siguiera reclamada (medias repasada
// 2026-12-15).
func (t *Trabajador) marcar(nombre string, hecho bool, err error) error {
	if err != nil {
		if t.bitacora != nil {
			t.bitacora.Error("trabajador: marcar %s falló: %v", nombre, err)
		}
		return fmt.Errorf("marcar %s: %w", nombre, err)
	}
	if !hecho {
		if t.bitacora != nil {
			t.bitacora.Error("trabajador: marcar %s no se aplicó (la tarea ya no estaba reclamada)", nombre)
		}
		return fmt.Errorf("marcar %s no se aplicó", nombre)
	}
	return nil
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
	resultado, destino := t.seguirCiclo(ctx, id, trabajo, inf)
	switch {
	case destino == destinoNoVerificable:
		// El ciclo no pudo pronunciarse sobre el objetivo
		// (B04-2): el plan se verificó, el objetivo no — la
		// tarea no cierra como verificada.
		hecho, err := t.cola.MarcarNoVerificable(ctx, id, resultado)
		if err := t.marcar("no verificable", hecho, err); err != nil {
			return true, err
		}
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo no verificable «%s»: %s", trabajo.Plan.Titulo, resultado)
		}
		// La pregunta ante la duda (Z): el objetivo quedó
		// sin demostrar y la decisión es de Esequiel.
		t.cola.AvisarPregunta(ctx, id, resultado+" — La tarea espera tu fallo: confirmarla la da por buena; no confirmarla la deja aparcada. Nada se repite mientras tanto.")
	case destino == destinoFallida:
		hecho, err := t.cola.MarcarFallida(ctx, id, resultado)
		if err := t.marcar("fallida", hecho, err); err != nil {
			return true, err
		}
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo detenido «%s»: %s", trabajo.Plan.Titulo, resultado)
		}
	case inf.Completo:
		// El cierre es UNA escritura (C-08): reclamada →
		// verificada, sin estado intermedio que un corte
		// pudiera dejar huérfano.
		hecho, err := t.cola.MarcarCompleta(ctx, id, resultado)
		if err := t.marcar("completa", hecho, err); err != nil {
			return true, err
		}
		if t.bitacora != nil {
			t.bitacora.Evento("trabajo", "verificado «"+trabajo.Plan.Titulo+"»")
		}
	case inf.Detencion == planner.DetencionPuerta:
		// La puerta lo frenó por falta de permiso: la tarea
		// no fracasó — espera el fallo de Esequiel.
		hecho, err := t.cola.MarcarEnEspera(ctx, id, resultado)
		if err := t.marcar("en espera", hecho, err); err != nil {
			return true, err
		}
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo en espera de autorización «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
	case inf.Detencion == planner.DetencionVerificacion:
		// Corrió pero su resultado no se puede demostrar:
		// cierra sin veredicto, no como fracaso.
		hecho, err := t.cola.MarcarNoVerificable(ctx, id, resultado)
		if err := t.marcar("no verificable", hecho, err); err != nil {
			return true, err
		}
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo no verificable «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
		// La pregunta ante la duda (Z): un efecto quedó
		// sin demostrar y la decisión es de Esequiel.
		t.cola.AvisarPregunta(ctx, id, inf.Motivo+" — La tarea espera tu fallo: confirmarla salda el paso y continúa sin repetirlo; no confirmarla la deja aparcada.")
	default:
		hecho, err := t.cola.MarcarFallida(ctx, id, resultado)
		if err := t.marcar("fallida", hecho, err); err != nil {
			return true, err
		}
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

// Los destinos con los que seguirCiclo cierra el trabajo por
// encima del veredicto de su plan (B04-2): el ciclo no pudo
// pronunciarse sobre el objetivo, o se rompió al continuar.
const (
	destinoNoVerificable = "noverificable"
	destinoFallida       = "fallida"
)

// seguirCiclo corre la vuelta de replán del ciclo abierto
// (B-04) y devuelve el resultado con el que ESTE trabajo se
// cierra y, cuando el ciclo no puede pronunciarse sobre el
// objetivo, el destino que manda sobre el veredicto del
// plan (B04-2). La puerta no se toca: la vuelta que sigue
// pasará por el ejecutor y su puerta, como esta. Sin ciclo,
// sin planificador conectado o en el tope, devuelve el
// resultado de siempre (con la nota del tope si el ciclo
// se detuvo en él).
func (t *Trabajador) seguirCiclo(ctx context.Context, id int64, trabajo Trabajo, inf planner.Informe) (string, string) {
	// El ciclo solo continúa desde una vuelta completa y
	// verificada (B04-4): si la puerta frenó el plan, si su
	// verificación falló o si falló, no hay replanificación
	// — el resultado vuelve tal cual y la tarea cierra como
	// lo que fue, por el camino de siempre.
	if !inf.Completo {
		return inf.Texto(), ""
	}
	resultado := "plan completo y verificado paso a paso"
	planificador := t.ciclo()
	if !trabajo.Ciclo || planificador == nil {
		return resultado, ""
	}
	if trabajo.Vuelta >= topeVueltas {
		return resultado + fmt.Sprintf(" (ciclo detenido en el tope de %d vueltas)", topeVueltas), ""
	}
	// El mayor del ciclo (B04-3): la raíz es la tarea que
	// abrió el ciclo; esta vuelta anota en él sus pasos ya
	// verificados antes de pedir la siguiente.
	raiz := trabajo.CicloRaiz
	if raiz == 0 {
		raiz = id
	}
	mayor, err := t.cola.MayorDelCiclo(ctx, raiz)
	if err != nil {
		return resultado + " — no se pudo leer el mayor del ciclo: " + err.Error(), destinoFallida
	}
	for _, rp := range inf.Pasos {
		if rp.Verificado {
			mayor.Pasos[planner.HuellaPaso(rp.Paso)] = trabajo.Vuelta
		}
	}
	siguiente := trabajo.Vuelta + 1
	if idVuelta, ya := mayor.Vueltas[siguiente]; ya {
		if idVuelta <= 0 {
			// Solo consta la intención (-1): la vuelta pudo
			// nacer y el corte llegar antes de anotar su id.
			// Se reconcilia contra la cola misma (alta 19);
			// sin reconciliar, se encolaba una copia.
			encontrada, existe, err := t.cola.vueltaYaEncolada(ctx, raiz, siguiente)
			if err != nil {
				return resultado + " — no se pudo reconciliar la vuelta ya encolada: " + err.Error(), destinoFallida
			}
			if existe {
				idVuelta = encontrada
			}
		}
		if idVuelta > 0 {
			mayor.Vueltas[siguiente] = idVuelta
			if err := t.cola.AnotarMayorDelCiclo(ctx, raiz, mayor); err != nil {
				return resultado + " — no se pudo anotar el mayor del ciclo: " + err.Error(), destinoFallida
			}
			return resultado + fmt.Sprintf(" — la vuelta %d ya estaba encolada (tarea %d): no se duplica", siguiente, idVuelta), ""
		}
	}
	nuevo, err := planificador.Replanificar(ctx, trabajo.Plan.Objetivo, inf.Texto())
	if err != nil {
		if t.bitacora != nil {
			t.bitacora.Aviso("ciclo: la vuelta %d no se pudo replanificar: %v", trabajo.Vuelta, err)
		}
		// El plan se verificó; el objetivo queda sin
		// determinar (B04-2): no es un trabajo verificado.
		return resultado + " — la replanificación falló: el objetivo queda sin determinar", destinoNoVerificable
	}
	if len(nuevo.Pasos) == 0 {
		// Sin pasos solo cierra la declaración expresa
		// (B04-1): interpretarPlan ya rechaza el vacío sin
		// «final», y esta es la segunda puerta — ningún
		// planificador cierra el objetivo por silencio.
		if nuevo.Final == "" {
			return resultado + " — el planificador no propuso pasos ni declaró el cumplimiento: el objetivo queda sin demostrar", destinoNoVerificable
		}
		return resultado + " — el planificador declara el objetivo cumplido: " + nuevo.Final, ""
	}
	// Ningún paso con efecto se repite dentro del ciclo
	// (B04-3): la vuelta propuesta se cruza contra el mayor
	// antes de encolarla.
	for _, paso := range nuevo.Pasos {
		if t.ejecutor.RepetidoEnCiclo(paso, mayor.Pasos) {
			return resultado + " — el planificador repite un paso ya ejecutado en este ciclo («" + paso.Herramienta + "»): el ciclo se detiene sin repetirlo", destinoNoVerificable
		}
	}
	// La intención se anota antes de encolar: si el proceso
	// cae entre la anotación y el encolado, la recuperación
	// encuentra la intención sin tarea y encola entonces;
	// si cae después, encuentra la tarea y no duplica.
	mayor.Vueltas[siguiente] = -1
	if err := t.cola.AnotarMayorDelCiclo(ctx, raiz, mayor); err != nil {
		return resultado + " — no se pudo anotar el mayor del ciclo: " + err.Error(), destinoFallida
	}
	nuevo.ID = 0
	// La aprobación no se hereda (J): la vuelta que sigue
	// corre un plan nuevo, replanteado — la aprobación de
	// la petición que abrió el ciclo cubría su plan, no
	// los que el ciclo imagine después. Es la misma regla
	// del camino de recuperación: la aprobación no
	// sobrevive al acto que la vio nacer. Si una vuelta
	// futura necesita escribir, parará en la puerta a
	// esperar el fallo de Esequiel, como manda la casa.
	peticionSiguiente := trabajo.Peticion
	peticionSiguiente.ConAprobacion = false
	idNuevo, err := t.cola.EncolarTrabajo(ctx, Trabajo{
		Plan: nuevo, Peticion: peticionSiguiente,
		Ciclo: true, Vuelta: siguiente, CicloRaiz: raiz,
	})
	if err != nil {
		if t.bitacora != nil {
			t.bitacora.Aviso("ciclo: encolar la vuelta %d: %v", siguiente, err)
		}
		return resultado + fmt.Sprintf(" — no se pudo encolar la vuelta %d: el ciclo se detiene", siguiente), destinoFallida
	}
	mayor.Vueltas[siguiente] = idNuevo
	if err := t.cola.AnotarMayorDelCiclo(ctx, raiz, mayor); err != nil && t.bitacora != nil {
		// La vuelta nació y el mayor no lo supo: la próxima
		// continuación reconcilia el -1 contra la cola.
		t.bitacora.Aviso("ciclo: anotar la vuelta %d en el mayor: %v", siguiente, err)
	}
	if t.bitacora != nil {
		t.bitacora.Evento("trabajo", fmt.Sprintf("ciclo «%s»: vuelta %d encolada", trabajo.Plan.Objetivo, trabajo.Vuelta+1))
	}
	return resultado + fmt.Sprintf(" — el ciclo sigue en la vuelta %d («%s»)", trabajo.Vuelta+1, nuevo.Titulo), ""
}
