// Recoger los inventarios de fotos de la Legion: el brazo
// los lista y los lee con la misma disciplina que las
// instantáneas — el nombre entra en un comando remoto, así
// que la lista blanca de nombres es la única puerta (R-3).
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

// prefijoInventario nombra los archivos del modo fotos del
// recolector: inventario-AAAA-MM-DD-HHMMSS.json.
const prefijoInventario = "inventario-"

// NombreInventario construye el nombre de archivo de una
// corrida de inventario, con la misma forma compacta que
// NombreInstantanea.
func NombreInventario(fecha string) string {
	limpia := strings.NewReplacer("-", "", ":", "", "T", "-", "Z", "").Replace(fecha)
	if len(limpia) > 15 {
		limpia = limpia[:15]
	}
	return prefijoInventario + limpia + ".json"
}

// NombreInventarioValido dice si el nombre es EXACTAMENTE el
// que genera la casa: inventario-AAAAMMDD-HHMMSS.json.
func NombreInventarioValido(nombre string) bool {
	const sufijo = ".json"
	if !strings.HasPrefix(nombre, prefijoInventario) || !strings.HasSuffix(nombre, sufijo) {
		return false
	}
	cuerpo := strings.TrimSuffix(strings.TrimPrefix(nombre, prefijoInventario), sufijo)
	if len(cuerpo) != 15 || cuerpo[8] != '-' {
		return false
	}
	for i := 0; i < len(cuerpo); i++ {
		if i == 8 {
			continue
		}
		if cuerpo[i] < '0' || cuerpo[i] > '9' {
			return false
		}
	}
	return true
}

// ListarInventarios devuelve los nombres disponibles, de la
// corrida más vieja a la más nueva. Los archivos de detalle
// no pasan la lista blanca y no se listan: son del informe,
// no del brazo.
func (b *Brazo) ListarInventarios(ctx context.Context) ([]string, error) {
	var nombres []string
	if b.Local {
		entradas, err := os.ReadDir(b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, e := range entradas {
			if NombreInventarioValido(e.Name()) {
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
			if NombreInventarioValido(linea) {
				nombres = append(nombres, linea)
			}
		}
	}
	sort.Strings(nombres)
	return nombres, nil
}

// LeerInventario lee y decodifica un inventario por su nombre.
func (b *Brazo) LeerInventario(ctx context.Context, nombre string) (contrato.InventarioFotos, error) {
	if !NombreInventarioValido(nombre) {
		return contrato.InventarioFotos{}, fmt.Errorf("nombre de inventario no válido: %s", nombre)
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
		return contrato.InventarioFotos{}, err
	}
	var inv contrato.InventarioFotos
	if err := json.Unmarshal(crudo, &inv); err != nil {
		return contrato.InventarioFotos{}, fmt.Errorf("inventario ilegible: %w", err)
	}
	return inv, nil
}

// gib formatea bytes como GiB con un decimal, a la manera
// de la casa (la misma que usa el monitor en sus alertas).
func gib(b uint64) string {
	valor := float64(b) / (1024 * 1024 * 1024)
	entera := int64(valor)
	decimal := int64((valor - float64(entera)) * 10)
	return itoa(int(entera)) + "," + itoa(int(decimal)) + " GiB"
}

// ResumenInventario cuenta un inventario en pocas líneas:
// el informe de lo que quedó, con los números de la mano.
func ResumenInventario(inv contrato.InventarioFotos) string {
	var sb strings.Builder
	sb.WriteString("Inventario de fotos del " + inv.Fecha + " tomado en " + inv.Maquina + ".")
	sb.WriteString("\n- Registradas en Immich: " + itoa(inv.Registradas) +
		"; en el disco: " + itoa(inv.EnDisco) + " archivos (" + gib(inv.EnDiscoBytes) + ").")
	sb.WriteString("\n- Huérfanas (en el disco, fuera de Immich): " + itoa(inv.Huerfanas) +
		" (" + gib(inv.HuerfanasBytes) + ").")
	sb.WriteString("\n- Ya en Immich (duplicadas): " + itoa(inv.Duplicadas) +
		" (" + gib(inv.DuplicadasBytes) + ") — candidatas a trash, solo con tu orden.")
	sb.WriteString("\n- Únicas (Immich no las tiene): " + itoa(inv.Unicas) +
		" (" + gib(inv.UnicasBytes) + ") — candidatas a entrar por la puerta.")
	if inv.Repetidas > 0 {
		sb.WriteString("\n- Repetidas entre las huérfanas mismas: " + itoa(inv.Repetidas) + " copias de más.")
	}
	if inv.Raras > 0 {
		sb.WriteString("\n- Raras (no son foto ni video): " + itoa(inv.Raras) +
			" (" + gib(inv.RarasBytes) + ") — candidatas a trash, solo con tu orden.")
	}
	for _, c := range inv.Clases {
		sb.WriteString("\n- Clase " + c.Clase + ": " + itoa(c.Cantidad) + " (" + gib(c.Bytes) + ").")
	}
	if inv.PorClasificar > 0 {
		sb.WriteString("\n- Por clasificar (paisajes, ciudades y trabajo piden la pasada semántica): " +
			itoa(inv.PorClasificar) + ".")
	}
	if inv.Detalle != "" {
		sb.WriteString("\n- El detalle por archivo quedó en la Legion: " + inv.Detalle + ".")
	}
	for _, n := range inv.Notas {
		sb.WriteString("\n- Nota: " + n)
	}
	return sb.String()
}
