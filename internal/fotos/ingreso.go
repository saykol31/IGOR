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
// ingreso, y dice línea a línea si las cuentas cuadran. La
// subida copia: el disco no pierde archivos, las únicas se
// convierten en duplicadas a la vista del inventario, y las
// registradas crecen exactamente en las subidas.
func Comprobar(antes, despues contrato.InventarioFotos, ing contrato.IngresoFotos) []string {
	var lineas []string
	veredicto := func(titulo string, ok bool, detalle string) {
		marca := "cuadra"
		if !ok {
			marca = "NO cuadra"
		}
		lineas = append(lineas, titulo+": "+marca+" — "+detalle)
	}
	veredicto("registradas",
		despues.Registradas == antes.Registradas+ing.Subidas,
		"antes "+itoa(antes.Registradas)+", subidas "+itoa(ing.Subidas)+
			", ahora "+itoa(despues.Registradas))
	veredicto("únicas",
		despues.Unicas == 0,
		"quedan "+itoa(despues.Unicas)+" por entrar")
	esperadas := antes.Duplicadas + ing.Subidas + ing.YaEstaban
	veredicto("duplicadas",
		despues.Duplicadas == esperadas,
		"antes "+itoa(antes.Duplicadas)+", esperadas "+itoa(esperadas)+
			", ahora "+itoa(despues.Duplicadas))
	veredicto("disco intacto",
		despues.EnDisco == antes.EnDisco,
		"antes "+itoa(antes.EnDisco)+" archivos, ahora "+itoa(despues.EnDisco)+
			" (la subida copia; nada salió del disco)")
	return lineas
}

func itoa(n int) string { return strconv.Itoa(n) }
