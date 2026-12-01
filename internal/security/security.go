// La ley de la casa en código.
package security

import (
	"fmt"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// Puerta es la puerta de autorización: el paso 5 del flujo de
// Igor. Ninguna herramienta que escriba o destruya se mueve sin
// pasar por aquí. Las prohibiciones duras viven en código
// determinista, no en el prompt ni en el adaptador: la ley no
// depende de que el modelo esté de humor.
type Puerta struct {
	politica  Politica
	aprobadas *Aprobaciones
}

// NuevaPuerta crea la puerta con su política y su registro.
func NuevaPuerta(p Politica, a *Aprobaciones) *Puerta {
	if a == nil {
		a = NuevasAprobaciones()
	}
	return &Puerta{politica: p, aprobadas: a}
}

// Aprobaciones devuelve el registro de aprobaciones de la puerta.
func (p *Puerta) Aprobaciones() *Aprobaciones { return p.aprobadas }

// Veredicto es la decisión de la puerta sobre una llamada.
type Veredicto struct {
	Permitido bool
	Motivo    string
}

// Autorizar decide si una llamada a herramienta puede ejecutarse
// dentro de esta petición.
//
//   - Lectura: siempre permitido.
//   - Escritura: la petición debe traer la aprobación de Esequiel.
//   - Destructivo: además, debe existir una aprobación expresa
//     registrada para esa herramienta y esa clave de acción
//     exacta; al autorizar, la puerta la CONSUME (R-2): una
//     aprobación, una ejecución.
func (p *Puerta) Autorizar(pet contrato.Peticion, h tools.Herramienta, claveAccion string) Veredicto {
	nivel := h.Permiso()
	switch {
	case nivel == tools.PermisoLectura:
		return Veredicto{Permitido: true, Motivo: "lectura libre"}
	case !pet.PuedeEjecutar():
		return Veredicto{Permitido: false,
			Motivo: fmt.Sprintf("«%s» es de nivel %s y esta petición no trae aprobación de Esequiel", h.Nombre(), nivel)}
	case nivel == tools.PermisoDestructivo && !p.aprobadas.Consumir(h.Nombre(), claveAccion):
		return Veredicto{Permitido: false,
			Motivo: fmt.Sprintf("«%s» es destructiva y no hay aprobación expresa registrada para esta acción", h.Nombre())}
	}
	return Veredicto{Permitido: true, Motivo: "aprobado"}
}
