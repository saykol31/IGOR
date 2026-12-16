// Metadatos de archivos.
package files

import "fmt"

// MetadatosDe resume un archivo o directorio.
type MetadatosDe struct {
	Ruta         string `json:"ruta"`
	EsDirectorio bool   `json:"es_directorio"`
	Tamano       int64  `json:"tamano"`
	Modificado   string `json:"modificado"`
	Permisos     string `json:"permisos"`
}

// Resumen lo cuenta en una línea de informe.
func (m MetadatosDe) Resumen() string {
	tipo := "archivo"
	if m.EsDirectorio {
		tipo = "directorio"
	}
	return fmt.Sprintf("%s (%s): %d bytes, modificado %s, permisos %s",
		m.Ruta, tipo, m.Tamano, m.Modificado, m.Permisos)
}

// No hay lector suelto de metadatos: la ficha sale por la
// jaula (Raices.Abrir y Acceso.Stat en files.go). Un
// Metadatos(ruta) exportado leía cualquier ruta sin raíces
// y no tenía llamadores; se retiró en vez de dejar la
// puerta abierta.
