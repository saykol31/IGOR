// Espacio libre y ocupado por volumen.
package storage

import (
	"fmt"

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
	total := st.Blocks * uint64(st.Bsize)
	libre := st.Bavail * uint64(st.Bsize)
	v := contrato.Volumen{Ruta: ruta, TotalBytes: total, LibreBytes: libre}
	if total > 0 {
		v.UsadoPct = int(100 * (total - libre) / total)
	}
	return v, nil
}
