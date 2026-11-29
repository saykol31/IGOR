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
}
