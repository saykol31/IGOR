// La instantánea vigente de servicios: el archivo que
// el recolector de la Legion reescribe cada minuto con
// la salida de la sonda. El brazo lo lee — por disco si
// es local, por SSH si es remoto — y nada más: desde
// el sellado del grupo docker (2026-12-05), la cuenta
// del brazo no ejecuta la sonda ni toca el socket.
package remote

import (
	"context"

	"igor/internal/contrato"
)

// NombreServiciosVigente es el nombre fijo del archivo
// del pulso: no es un archivo histórico, es el vigente
// — cada corrida de la sonda lo pisa.
const NombreServiciosVigente = "servicios-vigente.json"

// LeerServiciosVigente lee y decodifica la instantánea
// vigente de servicios de la carpeta de instantáneas.
func (b *Brazo) LeerServiciosVigente(ctx context.Context) (contrato.InstantaneaServicios, error) {
	return leerParte[contrato.InstantaneaServicios](b, ctx, NombreServiciosVigente, "instantánea de servicios")
}
