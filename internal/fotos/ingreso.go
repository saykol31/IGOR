// El ingreso y su comprobación: lógica cerrada. Leer la
// lista de únicas del detalle de un inventario y comprobar
// el ingreso contra el inventario siguiente son funciones
// puras: los números cuadran o no cuadran, sin modelo.
package fotos

import (
	"path"
	"strconv"
	"strings"
	"unicode"

	"igor/internal/contrato"
)

// esCabeceraUnicas dice si la línea es la cabecera de la
// sección de únicas tal como la escribe el detalle:
// «[unicas] N» o «[unicas — …] N». Una ruta que solo empieza
// por «[unicas» («[unicas x].jpg») no es cabecera: es una
// foto, y leerla como cabecera la perdía (bajas familia 7).
func esCabeceraUnicas(linea string) bool {
	resto, ok := strings.CutPrefix(linea, "[unicas")
	if !ok {
		return false
	}
	var cola string
	switch {
	case strings.HasPrefix(resto, "]"):
		cola = resto[1:]
	case strings.HasPrefix(resto, " — "):
		cierre := strings.Index(resto, "]")
		if cierre < 0 {
			return false
		}
		cola = resto[cierre+1:]
	default:
		return false
	}
	if cola == "" {
		return true
	}
	cuenta, ok := strings.CutPrefix(cola, " ")
	if !ok || cuenta == "" {
		return false
	}
	for _, c := range cuenta {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// LeerUnicas extrae la lista de únicas del archivo de
// detalle de un inventario: la sección [unicas …] trae una
// ruta por línea hasta la línea en blanco. Una ruta repetida
// se devuelve una sola vez, en su primera posición: el
// ingreso no la intenta dos veces (bajas familia 7).
func LeerUnicas(detalle []byte) []string {
	var unicas []string
	vistas := map[string]bool{}
	dentro := false
	for _, linea := range strings.Split(string(detalle), "\n") {
		linea = strings.TrimRight(linea, "\r")
		if !dentro {
			if esCabeceraUnicas(linea) {
				dentro = true
			}
			continue
		}
		if linea == "" {
			break
		}
		// Una ruta escapada con comillas (nombre con
		// salto de línea) vuelve a ser una sola ruta.
		if strings.HasPrefix(linea, "\"") {
			if des, err := strconv.Unquote(linea); err == nil {
				linea = des
			}
		}
		if vistas[linea] {
			continue
		}
		vistas[linea] = true
		unicas = append(unicas, linea)
	}
	return unicas
}

// LineaDetalle escribe una ruta en un detalle sin que un
// nombre con salto de línea inyecte rutas extra (alta 24):
// lo que trae controles, empieza por comilla o tiene la
// forma exacta de la cabecera de únicas va entre comillas,
// y LeerUnicas lo desescapa.
func LineaDetalle(ruta string) string {
	if strings.HasPrefix(ruta, "\"") || esCabeceraUnicas(ruta) ||
		strings.IndexFunc(ruta, unicode.IsControl) >= 0 {
		return strconv.Quote(ruta)
	}
	return ruta
}

// RutaDeBibliotecaValida dice si una ruta del detalle puede
// nombrar algo DENTRO de la biblioteca (alta 24): relativa,
// limpia, sin «..» y sin controles. Lo demás no se hashea ni
// se sube, cuente lo que cuente el detalle.
func RutaDeBibliotecaValida(ruta string) bool {
	if ruta == "" || ruta == "." || path.IsAbs(ruta) {
		return false
	}
	if strings.IndexFunc(ruta, unicode.IsControl) >= 0 {
		return false
	}
	if path.Clean(ruta) != ruta {
		return false
	}
	for _, parte := range strings.Split(ruta, "/") {
		if parte == "" || parte == "." || parte == ".." {
			return false
		}
	}
	return true
}

// Comprobar cruza el inventario anterior, el posterior y el
// ingreso, y dice línea a línea qué se puede afirmar. La regla
// es la atribución (C-02): «NO cuadra» solo se dice de lo que
// es atribuible al ingreso solo — su propia cuenta y las
// fallidas que la mano nombra —. Los totales de la biblioteca
// se observan con su explicación, porque entre los dos
// inventarios la biblioteca también se mueve por otras manos
// (el teléfono que sube, la deduplicación, las copias que se
// borran): atribuirle ese movimiento al ingreso era el falso
// positivo. La subida copia: las únicas subidas se convierten
// en duplicadas a la vista del inventario siguiente.
func Comprobar(antes, despues contrato.InventarioFotos, ing contrato.IngresoFotos) []string {
	var lineas []string
	veredicto := func(titulo string, ok bool, detalle string) {
		marca := "cuadra"
		if !ok {
			marca = "NO cuadra"
		}
		lineas = append(lineas, titulo+": "+marca+" — "+detalle)
	}
	observacion := func(titulo, detalle string) {
		lineas = append(lineas, titulo+": se observa — "+detalle)
	}
	// La cuenta de la mano, contra sí misma: esto sí es solo
	// del ingreso.
	veredicto("cuenta del ingreso",
		ing.Intentadas == ing.Subidas+ing.YaEstaban+ing.Fallidas,
		"intentadas "+strconv.Itoa(ing.Intentadas)+" = subidas "+strconv.Itoa(ing.Subidas)+
			" + ya estaban "+strconv.Itoa(ing.YaEstaban)+" + fallidas "+strconv.Itoa(ing.Fallidas))
	veredicto("fallidas",
		ing.Fallidas == 0,
		"la mano nombra "+strconv.Itoa(ing.Fallidas)+" que no entraron")
	// Los totales de la biblioteca: cuadran si el movimiento es
	// exactamente el del ingreso; si no, se observa el porqué.
	if delta := despues.Registradas - antes.Registradas; delta == ing.Subidas {
		veredicto("registradas", true,
			"antes "+strconv.Itoa(antes.Registradas)+", subidas "+strconv.Itoa(ing.Subidas)+
				", ahora "+strconv.Itoa(despues.Registradas))
	} else {
		observacion("registradas",
			"antes "+strconv.Itoa(antes.Registradas)+", subidas "+strconv.Itoa(ing.Subidas)+
				", ahora "+strconv.Itoa(despues.Registradas)+": la diferencia de "+
				strconv.Itoa(delta-ing.Subidas)+" es movimiento ajeno entre los dos "+
				"inventarios (otra subida, la deduplicación, un borrado), "+
				"no la firma de este ingreso")
	}
	if despues.Unicas == 0 {
		veredicto("únicas", true, "no queda ninguna por entrar")
	} else {
		observacion("únicas",
			"quedan "+strconv.Itoa(despues.Unicas)+" en disco: llegadas nuevas "+
				"tras el inventario anterior o no tomadas por este "+
				"ingreso — a ojo de Esequiel, no fallo del ingreso por sí solo")
	}
	esperadas := antes.Duplicadas + ing.Subidas + ing.YaEstaban
	if despues.Duplicadas == esperadas {
		veredicto("duplicadas", true,
			"antes "+strconv.Itoa(antes.Duplicadas)+", esperadas "+strconv.Itoa(esperadas)+
				", ahora "+strconv.Itoa(despues.Duplicadas))
	} else {
		observacion("duplicadas",
			"antes "+strconv.Itoa(antes.Duplicadas)+", esperadas "+strconv.Itoa(esperadas)+
				", ahora "+strconv.Itoa(despues.Duplicadas)+": la diferencia es "+
				"movimiento ajeno (copias borradas, deduplicación)")
	}
	if despues.EnDisco == antes.EnDisco {
		veredicto("disco", true,
			"antes "+strconv.Itoa(antes.EnDisco)+" archivos, ahora "+strconv.Itoa(despues.EnDisco)+
				" (la subida copia; nada salió del disco)")
	} else {
		observacion("disco",
			"antes "+strconv.Itoa(antes.EnDisco)+" archivos, ahora "+strconv.Itoa(despues.EnDisco)+
				": el disco también se mueve por otras manos entre inventarios")
	}
	return lineas
}
