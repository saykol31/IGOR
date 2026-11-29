// Metadatos de archivos.
package files

import (
	"fmt"
	"os"
	"time"
)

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

// Metadatos lee la ficha de una ruta.
func Metadatos(ruta string) (MetadatosDe, error) {
	info, err := os.Stat(ruta)
	if err != nil {
		return MetadatosDe{}, err
	}
	return MetadatosDe{
		Ruta:         ruta,
		EsDirectorio: info.IsDir(),
		Tamano:       info.Size(),
		Modificado:   info.ModTime().Format(time.RFC3339),
		Permisos:     info.Mode().Perm().String(),
	}, nil
}
