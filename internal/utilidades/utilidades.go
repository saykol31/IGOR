// Utilidades mínimas compartidas: una sola copia de las guardas
// que antes vivían repetidas por paquete (rebanada utilidades,
// 2026-12-15). Sin gobierno: solo lectura de entorno y búsqueda.
package utilidades

import (
	"os"
	"strings"
)

// Getenv devuelve la variable de entorno o el defecto si falta o
// está vacía: la misma guarda que tenían core, puente y recolector.
func Getenv(clave, defecto string) string {
	if v := os.Getenv(clave); v != "" {
		return v
	}
	return defecto
}

// ContieneAlguno dice si el texto contiene alguna de las agujas.
func ContieneAlguno(t string, agujas ...string) bool {
	for _, a := range agujas {
		if strings.Contains(t, a) {
			return true
		}
	}
	return false
}
