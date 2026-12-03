// La interfaz del cerebro: el modelo entra y sale por aquí.
package brain

import "context"

// Mensaje es un turno de la conversación con el modelo.
type Mensaje struct {
	Papel     string `json:"role"` // system | user | assistant
	Contenido string `json:"content"`
}

// Peticion es lo que Igor le pide pensar al cerebro.
type Peticion struct {
	Sistema   string    // la identidad y las reglas, ya ensambladas por la arena
	Mensajes  []Mensaje // la tarea y el contexto inmediato
	MaxTokens int       // el tope de salida: la reserva de respuesta de la arena
}

// Respuesta es lo que el cerebro devolvió, y por qué extremo.
type Respuesta struct {
	Texto   string
	Extremo string // el nombre del cerebro que respondió (Legion | MSI)
	// TokensEntrada y TokensSalida son los conteos reales que
	// llama.cpp reporta (B-02): la entrada calibra el
	// estimador de la ventana. Ya no son un dato sin lectores.
	TokensEntrada int
	TokensSalida  int
}

// Cerebro es la interfaz del pensamiento. Igor no es el modelo:
// Igor es el sistema que lo organiza. Esta interfaz es la puerta
// por la que un modelo entra y sale sin tocar la identidad.
type Cerebro interface {
	// Pensar pide una respuesta. La inferencia es en serie: un solo
	// cauce, atado a la GPU.
	Pensar(ctx context.Context, p Peticion) (Respuesta, error)
	// Salud dice qué extremo responde y si el cerebro está despierto.
	Salud(ctx context.Context) (extremo string, despierto bool)
}
