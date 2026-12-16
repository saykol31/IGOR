// Recoger los ingresos de fotos de la Legion: el brazo los
// lista y los lee con la misma disciplina que los
// inventarios — el nombre entra en un comando remoto, así
// que la lista blanca de nombres es la única puerta (R-3).
package remote

import (
	"context"
	"strconv"
	"strings"

	"igor/internal/contrato"
)

// prefijoIngreso nombra los archivos del modo ingresar del
// recolector: ingreso-AAAA-MM-DD-HHMMSS.json.
const prefijoIngreso = "ingreso-"

// NombreIngreso construye el nombre de archivo de una
// corrida de ingreso, con la misma forma compacta que
// NombreInventario.
func NombreIngreso(fecha string) string { return nombreParte(prefijoIngreso, fecha) }

// NombreIngresoValido dice si el nombre es EXACTAMENTE el
// que genera la casa: ingreso-AAAAMMDD-HHMMSS.json.
func NombreIngresoValido(nombre string) bool { return nombreParteValido(prefijoIngreso, nombre) }

// ListarIngresos devuelve los nombres disponibles, de la
// corrida más vieja a la más nueva.
func (b *Brazo) ListarIngresos(ctx context.Context) ([]string, error) {
	return b.listarPartes(ctx, NombreIngresoValido)
}

// LeerIngreso lee y decodifica un ingreso por su nombre.
func (b *Brazo) LeerIngreso(ctx context.Context, nombre string) (contrato.IngresoFotos, error) {
	return leerParteNombrado[contrato.IngresoFotos](b, ctx, nombre, NombreIngresoValido, "ingreso", "ingreso")
}

// ResumenIngreso cuenta un ingreso en pocas líneas: la
// cuenta de lo que entró, con los números de la mano.
func ResumenIngreso(ing contrato.IngresoFotos) string {
	var sb strings.Builder
	sb.WriteString("Ingreso de fotos del " + ing.Fecha + " desde el " + ing.Inventario + ".")
	sb.WriteString("\n- Intentadas: " + strconv.Itoa(ing.Intentadas) +
		"; subidas: " + strconv.Itoa(ing.Subidas) +
		"; ya estaban: " + strconv.Itoa(ing.YaEstaban) +
		"; fallidas: " + strconv.Itoa(ing.Fallidas) + ".")
	for _, f := range ing.Fallos {
		sb.WriteString("\n- Fallo: " + f.Ruta + " — " + f.Motivo)
	}
	if ing.Detalle != "" {
		sb.WriteString("\n- El detalle por archivo quedó en la Legion: " + ing.Detalle + ".")
	}
	for _, n := range ing.Notas {
		sb.WriteString("\n- Nota: " + n)
	}
	return sb.String()
}
