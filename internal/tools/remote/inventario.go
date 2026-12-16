// Recoger los inventarios de fotos de la Legion: el brazo
// los lista y los lee con la misma disciplina que las
// instantáneas — el nombre entra en un comando remoto, así
// que la lista blanca de nombres es la única puerta (R-3).
package remote

import (
	"context"
	"strconv"
	"strings"

	"igor/internal/contrato"
)

// prefijoInventario nombra los archivos del modo fotos del
// recolector: inventario-AAAA-MM-DD-HHMMSS.json.
const prefijoInventario = "inventario-"

// NombreInventario construye el nombre de archivo de una
// corrida de inventario, con la misma forma compacta que
// NombreInstantanea.
func NombreInventario(fecha string) string { return nombreParte(prefijoInventario, fecha) }

// NombreInventarioValido dice si el nombre es EXACTAMENTE el
// que genera la casa: inventario-AAAAMMDD-HHMMSS.json.
func NombreInventarioValido(nombre string) bool { return nombreParteValido(prefijoInventario, nombre) }

// ListarInventarios devuelve los nombres disponibles, de la
// corrida más vieja a la más nueva. Los archivos de detalle
// no pasan la lista blanca y no se listan: son del informe,
// no del brazo.
func (b *Brazo) ListarInventarios(ctx context.Context) ([]string, error) {
	return b.listarPartes(ctx, NombreInventarioValido)
}

// LeerInventario lee y decodifica un inventario por su nombre.
func (b *Brazo) LeerInventario(ctx context.Context, nombre string) (contrato.InventarioFotos, error) {
	return leerParteNombrado[contrato.InventarioFotos](b, ctx, nombre, NombreInventarioValido, "inventario", "inventario")
}

// gib formatea bytes en la unidad que se lee sin mentir:
// redondea (truncar decía 1,9 de 1,99) y baja a MiB/KiB/B
// antes que decir «0,0 GiB» de algo que sí pesa (bajas
// familia 6, el «ha perdido 0,0 GiB» del plano).
func gib(b uint64) string {
	if b == 0 {
		return "0 B"
	}
	unidades := []struct {
		nombre string
		factor float64
	}{{"GiB", 1024 * 1024 * 1024}, {"MiB", 1024 * 1024}, {"KiB", 1024}}
	for i, u := range unidades {
		valor := float64(b) / u.factor
		if valor < 1 {
			continue
		}
		redondeado := float64(int64(valor*10+0.5)) / 10
		if redondeado >= 1024 && i > 0 {
			return "1,0 " + unidades[i-1].nombre
		}
		entera := int64(redondeado)
		decimal := int64(redondeado*10+0.5) - entera*10
		return strconv.FormatInt(entera, 10) + "," + strconv.FormatInt(decimal, 10) + " " + u.nombre
	}
	return strconv.FormatUint(b, 10) + " B"
}

// ResumenInventario cuenta un inventario en pocas líneas:
// el informe de lo que quedó, con los números de la mano.
func ResumenInventario(inv contrato.InventarioFotos) string {
	var sb strings.Builder
	sb.WriteString("Inventario de fotos del " + inv.Fecha + " tomado en " + inv.Maquina + ".")
	sb.WriteString("\n- Registradas en Immich: " + strconv.Itoa(inv.Registradas) +
		"; en el disco: " + strconv.Itoa(inv.EnDisco) + " archivos (" + gib(inv.EnDiscoBytes) + ").")
	sb.WriteString("\n- Huérfanas (en el disco, fuera de Immich): " + strconv.Itoa(inv.Huerfanas) +
		" (" + gib(inv.HuerfanasBytes) + ").")
	sb.WriteString("\n- Ya en Immich (duplicadas): " + strconv.Itoa(inv.Duplicadas) +
		" (" + gib(inv.DuplicadasBytes) + ") — candidatas a trash, solo con tu orden.")
	sb.WriteString("\n- Únicas (Immich no las tiene): " + strconv.Itoa(inv.Unicas) +
		" (" + gib(inv.UnicasBytes) + ") — candidatas a entrar por la puerta.")
	if inv.Repetidas > 0 {
		sb.WriteString("\n- Repetidas entre las huérfanas mismas: " + strconv.Itoa(inv.Repetidas) + " copias de más.")
	}
	if inv.Raras > 0 {
		sb.WriteString("\n- Raras (no son foto ni video): " + strconv.Itoa(inv.Raras) +
			" (" + gib(inv.RarasBytes) + ") — candidatas a trash, solo con tu orden.")
	}
	for _, c := range inv.Clases {
		sb.WriteString("\n- Clase " + c.Clase + ": " + strconv.Itoa(c.Cantidad) + " (" + gib(c.Bytes) + ").")
	}
	if inv.PorClasificar > 0 {
		sb.WriteString("\n- Por clasificar (paisajes, ciudades y trabajo piden la pasada semántica): " +
			strconv.Itoa(inv.PorClasificar) + ".")
	}
	if inv.Detalle != "" {
		sb.WriteString("\n- El detalle por archivo quedó en la Legion: " + inv.Detalle + ".")
	}
	for _, n := range inv.Notas {
		sb.WriteString("\n- Nota: " + n)
	}
	return sb.String()
}
