// Recoger los inventarios del multimedia de Jellyfin:
// el brazo los lista y los lee con la misma disciplina
// que los de fotos — el nombre entra en un comando
// remoto, así que la lista blanca de nombres es la
// única puerta (R-3).
package remote

import (
	"context"
	"strconv"
	"strings"

	"igor/internal/contrato"
)

// prefijoMultimedia nombra los archivos del modo
// multimedia del recolector: multimedia-AAAAMMDD-HHMMSS.json.
const prefijoMultimedia = "multimedia-"

// NombreMultimedia construye el nombre de archivo de
// una corrida del inventario multimedia.
func NombreMultimedia(fecha string) string { return nombreParte(prefijoMultimedia, fecha) }

// NombreMultimediaValido dice si el nombre es
// EXACTAMENTE el que genera la casa.
func NombreMultimediaValido(nombre string) bool { return nombreParteValido(prefijoMultimedia, nombre) }

// ListarMultimedia lista los inventarios multimedia
// que el recolector dejó en la carpeta de instantáneas.
func (b *Brazo) ListarMultimedia(ctx context.Context) ([]string, error) {
	return b.listarPartes(ctx, NombreMultimediaValido)
}

// LeerMultimedia lee y decodifica un inventario
// multimedia por su nombre.
func (b *Brazo) LeerMultimedia(ctx context.Context, nombre string) (contrato.InventarioMultimedia, error) {
	return leerParteNombrado[contrato.InventarioMultimedia](b, ctx, nombre, NombreMultimediaValido, "inventario multimedia", "inventario multimedia")
}

// ResumenMultimedia cuenta un inventario multimedia en
// pocas líneas: el informe de lo que el catálogo tiene.
func ResumenMultimedia(inv contrato.InventarioMultimedia) string {
	var sb strings.Builder
	sb.WriteString("Inventario del multimedia de Jellyfin del " + inv.Fecha + " tomado en " + inv.Maquina + ".")
	sb.WriteString("\n- Películas: " + strconv.Itoa(inv.Peliculas) +
		"; series: " + strconv.Itoa(inv.Series) + " con " + strconv.Itoa(inv.Episodios) + " episodios" +
		"; canciones: " + strconv.Itoa(inv.Canciones) + "; otros vídeos: " + strconv.Itoa(inv.Videos) + ".")
	for _, bib := range inv.Bibliotecas {
		sb.WriteString("\n- Biblioteca «" + bib.Nombre + "» (" + bib.Tipo + "): " + strconv.Itoa(bib.Elementos) + " elementos.")
	}
	return sb.String()
}
