// Recoger las instantáneas de la Legion, incluidas las atrasadas:
// si la MSI durmió el día de la corrida, la instantánea espera
// en la Legion con su fecha real. Sin huecos.
package remote

import (
	"context"

	"igor/internal/contrato"
)

// prefijoInstantanea nombra los archivos del recolector:
// instantanea-AAAA-MM-DD-HHMMSS.json (la fecha va en el nombre,
// para ordenar sin abrir).
const prefijoInstantanea = "instantanea-"

// NombreInstantanea construye el nombre de archivo de una corrida.
func NombreInstantanea(fecha string) string { return nombreParte(prefijoInstantanea, fecha) }

// NombreInstantaneaValido dice si el nombre es EXACTAMENTE el
// que genera la casa: instantanea-AAAAMMDD-HHMMSS.json, con
// dígitos y un solo guion en su sitio (R-3). El nombre entra en
// un comando remoto: la lista blanca es la única puerta, y
// ningún texto libre llega al intérprete de la Legion.
func NombreInstantaneaValido(nombre string) bool {
	return nombreParteValido(prefijoInstantanea, nombre)
}

// ListarInstantaneas devuelve los nombres disponibles, de la más
// vieja a la más nueva.
func (b *Brazo) ListarInstantaneas(ctx context.Context) ([]string, error) {
	return b.listarPartes(ctx, NombreInstantaneaValido)
}

// LeerInstantanea lee y decodifica una instantánea por su nombre.
func (b *Brazo) LeerInstantanea(ctx context.Context, nombre string) (contrato.Instantanea, error) {
	return leerParteNombrado[contrato.Instantanea](b, ctx, nombre, NombreInstantaneaValido, "instantánea", "instantánea")
}
