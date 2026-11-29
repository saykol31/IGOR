// La interfaz común de toda herramienta.
package tools

import "context"

// Argumentos son los parámetros de una llamada, tal como llegan
// del planificador o de la API.
type Argumentos map[string]any

// Texto devuelve un argumento como cadena, o "" si no está.
func (a Argumentos) Texto(clave string) string {
	if v, ok := a[clave].(string); ok {
		return v
	}
	return ""
}

// Entero devuelve un argumento como entero (los JSON llegan float64).
func (a Argumentos) Entero(clave string) int {
	switch v := a[clave].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	}
	return 0
}

// Logico devuelve un argumento como booleano.
func (a Argumentos) Logico(clave string) bool {
	v, _ := a[clave].(bool)
	return v
}

// Resultado es lo que una herramienta devuelve: texto para el
// informe y, cuando hace falta, los datos estructurados.
type Resultado struct {
	Texto string `json:"texto"`
	Datos any    `json:"datos,omitempty"`
}

// Herramienta es una capacidad de Igor. Toda capacidad pasa por
// esta interfaz y por el registro: lo que no está registrado,
// no existe.
type Herramienta interface {
	Nombre() string
	Descripcion() string
	Permiso() Permiso
	Ejecutar(ctx context.Context, args Argumentos) (Resultado, error)
}

// HerramientaFunc adapta una función a la interfaz; sirve para
// declarar herramientas sin un tipo nuevo por cada una.
type HerramientaFunc struct {
	NombreH      string
	DescripcionH string
	PermisoH     Permiso
	Funcion      func(ctx context.Context, args Argumentos) (Resultado, error)
}

func (h HerramientaFunc) Nombre() string      { return h.NombreH }
func (h HerramientaFunc) Descripcion() string { return h.DescripcionH }
func (h HerramientaFunc) Permiso() Permiso    { return h.PermisoH }

// Ejecutar invoca la función adaptada.
func (h HerramientaFunc) Ejecutar(ctx context.Context, args Argumentos) (Resultado, error) {
	return h.Funcion(ctx, args)
}
