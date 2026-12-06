// La instantánea vigente de servicios: el archivo que
// el recolector de la Legion reescribe cada minuto con
// la salida de la sonda. El brazo lo lee — por disco si
// es local, por SSH si es remoto — y nada más: desde
// el sellado del grupo docker (2026-12-05), la cuenta
// del brazo no ejecuta la sonda ni toca el socket.
package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"igor/internal/contrato"
)

// NombreServiciosVigente es el nombre fijo del archivo
// del pulso: no es un archivo histórico, es el vigente
// — cada corrida de la sonda lo pisa.
const NombreServiciosVigente = "servicios-vigente.json"

// LeerServiciosVigente lee y decodifica la instantánea
// vigente de servicios de la carpeta de instantáneas.
func (b *Brazo) LeerServiciosVigente(ctx context.Context) (contrato.InstantaneaServicios, error) {
	var crudo []byte
	var err error
	if b.Local {
		crudo, err = os.ReadFile(filepath.Join(b.DirInstantaneas, NombreServiciosVigente))
	} else {
		var salida string
		salida, err = b.EjecutarSSH(ctx, "cat "+b.DirInstantaneas+"/"+NombreServiciosVigente)
		crudo = []byte(salida)
	}
	if err != nil {
		return contrato.InstantaneaServicios{}, err
	}
	var inst contrato.InstantaneaServicios
	if err := json.Unmarshal(crudo, &inst); err != nil {
		return contrato.InstantaneaServicios{}, fmt.Errorf("instantánea de servicios ilegible: %w", err)
	}
	return inst, nil
}
