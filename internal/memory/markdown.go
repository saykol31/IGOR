// El puente con la memoria Markdown (M-01): MEMORY.md entra
// como hechos al arrancar y el diario DAILY/ refleja lo que
// Igor aprende. Los archivos son la cara legible de la
// memoria; la base sigue siendo la que manda al operar.
package memory

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"igor/internal/utilidades"
)

// FijarDiario fija la carpeta del diario Markdown (DAILY/):
// cada hecho nuevo se anota en el archivo de su día.
func (a *Almacen) FijarDiario(dir string) {
	a.muDiario.Lock()
	defer a.muDiario.Unlock()
	a.dirDiario = dir
}

// carpetaDiario devuelve la carpeta fijada, bajo llave.
func (a *Almacen) carpetaDiario() string {
	a.muDiario.RLock()
	defer a.muDiario.RUnlock()
	return a.dirDiario
}

// anotarEnDiario añade un hecho nuevo al archivo del día. Lo
// llama la escritora desde Aprender, solo para hechos que
// acaban de nacer. Un fallo del espejo no tumba el hecho: la
// base ya lo guarda, y el diario es su reflejo, no su dueño.
func (a *Almacen) anotarEnDiario(tema, hecho, fuente string) {
	dirDiario := a.carpetaDiario()
	if dirDiario == "" {
		return
	}
	instante := time.Now().UTC()
	if err := utilidades.AsegurarDirectorioPrivado(dirDiario); err != nil {
		return
	}
	// Una sola viñeta por hecho: un salto en el tema o el
	// hecho no inyecta viñetas nuevas en el diario (que al
	// reimportar serían hechos forjados).
	linea := "- " + instante.Format("15:04") + " · " +
		utilidades.SanearUnaLinea(tema) + " — " +
		utilidades.SanearUnaLinea(hecho)
	if fuente != "" {
		linea += " (fuente: " + utilidades.SanearUnaLinea(fuente) + ")"
	}
	ruta := filepath.Join(dirDiario, instante.Format("2006-01-02")+".md")
	_ = utilidades.AgregarDurable(ruta, []byte(linea), 0o640)
}

// ImportarMD aprende las líneas-viñeta (las que empiezan por
// «- ») de un archivo Markdown como hechos de la casa: lo que
// Esequiel escribe a mano en MEMORY.md, Igor lo sabe al
// arrancar — la corrección se hace permanente escribiéndola
// donde se lee en cada arranque —. Devuelve cuántas líneas se
// leyeron; reimportar no duplica (el hecho ya está). Un
// archivo ausente no es un error: la casa puede no tenerlo.
func (a *Almacen) ImportarMD(ctx context.Context, ruta string) (int, error) {
	crudo, err := os.ReadFile(ruta)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n := 0
	for _, linea := range strings.Split(string(crudo), "\n") {
		linea = strings.TrimSpace(linea)
		if !strings.HasPrefix(linea, "- ") {
			continue
		}
		texto := strings.TrimSpace(strings.TrimPrefix(linea, "- "))
		if texto == "" {
			continue
		}
		if err := a.Aprender(ctx, "casa", texto, filepath.Base(ruta)); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
