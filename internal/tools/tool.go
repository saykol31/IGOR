// La interfaz común de toda herramienta.
package tools

import (
	"context"
	"fmt"
	"math"
	"strings"

	"igor/internal/contrato"
)

// Argumentos son los parámetros de una llamada, tal como llegan
// del planificador o de la API.
type Argumentos map[string]any

// clavePeticion guarda la petición autenticada que originó la
// llamada: la identidad viaja en el contexto, nunca en un
// argumento que el plan pueda declarar (repasada 2026-12-15).
type clavePeticion struct{}

// ConPeticion ata la petición al contexto de ejecución.
func ConPeticion(ctx context.Context, pet contrato.Peticion) context.Context {
	return context.WithValue(ctx, clavePeticion{}, pet)
}

// PeticionDe devuelve la petición atada, si la hay.
func PeticionDe(ctx context.Context) (contrato.Peticion, bool) {
	pet, ok := ctx.Value(clavePeticion{}).(contrato.Peticion)
	return pet, ok
}

// Texto devuelve un argumento como cadena, o "" si no está.
func (a Argumentos) Texto(clave string) string {
	if v, ok := a[clave].(string); ok {
		return v
	}
	return ""
}

// Entero devuelve un argumento como entero (los JSON llegan float64).
// Un float64 no-entero o no-finito no se trunca (repasada
// 2026-12-15): 1.9 no es 1 y NaN no es un número que valga;
// vale 0, como ausente. La validación del esquema lo rechaza
// antes con nombre; esto es la segunda puerta.
func (a Argumentos) Entero(clave string) int {
	switch v := a[clave].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		if n, ok := enteroDeFloat(v); ok {
			return n
		}
	}
	return 0
}

// enteroDeFloat convierte solo enteros de verdad: finito, sin
// fracción y dentro del rango de int.
func enteroDeFloat(v float64) (int, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) {
		return 0, false
	}
	if v < float64(math.MinInt) || v >= -float64(math.MinInt) {
		return 0, false
	}
	return int(v), true
}

// Logico devuelve un argumento como booleano.
func (a Argumentos) Logico(clave string) bool {
	v, _ := a[clave].(bool)
	return v
}

// Los tipos de argumento que el esquema sabe comprobar (T-02).
const (
	ArgTexto  = "texto"
	ArgEntero = "entero"
	ArgLogico = "logico"
)

// ArgumentoSpec declara un argumento de una herramienta: su
// nombre, su tipo y si puede faltar. Es el esquema de la capa
// de validación: lo que la herramienta necesita, dicho una
// vez en su registro.
type ArgumentoSpec struct {
	Nombre   string
	Tipo     string
	Opcional bool
}

// Validar comprueba los argumentos contra el esquema: el que
// falta o llega con otro tipo es un error con nombre, no un
// cero en silencio (T-02). Un tipo de esquema desconocido y
// el texto requerido vacío también se rechazan nombrando el
// argumento (bajas familia 5): lo inválido no valida en
// silencio. Los argumentos no declarados no se tocan: el
// esquema declara lo que la herramienta necesita, no todo lo
// que puede llegar.
func (a Argumentos) Validar(esquema []ArgumentoSpec) error {
	for _, spec := range esquema {
		switch spec.Tipo {
		case ArgTexto, ArgEntero, ArgLogico:
		default:
			return fmt.Errorf("el argumento %q declara un tipo desconocido %q", spec.Nombre, spec.Tipo)
		}
		v, presente := a[spec.Nombre]
		if !presente {
			if spec.Opcional {
				continue
			}
			return fmt.Errorf("falta el argumento %q", spec.Nombre)
		}
		switch spec.Tipo {
		case ArgTexto:
			s, ok := v.(string)
			if !ok {
				return fmt.Errorf("el argumento %q debe ser texto", spec.Nombre)
			}
			if !spec.Opcional && strings.TrimSpace(s) == "" {
				return fmt.Errorf("el argumento %q no puede venir vacío", spec.Nombre)
			}
		case ArgEntero:
			switch n := v.(type) {
			case int, int64:
			case float64:
				// 1.9, NaN o Inf no son enteros aunque el JSON
				// los traiga como número (repasada 2026-12-15):
				// se rechazan aquí, no se truncan dentro.
				if _, ok := enteroDeFloat(n); !ok {
					return fmt.Errorf("el argumento %q debe ser un entero, no %v", spec.Nombre, n)
				}
			default:
				return fmt.Errorf("el argumento %q debe ser un número", spec.Nombre)
			}
		case ArgLogico:
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("el argumento %q debe ser verdadero o falso", spec.Nombre)
			}
		}
	}
	return nil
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
	ArgumentosH  []ArgumentoSpec
	Funcion      func(ctx context.Context, args Argumentos) (Resultado, error)
}

func (h HerramientaFunc) Nombre() string           { return h.NombreH }
func (h HerramientaFunc) Descripcion() string      { return h.DescripcionH }
func (h HerramientaFunc) Permiso() Permiso         { return h.PermisoH }
func (h HerramientaFunc) Esquema() []ArgumentoSpec { return h.ArgumentosH }

// Ejecutar invoca la función adaptada.
func (h HerramientaFunc) Ejecutar(ctx context.Context, args Argumentos) (Resultado, error) {
	return h.Funcion(ctx, args)
}
