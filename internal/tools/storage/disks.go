// Discos y volúmenes de la casa.
package storage

import (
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

// Volumenes lista los volúmenes reales montados, con su espacio.
func Volumenes() ([]contrato.Volumen, error) {
	crudo, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, err
	}
	vistos := map[string]bool{}
	var salida []contrato.Volumen
	for _, linea := range strings.Split(string(crudo), "\n") {
		campos := strings.Fields(linea)
		if len(campos) < 3 {
			continue
		}
		dispositivo, ruta, fs := campos[0], desescapar(campos[1]), campos[2]
		if !sistemasReales[fs] || vistos[ruta] {
			continue
		}
		vistos[ruta] = true
		v, err := Espacio(ruta)
		if err != nil {
			continue
		}
		v.Dispositivo = dispositivo
		salida = append(salida, v)
	}
	return salida, nil
}

// desescapar deshace los escapes octales de /proc/mounts (\040 = espacio).
func desescapar(s string) string {
	r := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return r.Replace(s)
}
