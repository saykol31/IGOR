// Los datos de la corriente: el CSV que la cadena de
// SMT alimenta en la Legion y que el contador come. La
// cadena lo escribe como root en su carpeta propia,
// con permisos de root; el recolector deja una copia
// en la carpeta de instantáneas, y ESA copia es la que
// el brazo lee — el mismo patrón que el pulso de
// servicios tras su sellado.
package remote

import (
	"context"
	"os"
	"path/filepath"
)

// NombreDatosCorriente es el nombre de la copia del
// CSV de la corriente en la carpeta de instantáneas:
// un solo archivo, pisado en cada copia del recolector.
const NombreDatosCorriente = "datos-corriente.csv"

// LeerDatosCorriente lee la copia vigente del CSV de
// la corriente de la carpeta de instantáneas y
// devuelve sus bytes, sin tocarlos: el contador es
// quien sabe leerlos.
func (b *Brazo) LeerDatosCorriente(ctx context.Context) ([]byte, error) {
	if b.Local {
		return os.ReadFile(filepath.Join(b.DirInstantaneas, NombreDatosCorriente))
	}
	salida, err := b.EjecutarSSH(ctx, "cat "+b.DirInstantaneas+"/"+NombreDatosCorriente)
	if err != nil {
		return nil, err
	}
	return []byte(salida), nil
}
