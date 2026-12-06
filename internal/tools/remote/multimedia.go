// Recoger los inventarios del multimedia de Jellyfin:
// el brazo los lista y los lee con la misma disciplina
// que los de fotos — el nombre entra en un comando
// remoto, así que la lista blanca de nombres es la
// única puerta (R-3).
package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"igor/internal/contrato"
)

// prefijoMultimedia nombra los archivos del modo
// multimedia del recolector: multimedia-AAAAMMDD-HHMMSS.json.
const prefijoMultimedia = "multimedia-"

// NombreMultimedia construye el nombre de archivo de
// una corrida del inventario multimedia.
func NombreMultimedia(fecha string) string {
	limpia := strings.NewReplacer("-", "", ":", "", "T", "-", "Z", "").Replace(fecha)
	if len(limpia) > 15 {
		limpia = limpia[:15]
	}
	return prefijoMultimedia + limpia + ".json"
}

// NombreMultimediaValido dice si el nombre es
// EXACTAMENTE el que genera la casa.
func NombreMultimediaValido(nombre string) bool {
	const sufijo = ".json"
	if !strings.HasPrefix(nombre, prefijoMultimedia) || !strings.HasSuffix(nombre, sufijo) {
		return false
	}
	cuerpo := strings.TrimSuffix(strings.TrimPrefix(nombre, prefijoMultimedia), sufijo)
	if len(cuerpo) != 15 || cuerpo[8] != '-' {
		return false
	}
	for i, r := range cuerpo {
		if i == 8 {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ListarMultimedia lista los inventarios multimedia
// que el recolector dejó en la carpeta de instantáneas.
func (b *Brazo) ListarMultimedia(ctx context.Context) ([]string, error) {
	var nombres []string
	if b.Local {
		entradas, err := os.ReadDir(b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, e := range entradas {
			if NombreMultimediaValido(e.Name()) {
				nombres = append(nombres, e.Name())
			}
		}
	} else {
		salida, err := b.EjecutarSSH(ctx, "ls -1 "+b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, linea := range strings.Split(salida, "\n") {
			linea = strings.TrimSpace(linea)
			if NombreMultimediaValido(linea) {
				nombres = append(nombres, linea)
			}
		}
	}
	sort.Strings(nombres)
	return nombres, nil
}

// LeerMultimedia lee y decodifica un inventario
// multimedia por su nombre.
func (b *Brazo) LeerMultimedia(ctx context.Context, nombre string) (contrato.InventarioMultimedia, error) {
	if !NombreMultimediaValido(nombre) {
		return contrato.InventarioMultimedia{}, fmt.Errorf("nombre de inventario multimedia no válido: %s", nombre)
	}
	var crudo []byte
	var err error
	if b.Local {
		crudo, err = os.ReadFile(filepath.Join(b.DirInstantaneas, nombre))
	} else {
		var salida string
		salida, err = b.EjecutarSSH(ctx, "cat "+b.DirInstantaneas+"/"+nombre)
		crudo = []byte(salida)
	}
	if err != nil {
		return contrato.InventarioMultimedia{}, err
	}
	var inv contrato.InventarioMultimedia
	if err := json.Unmarshal(crudo, &inv); err != nil {
		return contrato.InventarioMultimedia{}, fmt.Errorf("inventario multimedia ilegible: %w", err)
	}
	return inv, nil
}

// ResumenMultimedia cuenta un inventario multimedia en
// pocas líneas: el informe de lo que el catálogo tiene.
func ResumenMultimedia(inv contrato.InventarioMultimedia) string {
	var sb strings.Builder
	sb.WriteString("Inventario del multimedia de Jellyfin del " + inv.Fecha + " tomado en " + inv.Maquina + ".")
	sb.WriteString("\n- Películas: " + itoa(inv.Peliculas) +
		"; series: " + itoa(inv.Series) + " con " + itoa(inv.Episodios) + " episodios" +
		"; canciones: " + itoa(inv.Canciones) + "; otros vídeos: " + itoa(inv.Videos) + ".")
	for _, bib := range inv.Bibliotecas {
		sb.WriteString("\n- Biblioteca «" + bib.Nombre + "» (" + bib.Tipo + "): " + itoa(bib.Elementos) + " elementos.")
	}
	return sb.String()
}
