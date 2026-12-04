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
)

// FijarDiario fija la carpeta del diario Markdown (DAILY/):
// cada hecho nuevo se anota en el archivo de su día.
func (a *Almacen) FijarDiario(dir string) { a.dirDiario = dir }

// anotarEnDiario añade un hecho nuevo al archivo del día. Lo
// llama la escritora desde Aprender, solo para hechos que
// acaban de nacer. Un fallo del espejo no tumba el hecho: la
// base ya lo guarda, y el diario es su reflejo, no su dueño.
func (a *Almacen) anotarEnDiario(tema, hecho, fuente string) {
	if a.dirDiario == "" {
		return
	}
	instante := time.Now().UTC()
	if err := os.MkdirAll(a.dirDiario, 0o755); err != nil {
		return
	}
	linea := "- " + instante.Format("15:04") + " · " + tema + " — " + hecho
	if fuente != "" {
		linea += " (fuente: " + fuente + ")"
	}
	ruta := filepath.Join(a.dirDiario, instante.Format("2006-01-02")+".md")
	f, err := os.OpenFile(ruta, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(linea + "\n")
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
