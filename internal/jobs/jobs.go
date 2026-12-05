// Trabajos en segundo plano: las manos paralelas de Igor.
package jobs

import (
	"igor/internal/contrato"
	"igor/internal/planner"
)

// Los estados que la cola anuncia de cada trabajo (el
// vocabulario de los acuses de estado): la tarea nace aceptada
// y en cola, se ejecuta, se verifica y cierra cumplida, fallida
// o no verificable; si la puerta la detiene por falta de
// permiso, espera autorización.
const (
	EstadoAceptado              = "aceptado"
	EstadoEnCola                = "en-cola"
	EstadoEjecutando            = "ejecutando"
	EstadoEsperandoAutorizacion = "esperando-autorizacion"
	EstadoVerificando           = "verificando"
	EstadoCumplido              = "cumplido"
	EstadoFallido               = "fallido"
	EstadoNoVerificable         = "no-verificable"
)

// AvisadorPreguntas es el avisador que además sabe
// preguntar (Z): cuando una tarea queda no verificable
// con efectos en juego, la duda llega a Esequiel como
// pregunta, no solo como estado.
type AvisadorPreguntas interface {
	AvisarPregunta(id int64, titulo, detalle string)
}

// AvisadorTrabajos recibe los cambios de estado de las tareas
// para anunciarlos fuera (el difusor, por el adaptador de la
// capa de comunicación). La cola no sabe quién escucha.
type AvisadorTrabajos interface {
	AvisarTrabajo(id int64, titulo, estado string)
}

// Trabajo es un plan encargado a la cola, con la petición que lo
// parió (quién lo pidió y con qué aprobación viajaba).
type Trabajo struct {
	Plan     planner.TareaPlan
	Peticion contrato.Peticion
	// PasosHechos es el diario al reclamar (R-5): los pasos que
	// ya terminaron en una vida anterior de la tarea.
	PasosHechos int
	// El ciclo abierto (B-04): Ciclo dice si el trabajo nació
	// de un plan abierto y su informe vuelve al planificador;
	// Vuelta es la vuelta que este trabajo corre (la primera
	// es la 1).
	Ciclo  bool
	Vuelta int
	// CicloRaiz es la tarea que abrió el ciclo (B04-3): la
	// raíz contra la que el mayor del ciclo anota sus pasos
	// y sus vueltas. La primera vuelta la deja en cero: su
	// raíz es ella misma.
	CicloRaiz int64
}

// sobreTrabajo es la forma persistida de un Trabajo (R-5): el
// plan y su petición, en JSON junto a la tarea en la memoria.
type sobreTrabajo struct {
	Plan      planner.TareaPlan `json:"plan"`
	Peticion  contrato.Peticion `json:"peticion"`
	Ciclo     bool              `json:"ciclo"`
	Vuelta    int               `json:"vuelta"`
	CicloRaiz int64             `json:"ciclo_raiz,omitempty"`
}
