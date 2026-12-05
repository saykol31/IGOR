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
//   - Nivel desconocido: la puerta cierra por defecto (P0).
//     Un nivel que la ley no conoce no pasa con ninguna
//     aprobación — ni la de la petición ni una expresa:
//     fail-closed, sin caída al «aprobado» final.
func (p *Puerta) Autorizar(pet contrato.Peticion, h tools.Herramienta, claveAccion string) Veredicto {
	return p.decidir(pet, h, claveAccion, true)
}

// Consultar es el veredicto en seco de la puerta (O): la
// misma ley que Autorizar, pero sin gastar nada — la
// aprobación expresa destructiva se mira, no se consume.
// Es la consulta del supervisor al evaluar un plan entero
// antes del primer efecto. Consultar no autoriza a
// ejecutar: la puerta sigue siendo la única que decide, y
// la ejecución volverá a pasar por Autorizar, que es quien
// consume.
func (p *Puerta) Consultar(pet contrato.Peticion, h tools.Herramienta, claveAccion string) Veredicto {
	return p.decidir(pet, h, claveAccion, false)
}

// decidir aplica la ley de la puerta; consumir dice si una
// autorización destructiva gasta su aprobación expresa (la
// ejecución) o solo la comprueba (la evaluación previa).
func (p *Puerta) decidir(pet contrato.Peticion, h tools.Herramienta, claveAccion string, consumir bool) Veredicto {
	if p.politica.Prohibida(h.Nombre()) {
		return Veredicto{Permitido: false,
			Motivo: fmt.Sprintf("«%s» está en la lista negra de la casa: prohibida siempre, aunque haya aprobación", h.Nombre())}
	}
	if p.politica.ProhibidoElComando(claveAccion) {
		return Veredicto{Permitido: false,
			Motivo: fmt.Sprintf("«%s» trae una acción de la lista prohibida de la casa: prohibida siempre, aunque haya aprobación", h.Nombre())}
	}
	nivel := h.Permiso()
	switch nivel {
	case tools.PermisoLectura:
		return Veredicto{Permitido: true, Motivo: "lectura libre"}
	case tools.PermisoDestructivo:
		if !p.aprobadas.Vigente(h.Nombre(), claveAccion) {
			return Veredicto{Permitido: false,
				Motivo: fmt.Sprintf("«%s» es destructiva y no hay aprobación expresa registrada para esta acción", h.Nombre())}
		}
		if consumir {
			p.aprobadas.Consumir(h.Nombre(), claveAccion)
		}
	case tools.PermisoEscritura:
		if !pet.PuedeEjecutar() && !p.aprobadas.Vigente(h.Nombre(), claveAccion) {
			return Veredicto{Permitido: false,
				Motivo: fmt.Sprintf("«%s» es de nivel %s y no hay aprobación de Esequiel: ni la petición la trae ni el registro guarda una expresa vigente", h.Nombre(), nivel)}
		}
	default:
		// Fail-closed (P0): un nivel que la ley no conoce no
		// cae al «aprobado» final; se rechaza siempre.
		return Veredicto{Permitido: false,
			Motivo: fmt.Sprintf("«%s» declara un nivel de permiso desconocido (%d): la puerta cierra por defecto", h.Nombre(), int(nivel))}
	}
	return Veredicto{Permitido: true, Motivo: "aprobado"}
}
