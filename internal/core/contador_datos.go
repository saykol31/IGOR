// La alimentación del contador por el brazo (2026-12-05,
// curada 2026-12-14): cada lectura de la vigía trae la
// copia vigente del CSV de la Legion, donde la cadena de
// SMT lo alimenta cada día en formato crudo de seis
// columnas. El núcleo del contador, en cambio, come
// fecha,kwh de dos columnas: pisar su ruta con el crudo
// lo tumbaba («línea 1: se esperaban 2 columnas») y la
// guarda de traer.sh se negaba luego a repararlo.
//
// La cura separa rutas y convierte: el crudo aterriza en
// datos-crudo.csv, junto al acumulado, y la ruta que el
// contador come recibe la fusión convertida — el
// acumulado que ya había (días viejos que el crudo de la
// Legion ya no trae) más las filas nuevas del crudo, la
// más reciente manda por fecha. Si el acumulado quedó en
// crudo por el defecto viejo, la fusión lo lee igual y
// se cura solo. Si la traída falla o no trae filas
// legibles, la copia local no se toca.
package core

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"igor/internal/contador"
	"igor/internal/utilidades"
)

// NombreDatosCrudo es la ruta del CSV crudo de SMT junto
// al acumulado convertido: rutas separadas, cada formato
// en su archivo.
const NombreDatosCrudo = "datos-crudo.csv"

// sincronizarDatosCorriente trae la copia vigente del
// CSV crudo por el brazo, la deja en datos-crudo.csv y
// funde sus filas convertidas en la ruta local que el
// contador come (fecha,kwh), de forma atómica (temporal
// y renombre): el contador nunca lee un archivo a medio
// escribir ni en formato crudo.
func sincronizarDatosCorriente(ctx context.Context, brazo BrazoCasa, rutaLocal string, log *Bitacora) {
	if brazo == nil || rutaLocal == "" {
		return
	}
	datos, err := brazo.LeerDatosCorriente(ctx)
	if err != nil {
		log.Aviso("contador: traer los datos de la corriente de la Legion: %v", err)
		return
	}
	nuevas := filasCrudas(datos)
	if len(nuevas) == 0 {
		log.Aviso("contador: los datos traídos de la Legion no traen filas legibles (%d bytes); la copia local no se toca", len(datos))
		return
	}
	// El acumulado se lee ANTES de tocar nada (repasada
	// 2026-12-15, alta 9): si existe y no se puede leer, o
	// existe y no trae filas legibles, la fusión no lo pisa
	// con solo las filas nuevas — eso destruía la historia
	// en silencio. Solo su ausencia es un acumulado vacío.
	fusion := map[string]string{}
	anterior, err := os.ReadFile(rutaLocal)
	switch {
	case err == nil:
		if len(anterior) > 0 {
			fusion = filasAcumulado(anterior)
			if len(fusion) == 0 {
				log.Aviso("contador: el acumulado %s existe pero no trae filas legibles; no se pisa", rutaLocal)
				return
			}
		}
	case os.IsNotExist(err):
		// Primera traída: no hay historia que conservar.
	default:
		log.Aviso("contador: leer el acumulado %s: %v; no se toca", rutaLocal, err)
		return
	}
	rutaCrudo := filepath.Join(filepath.Dir(rutaLocal), NombreDatosCrudo)
	if err := escribirAtomico(rutaCrudo, datos); err != nil {
		log.Aviso("contador: escribir el crudo traído: %v", err)
		return
	}
	// La fusión: primero el acumulado que ya había, luego
	// el crudo nuevo encima — por fecha manda el más
	// reciente, y los días viejos que el crudo ya no trae
	// se conservan.
	for fecha, kwh := range nuevas {
		fusion[fecha] = kwh
	}
	if err := escribirAtomico(rutaLocal, []byte(textoAcumulado(fusion))); err != nil {
		log.Aviso("contador: escribir el acumulado fundido: %v", err)
		return
	}
	log.Evento("contador", fmt.Sprintf("datos de la corriente traídos de la Legion: %d bytes crudos, %d días en el acumulado", len(datos), len(fusion)))
}

