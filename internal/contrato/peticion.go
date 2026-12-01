// El contrato compartido de Igor: los tipos que las manos, el
// cerebro, la puerta y la mesa hablan entre sí. Vive en un paquete
// sin dependencias internas para que todos puedan importarlo sin
// ciclos: es el idioma común, no una pieza más.
package contrato

// Quién puede hablar con Igor. La identidad no se adivina: llega por
// el canal autenticado (la tailnet y la llave de la API).
const (
	QuienEsequiel = "esequiel" // el señor de la casa: su aprobación tira la palanca
	QuienMuse     = "Muse"     // el supervisor: delega dentro de lo aprobado arriba
	QuienSistema  = "sistema"  // el propio Igor: vigilias y ciclos internos
)

// Peticion es el contexto de una petición en curso: quién pide,
// por qué canal y con qué permiso.
type Peticion struct {
	ID            string // identificador de la petición, para seguirla en la bitácora
	Quien         string // QuienEsequiel | QuienMuse | QuienSistema
	Canal         string // "consola" | "api" | "telefono" | "interno"
	Objetivo      string // lo que se pide, en palabras de quien pide
	ConAprobacion bool   // aprobación de Esequiel nacida dentro del proceso: jamás llega por la red (R-1)
}

// PuedeEjecutar dice si esta petición puede tirar de la palanca:
// solo Esequiel aprueba, o una delegación suya ya aprobada.
func (p Peticion) PuedeEjecutar() bool {
	return p.ConAprobacion && (p.Quien == QuienEsequiel || p.Quien == QuienMuse)
}
