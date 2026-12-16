// Discos y volúmenes de la casa.
package storage

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"igor/internal/contrato"
)

// sistemasReales son los sistemas de archivos que cuentan como
// volumen de la casa; el resto (proc, sysfs, tmpfs de sistema...)
// es ruido para un informe de discos.
var sistemasReales = map[string]bool{
	"ext2": true, "ext3": true, "ext4": true,
	"ntfs": true, "ntfs3": true, "fuseblk": true,
	"vfat": true, "exfat": true, "xfs": true, "btrfs": true, "zfs": true,
}

// montaje es una línea real de /proc/mounts ya desescapada.
type montaje struct {
	ruta, dispositivo, fs string
}

// parsearMontajes se queda con los sistemas reales. En un
// sobremontaje manda la ÚLTIMA línea, la que tapa a las demás
// sobre la misma ruta; antes ganaba la primera y el volumen
// reportado era el tapado (bajas familia 6).
func parsearMontajes(crudo string) []montaje {
	var montajes []montaje
	for _, linea := range strings.Split(crudo, "\n") {
		campos := strings.Fields(linea)
		if len(campos) < 3 {
			continue
		}
		m := montaje{dispositivo: desescapar(campos[0]), ruta: desescapar(campos[1]), fs: campos[2]}
		if !sistemasReales[m.fs] {
			continue
		}
		for i, previo := range montajes {
			if previo.ruta == m.ruta {
				montajes = append(montajes[:i], montajes[i+1:]...)
				break
			}
		}
		montajes = append(montajes, m)
	}
	return montajes
}

// Volumenes lista los volúmenes reales montados, con su espacio.
// Un montaje que no se puede medir no se salta en silencio ni
// tira los demás: vuelve el parcial bueno con el error que
// nombra los huecos (bajas familia 6).
func Volumenes() ([]contrato.Volumen, error) {
	crudo, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, err
	}
	return volumenesDesde(parsearMontajes(string(crudo)), Espacio)
}

func volumenesDesde(montajes []montaje, medir func(string) (contrato.Volumen, error)) ([]contrato.Volumen, error) {
	salida := []contrato.Volumen{}
	var huecos []error
	for _, m := range montajes {
		v, err := medir(m.ruta)
		if err != nil {
			huecos = append(huecos, fmt.Errorf("%s: %w", m.ruta, err))
			continue
		}
		v.Dispositivo = m.dispositivo
		salida = append(salida, v)
	}
	return salida, errors.Join(huecos...)
}

// desescapar deshace los escapes octales de /proc/mounts (\040 = espacio).
func desescapar(s string) string {
	r := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return r.Replace(s)
}
