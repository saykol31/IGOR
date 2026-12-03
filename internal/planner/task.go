// Definición de tarea.
package planner

// TareaPlan es un encargo ya dividido en pasos: lo que el
// coordinador entrega al ejecutor y lo que la cola de trabajos
// mueve por sus estados.
type TareaPlan struct {
	ID       int64  `json:"id,omitempty"` // id en la memoria, si ya está registrada
	Titulo   string `json:"titulo"`
	Objetivo string `json:"objetivo"`
	Pasos    []Paso `json:"pasos"`
	// Final es la declaración de cumplimiento del ciclo
	// abierto (B-04): cuando el planificador la trae, el
	// objetivo se cierra con ese resumen y sin más pasos.
	Final string `json:"final,omitempty"`
}

// ClaveIdempotencia es la llave con la que un plan se reconoce a
// sí mismo: si el sistema se cae a mitad y se recupera, el diario
// de intenciones sabe qué pasos ya actuaron en el mundo.
func (t TareaPlan) ClaveIdempotencia() string {
	return t.Titulo + "|" + t.Objetivo
}
