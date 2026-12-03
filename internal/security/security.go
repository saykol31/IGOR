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
// dentro de esta petición. La ley, en orden:
//
//   - Lista negra: una herramienta prohibida no pasa nunca,
//     aunque la petición traiga aprobación y exista aprobación
//     expresa (S-04): la lista se consulta aquí, no es decoración.
//   - Lectura: siempre permitido.
//   - Escritura: la petición trae la aprobación de Esequiel, o
//     existe una aprobación expresa vigente para esa herramienta
//     y esa clave — la delegación de Esequiel vive en el registro
//     (S-06): concedida por él, dentro del proceso (R-1).
//   - Destructivo: debe existir una aprobación expresa registrada
//     para esa herramienta y esa clave de acción exacta; al
//     autorizar, la puerta la CONSUME (R-2): una aprobación, una
//     ejecución. La expresa es la aprobación de Esequiel — nace
//     de su mano en el registro — y no pide además la bandera de
//     la petición, que una delegación suya no puede traer (S-06).
func (p *Puerta) Autorizar(pet contrato.Peticion, h tools.Herramienta, claveAccion string) Veredicto {
	if p.politica.Prohibida(h.Nombre()) {
		return Veredicto{Permitido: false,
			Motivo: fmt.Sprintf("«%s» está en la lista negra de la casa: prohibida siempre, aunque haya aprobación", h.Nombre())}
	}
	nivel := h.Permiso()
	switch {
	case nivel == tools.PermisoLectura:
		return Veredicto{Permitido: true, Motivo: "lectura libre"}
	case nivel == tools.PermisoDestructivo:
		if !p.aprobadas.Consumir(h.Nombre(), claveAccion) {
			return Veredicto{Permitido: false,
				Motivo: fmt.Sprintf("«%s» es destructiva y no hay aprobación expresa registrada para esta acción", h.Nombre())}
		}
	case !pet.PuedeEjecutar() && !p.aprobadas.Vigente(h.Nombre(), claveAccion):
		return Veredicto{Permitido: false,
			Motivo: fmt.Sprintf("«%s» es de nivel %s y no hay aprobación de Esequiel: ni la petición la trae ni el registro guarda una expresa vigente", h.Nombre(), nivel)}
	}
	return Veredicto{Permitido: true, Motivo: "aprobado"}
}
