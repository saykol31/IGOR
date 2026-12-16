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

// patronAptActualizable deja solo las líneas de paquete de
// `apt list --upgradable` por su estructura nombre/suite:
// la cabecera («Listing...»/«Listando...») y el corchete
// («[upgradable from: …]»/«[actualizable desde: …]») se
// localizan con el idioma y contar por ellos daba cero en
// español, sin fallo; la estructura no se localiza.
const patronAptActualizable = `^[^/[:space:]]+/`

// sondaAptServicios es el tramo de apt de la sonda de
// servicios: APT|pendientes|seguridad contados por la
// misma estructura. La seguridad se lee en el origen (la
// suite, tras la barra): «-security» ahí no se localiza y
// no se confunde con un nombre de paquete.
const sondaAptServicios = `a=$(apt list --upgradable 2>/dev/null) && echo "APT|$(printf '%s\n' "$a" | grep -Ec '` + patronAptActualizable + `')|$(printf '%s\n' "$a" | grep -E '` + patronAptActualizable + `' | cut -d/ -f2- | cut -d' ' -f1 | grep -c -- '-security')"`

// SondaActualizaciones refresca los índices y lista los
// paquetes actualizables, uno por línea PKG|nombre.
const SondaActualizaciones = `apt-get update -qq >/dev/null 2>&1 || echo 'APT_FALLO|apt-get update falló'; ` +
	`a=$(apt list --upgradable 2>/dev/null) || echo 'APT_FALLO|apt list falló'; ` +
	`printf '%s\n' "$a" | grep -E '` + patronAptActualizable + `' | cut -d/ -f1 | sed 's/^/PKG|/'`

// interpretarActualizaciones lee las líneas PKG|nombre.
func interpretarActualizaciones(salida string) ([]string, error) {
	var lista []string
	for _, linea := range strings.Split(salida, "\n") {
		partes := strings.Split(strings.TrimSpace(linea), "|")
		if len(partes) == 2 && partes[0] == "APT_FALLO" {
			return nil, fmt.Errorf("%s: no sé cuántas hay, no digo cero", partes[1])
		}
		if len(partes) != 2 || partes[0] != "PKG" || partes[1] == "" {
			continue
		}
		lista = append(lista, partes[1])
	}
	return lista, nil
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
	return interpretarActualizaciones(salida)
}
