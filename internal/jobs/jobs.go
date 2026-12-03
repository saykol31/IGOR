// Trabajos en segundo plano: las manos paralelas de Igor.
package jobs

import (
	"igor/internal/contrato"
	"igor/internal/planner"
)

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
}

// sobreTrabajo es la forma persistida de un Trabajo (R-5): el
// plan y su petición, en JSON junto a la tarea en la memoria.
type sobreTrabajo struct {
	Plan     planner.TareaPlan `json:"plan"`
	Peticion contrato.Peticion `json:"peticion"`
	Ciclo    bool              `json:"ciclo"`
	Vuelta   int               `json:"vuelta"`
}
