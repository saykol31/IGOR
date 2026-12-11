package remote

import (
	"context"
	"fmt"
	"strings"
)

// La mano de las actualizaciones (fallo del 2026-12-11):
// el conteo de la sonda de servicios leía las listas
// viejas de apt y decía 5 cuando eran 22. Esta mano
// refresca los índices — apt update, solo contar — y
// cuenta los paquetes actualizables de la Legion.
// Nunca upgrade: aplicar es orden de Esequiel.

// SondaActualizaciones refresca los índices y lista los
// paquetes actualizables, uno por línea PKG|nombre.
const SondaActualizaciones = `apt-get update -qq >/dev/null 2>&1; ` +
	`apt list --upgradable 2>/dev/null | grep upgradable | cut -d/ -f1 | sed 's/^/PKG|/'`

// interpretarActualizaciones lee las líneas PKG|nombre.
func interpretarActualizaciones(salida string) []string {
	var lista []string
	for _, linea := range strings.Split(salida, "\n") {
		partes := strings.Split(strings.TrimSpace(linea), "|")
		if len(partes) != 2 || partes[0] != "PKG" || partes[1] == "" {
			continue
		}
		lista = append(lista, partes[1])
	}
	return lista
}

// ContarActualizaciones corre la sonda por el brazo y
// devuelve los nombres de los paquetes actualizables.
// Cero es una respuesta válida; sin brazo o sin sonda,
// error con nombre: el hueco se dice, no se rellena.
func (b *Brazo) ContarActualizaciones(ctx context.Context) ([]string, error) {
	salida, err := b.ejecutar(ctx, SondaActualizaciones)
	if err != nil {
		return nil, fmt.Errorf("la mano de actualizaciones no pudo contar en la Legion: %w", err)
	}
	return interpretarActualizaciones(salida), nil
}
