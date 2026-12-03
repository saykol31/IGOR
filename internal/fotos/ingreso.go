// El ingreso y su comprobación: lógica cerrada. Leer la
// lista de únicas del detalle de un inventario y comprobar
// el ingreso contra el inventario siguiente son funciones
// puras: los números cuadran o no cuadran, sin modelo.
package fotos

import (
	"strconv"
	"strings"

	"igor/internal/contrato"
)

// LeerUnicas extrae la lista de únicas del archivo de
// detalle de un inventario: la sección [unicas …] trae una
// ruta por línea hasta la línea en blanco.
func LeerUnicas(detalle []byte) []string {
	var unicas []string
	dentro := false
	for _, linea := range strings.Split(string(detalle), "\n") {
		linea = strings.TrimRight(linea, "\r")
		if strings.HasPrefix(linea, "[unicas") {
			dentro = true
			continue
		}
		if dentro {
			if linea == "" {
				break
			}
			unicas = append(unicas, linea)
		}
	}
	return unicas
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
		"intentadas "+itoa(ing.Intentadas)+" = subidas "+itoa(ing.Subidas)+
			" + ya estaban "+itoa(ing.YaEstaban)+" + fallidas "+itoa(ing.Fallidas))
	veredicto("fallidas",
		ing.Fallidas == 0,
		"la mano nombra "+itoa(ing.Fallidas)+" que no entraron")
	// Los totales de la biblioteca: cuadran si el movimiento es
	// exactamente el del ingreso; si no, se observa el porqué.
	if delta := despues.Registradas - antes.Registradas; delta == ing.Subidas {
		veredicto("registradas", true,
			"antes "+itoa(antes.Registradas)+", subidas "+itoa(ing.Subidas)+
				", ahora "+itoa(despues.Registradas))
	} else {
		observacion("registradas",
			"antes "+itoa(antes.Registradas)+", subidas "+itoa(ing.Subidas)+
				", ahora "+itoa(despues.Registradas)+": la diferencia de "+
				itoa(delta-ing.Subidas)+" es movimiento ajeno entre los dos "+
				"inventarios (otra subida, la deduplicación, un borrado), "+
				"no la firma de este ingreso")
	}
	if despues.Unicas == 0 {
		veredicto("únicas", true, "no queda ninguna por entrar")
	} else {
		observacion("únicas",
			"quedan "+itoa(despues.Unicas)+" en disco: llegadas nuevas "+
				"tras el inventario anterior o no tomadas por este "+
				"ingreso — a ojo de Esequiel, no fallo del ingreso por sí solo")
	}
	esperadas := antes.Duplicadas + ing.Subidas + ing.YaEstaban
	if despues.Duplicadas == esperadas {
		veredicto("duplicadas", true,
			"antes "+itoa(antes.Duplicadas)+", esperadas "+itoa(esperadas)+
				", ahora "+itoa(despues.Duplicadas))
	} else {
		observacion("duplicadas",
			"antes "+itoa(antes.Duplicadas)+", esperadas "+itoa(esperadas)+
				", ahora "+itoa(despues.Duplicadas)+": la diferencia es "+
				"movimiento ajeno (copias borradas, deduplicación)")
	}
	if despues.EnDisco == antes.EnDisco {
		veredicto("disco", true,
			"antes "+itoa(antes.EnDisco)+" archivos, ahora "+itoa(despues.EnDisco)+
				" (la subida copia; nada salió del disco)")
	} else {
		observacion("disco",
			"antes "+itoa(antes.EnDisco)+" archivos, ahora "+itoa(despues.EnDisco)+
				": el disco también se mueve por otras manos entre inventarios")
	}
	return lineas
}

func itoa(n int) string { return strconv.Itoa(n) }
