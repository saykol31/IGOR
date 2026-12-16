// El permiso de cada herramienta: lectura libre, destrucción solo con autorización.
package tools

// Permiso es el nivel de una herramienta. La puerta de seguridad
// decide con este nivel: leer es libre; escribir necesita que la
// petición traiga aprobación; destruir, además, aprobación expresa
// para esa acción concreta.
type Permiso int

const (
	// PermisoLectura observa sin tocar: libre para cualquier petición.
	PermisoLectura Permiso = iota
	// PermisoEscritura cambia el estado de algo reversible.
	PermisoEscritura
	// PermisoDestructivo borra o altera sin vuelta atrás.
	PermisoDestructivo
)

// String nombra el nivel para la bitácora y los informes.
func (p Permiso) String() string {
	switch p {
	case PermisoLectura:
		return "lectura"
	case PermisoEscritura:
		return "escritura"
	case PermisoDestructivo:
		return "destructivo"
	}
	return "desconocido"
}

// NecesitaAprobacion dice si el nivel exige aprobación de
// Esequiel. Solo la lectura conocida es libre: un nivel
// desconocido o negativo deniega por defecto, no se trata
// como lectura (bajas familia 5).
func (p Permiso) NecesitaAprobacion() bool { return p != PermisoLectura }
