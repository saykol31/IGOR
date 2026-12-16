// Espacio libre y ocupado por volumen.
package storage

import (
	"fmt"
	"math"

	"igor/internal/contrato"

	"golang.org/x/sys/unix"
)

// Espacio mide el volumen donde vive una ruta.
func Espacio(ruta string) (contrato.Volumen, error) {
	if ruta == "" {
		ruta = "/"
	}
	var st unix.Statfs_t
	if err := unix.Statfs(ruta, &st); err != nil {
		return contrato.Volumen{}, fmt.Errorf("medir %s: %w", ruta, err)
	}
	if st.Blocks == 0 {
		return contrato.Volumen{}, fmt.Errorf("medir %s: sin tamaño medible (0 bloques)", ruta)
	}
	return volumenDesdeStatfs(ruta, st.Blocks, st.Bfree, st.Bavail, uint64(st.Bsize)), nil
}

// volumenDesdeStatfs compone el volumen como lo cuenta df:
// UsadoPct = usado/(usado+disponible), con usado =
// bloques-libres. La cuenta anterior, (total-bavail)/total,
// metía la reserva de root (bfree-bavail) como usada y movía
// los umbrales de alerta; y truncaba el porcentaje en vez de
// redondearlo, retrasando el aviso (bajas familia 6).
// LibreBytes sigue siendo bavail: lo que un usuario sin
// privilegios puede escribir de verdad.
func volumenDesdeStatfs(ruta string, bloques, libres, disponibles, tamBloque uint64) contrato.Volumen {
	total := bloques * tamBloque
	libre := disponibles * tamBloque
	if libre > total {
		libre = total
	}
	v := contrato.Volumen{Ruta: ruta, TotalBytes: total, LibreBytes: libre}
	var usado uint64
	if bloques > libres {
		usado = bloques - libres
	}
	if denominador := usado + disponibles; denominador > 0 {
		v.UsadoPct = int(math.Round(100 * float64(usado) / float64(denominador)))
	}
	return v
}
