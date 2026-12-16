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
	"fmt"
	"io"
	"os"
	"syscall"
)

// NombreDatosCorriente es el nombre de la copia del
// CSV de la corriente en la carpeta de instantáneas:
// un solo archivo, pisado en cada copia del recolector.
const NombreDatosCorriente = "datos-corriente.csv"

// techoDatosCorriente es el tope del CSV en bytes: el mismo
// 16 MiB del camino remoto (topeSalidaRemota) y de los
// partes locales. El CSV de SMT crece por filas diarias;
// pasado el techo algo no es el CSV y se declara, no se
// carga entero en memoria (bajas familia 7: el local leía
// con io.ReadAll sin tope).
const techoDatosCorriente = 16 << 20

// LeerDatosCorriente lee la copia vigente del CSV de
// la corriente de la carpeta de instantáneas y
// devuelve sus bytes, sin tocarlos: el contador es
// quien sabe leerlos.
func (b *Brazo) LeerDatosCorriente(ctx context.Context) ([]byte, error) {
	if b.Local {
		// Cercado con os.Root, como los partes: no sigue
		// un symlink que salga del directorio.
		raiz, err := os.OpenRoot(b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		defer func() { _ = raiz.Close() }()
		// O_NONBLOCK + regular: un FIFO en el lugar del CSV
		// es error declarado, no una lectura bloqueada.
		f, err := raiz.OpenFile(NombreDatosCorriente, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("los datos de la corriente no son un archivo regular")
		}
		datos, err := io.ReadAll(io.LimitReader(f, techoDatosCorriente+1))
		if err != nil {
			return nil, err
		}
		if len(datos) > techoDatosCorriente {
			return nil, fmt.Errorf("el CSV de la corriente pasa el techo de %d bytes", techoDatosCorriente)
		}
		return datos, nil
	}
	// Remoto: el mismo comando cercado de los partes
	// (realpath dentro del directorio o error sin leer);
	// ejecutar sin Local es el SSH de siempre y ya topa la
	// salida; el chequeo de abajo deja el mismo techo
	// declarado aunque aquel tope cambie.
	salida, err := b.ejecutar(ctx, comandoLeerParte(b.DirInstantaneas, NombreDatosCorriente))
	if err != nil {
		return nil, err
	}
	if len(salida) > techoDatosCorriente {
		return nil, fmt.Errorf("el CSV de la corriente pasa el techo de %d bytes", techoDatosCorriente)
	}
	return []byte(salida), nil
}
