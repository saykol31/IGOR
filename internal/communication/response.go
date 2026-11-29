// La respuesta saliente.
package communication

// RespuestaSaliente es lo que Igor devuelve por el canal: el texto
// para la persona y, cuando hace falta, los datos estructurados.
type RespuestaSaliente struct {
	ID    string `json:"id,omitempty"`
	Texto string `json:"texto"`
	Datos any    `json:"datos,omitempty"`
	Error string `json:"error,omitempty"`
}
