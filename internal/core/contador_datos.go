// La alimentación del contador por el brazo (2026-12-05):
// hasta aquí, la vigía del contador corría el núcleo
// contra la ruta local que el entorno nombrara, y lo
// que hubiera en esa ruta era lo que el contador veía —
// nadie traía el CSV de la Legion, donde la cadena de
// SMT lo alimenta cada día. Desde esta pieza, cada
// lectura de la vigía trae primero la copia vigente
// por el brazo y la deja en la ruta local: el contador
// juzga con los datos de la Legion, no con una copia
// olvidada. Si la traída falla, la copia local anterior
// se queda — y el error queda en la bitácora.
package core

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"igor/internal/tools/remote"
)

// sincronizarDatosCorriente trae la copia vigente del
// CSV de la corriente por el brazo y la escribe en la
// ruta local que el contador come, de forma atómica
// (temporal y renombre): el contador nunca lee un
// archivo a medio escribir. Una traída vacía o que no
// parece un CSV no toca la copia local.
func sincronizarDatosCorriente(ctx context.Context, brazo *remote.Brazo, rutaLocal string, log *Bitacora) {
	if brazo == nil || rutaLocal == "" {
		return
	}
	datos, err := brazo.LeerDatosCorriente(ctx)
	if err != nil {
		log.Aviso("contador: traer los datos de la corriente de la Legion: %v", err)
		return
	}
	if len(datos) == 0 || !bytes.Contains(datos, []byte(",")) {
		log.Aviso("contador: los datos traídos de la Legion no parecen un CSV (%d bytes); la copia local no se toca", len(datos))
		return
	}
	tmp := rutaLocal + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o644); err != nil {
		log.Aviso("contador: escribir los datos traídos: %v", err)
		return
	}
	if err := os.Rename(tmp, rutaLocal); err != nil {
		log.Aviso("contador: renombrar los datos traídos: %v", err)
		return
	}
	log.Evento("contador", fmt.Sprintf("datos de la corriente traídos de la Legion: %d bytes", len(datos)))
}
