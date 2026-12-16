// Recoger los censos de red de la Legion: el brazo los
// lista y los lee con la misma disciplina que los
// inventarios — el nombre entra en un comando remoto,
// así que la lista blanca de nombres es la única puerta
// (R-3).
package remote

import (
	"context"
	"strconv"
	"strings"

	"igor/internal/contrato"
)

// prefijoCenso nombra los archivos del modo red del
// recolector: censo-AAAA-MM-DD-HHMMSS.json.
const prefijoCenso = "censo-"

// NombreCenso construye el nombre de archivo de una
// corrida de censo, con la misma forma compacta que
// NombreInventario.
func NombreCenso(fecha string) string { return nombreParte(prefijoCenso, fecha) }

// NombreCensoValido dice si el nombre es EXACTAMENTE el
// que genera la casa: censo-AAAAMMDD-HHMMSS.json.
func NombreCensoValido(nombre string) bool { return nombreParteValido(prefijoCenso, nombre) }

// ListarCensos devuelve los nombres disponibles, de la
// corrida más vieja a la más nueva.
func (b *Brazo) ListarCensos(ctx context.Context) ([]string, error) {
	return b.listarPartes(ctx, NombreCensoValido)
}

// LeerCenso lee y decodifica un censo por su nombre.
func (b *Brazo) LeerCenso(ctx context.Context, nombre string) (contrato.CensoRed, error) {
	return leerParteNombrado[contrato.CensoRed](b, ctx, nombre, NombreCensoValido, "censo", "censo")
}

// ResumenCenso cuenta un censo en pocas líneas: los
// dispositivos que respondieron, con su IP, su MAC y el
// nombre que la casa les conoce — el informe del que
// Igor responde cuando le preguntan por la red.
func ResumenCenso(censo contrato.CensoRed) string {
	var sb strings.Builder
	sb.WriteString("Censo de red del " + censo.Fecha + " tomado en " + censo.Maquina +
		" (" + censo.Propia + ", interfaz " + censo.Interfaz + ").")
	sb.WriteString("\n- Red barrida: " + censo.Red + ".")
	sb.WriteString("\n- Dispositivos que respondieron: " + strconv.Itoa(censo.Total) + ".")
	for _, d := range censo.Dispositivos {
		linea := "\n- " + d.IP + " — MAC " + d.MAC
		if d.Nombre != "" {
			linea += " — " + d.Nombre
		}
		linea += " (" + d.Estado + ")"
		sb.WriteString(linea)
	}
	for _, n := range censo.Notas {
		sb.WriteString("\n- Nota: " + n)
	}
	return sb.String()
}