// filasCrudas lee el CSV crudo de SMT (filas entre
// comillas simples: identificador, fecha, revisión,
// lectura inicial, lectura final, kWh del día) y lo
// reduce a fecha AAAA-MM-DD → kWh tal cual viene.
func filasCrudas(datos []byte) map[string]string {
	filas := map[string]string{}
	revisiones := map[string]time.Time{}
	for _, linea := range strings.Split(string(datos), "\n") {
		linea = strings.Trim(strings.TrimSpace(linea), "'")
		if linea == "" {
			continue
		}
		campos := strings.Split(linea, ",")
		// Seis campos, o siete con la coma decimal: más
		// campos es otra fila, no un kWh truncado a entero
		// (igual que el parte, internal/contador).
		if len(campos) != 6 && len(campos) != 7 {
			continue
		}
		fecha, err := time.Parse("01/02/2006", strings.TrimSpace(campos[1]))
		if err != nil {
			continue
		}
		kwh := strings.TrimSpace(campos[5])
		if len(campos) == 7 {
			kwh = kwh + "." + strings.TrimSpace(campos[6])
		}
		if v, err := contador.KwhDecimalLlano(kwh); err != nil || math.IsNaN(v) ||
			math.IsInf(v, 0) || v < 0 || v > contador.TechoKwhDia {
			continue
		}
		// Fila futura fuera, igual que en el parte: el
		// acumulado que come el núcleo no lleva días que
		// aún no ocurren.
		ahora := time.Now()
		hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, time.UTC)
		if fecha.After(hoy) {
			continue
		}
		// Duplicado de fecha: manda la revisión más nueva
		// (REVISION_DATE, campos[2]), no el orden del
		// archivo. Ilegible es revisión cero: nunca pisa
		// una fechada; empate, la última fila.
		revision, _ := time.Parse("01/02/2006 15:04:05", strings.TrimSpace(campos[2]))
		clave := fecha.Format("2006-01-02")
		if anterior, ok := revisiones[clave]; ok && revision.Before(anterior) {
			continue
		}
		revisiones[clave] = revision
		filas[clave] = kwh
	}
	return filas
}

// filasAcumulado lee el acumulado fecha,kwh. Si el
// archivo quedó en crudo por el defecto viejo, lo lee
// como crudo: la fusión se cura sola.
func filasAcumulado(datos []byte) map[string]string {
	primera := strings.TrimSpace(strings.SplitN(string(datos), "\n", 2)[0])
	if primera != "fecha,kwh" {
		return filasCrudas(datos)
	}
	filas := map[string]string{}
	for _, linea := range strings.Split(string(datos), "\n") {
		campos := strings.Split(strings.TrimSpace(linea), ",")
		if len(campos) != 2 {
			continue
		}
		if _, err := time.Parse("2006-01-02", campos[0]); err != nil {
			continue
		}
		if v, err := contador.KwhDecimalLlano(campos[1]); err != nil || math.IsNaN(v) ||
			math.IsInf(v, 0) || v < 0 || v > contador.TechoKwhDia {
			continue
		}
		filas[campos[0]] = campos[1]
	}
	return filas
}

// textoAcumulado escribe el acumulado fecha,kwh ordenado
// por fecha, como lo come el núcleo del contador.
func textoAcumulado(filas map[string]string) string {
	fechas := make([]string, 0, len(filas))
	for fecha := range filas {
		fechas = append(fechas, fecha)
	}
	sort.Strings(fechas)
	var b strings.Builder
	b.WriteString("fecha,kwh\n")
	for _, fecha := range fechas {
		fmt.Fprintf(&b, "%s,%s\n", fecha, filas[fecha])
	}
	return b.String()
}

// escribirAtomico deja el contenido en la ruta por
// temporal y renombre, con los permisos cerrados del
// árbol de extensiones.
func escribirAtomico(ruta string, datos []byte) error {
	return utilidades.EscribirAtomico(ruta, datos, 0o640)
}
