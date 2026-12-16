// El formato de la instantánea: SMART, espacio, estado de servicios
// y registros nuevos, cerrados y con su fecha real. Es el contrato
// entre las manos (Legion) y la mesa de decisiones (MSI): Igor lee
// instantáneas, nunca números sueltos.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"igor/internal/core"
	"igor/internal/tools/services"
	"igor/internal/tools/storage"
)

// opciones de una corrida del recolector.
type opciones struct {
	larga       bool
	urlJellyfin string
	discos      []string      // vacío = descubrir
	desde       time.Duration // ventana de errores del registro
}

// tomarInstantanea recoge todos los sentidos en una foto cerrada.
// Cada sentido que falla deja su hueco declarado en la propia
// instantánea: el recolector no inventa ni se cae por un disco.
func tomarInstantanea(ctx context.Context, op opciones) core.Instantanea {
	maquina, _ := os.Hostname()
	corrida := "corta"
	if op.larga {
		corrida = "larga"
	}
	inst := core.Instantanea{
		Fecha:   time.Now().Format(time.RFC3339),
		Maquina: maquina,
		Corrida: corrida,
	}

	// SMART de cada disco: descubierto o nombrado.
	discos := op.discos
	if len(discos) == 0 {
		discos = storage.DiscosDelSistema()
	}
	for _, disco := range discos {
		d, _ := storage.LeerSMART(ctx, disco, false)
		if d.ErrorDisponible != "" && strings.HasPrefix(disco, "/dev/sd") {
			// El G-DRIVE va tras un puente USB/SATA: se reintenta
			// con -d sat antes de declarar el hueco.
			if d2, err := storage.LeerSMART(ctx, disco, true); err == nil && d2.ErrorDisponible == "" {
				d = d2
			}
		}
		inst.SMART = append(inst.SMART, d)
	}

	// Espacio de los volúmenes reales.
	vols, err := storage.Volumenes()
	inst.Volumenes = vols
	if err != nil {
		// Parcial con hueco nombrado, no lista tirada.
		inst.Notas = append(inst.Notas, "volúmenes sin medir: "+err.Error())
	}

	// Servicios: Jellyfin por su /health y Docker por su lista.
	inst.Servicios = append(inst.Servicios, services.EstadoJellyfin(ctx, op.urlJellyfin))
	if contenedores, err := services.Contenedores(ctx); err == nil {
		inst.Servicios = append(inst.Servicios, estadoDocker(contenedores))
	} else {
		inst.Servicios = append(inst.Servicios, core.Servicio{Nombre: "docker", Estado: "desconocido", Detalle: "docker no responde"})
	}

	// Errores nuevos del diario desde la ventana de la corrida.
	inst.ErroresDelRegistro = erroresDelDiario(ctx, op.desde)
	return inst
}

// topeLineasDiario acota cuántas líneas del diario lleva la
// instantánea: las últimas, y con el recorte declarado.
const topeLineasDiario = 50

// cerrarLineasDiario cierra las líneas leídas del diario: sin
// líneas lo declara, hasta el tope van tal cual y pasando el
// tope quedan las últimas con una nota que declara el recorte
// (bajas familia 9: antes las 50 llegaban como si fueran el
// total de la ventana).
func cerrarLineasDiario(lineas []string) []string {
	if len(lineas) == 0 {
		return []string{"sin errores en la ventana"}
	}
	if len(lineas) <= topeLineasDiario {
		return lineas
	}
	nota := fmt.Sprintf("últimas %d líneas del diario en la ventana; había más (recorte a %d declarado, no es el total)",
		topeLineasDiario, topeLineasDiario)
	return append([]string{nota}, lineas[len(lineas)-topeLineasDiario:]...)
}

// erroresDelDiario lee los errores del journal en la ventana.
// Si journalctl no está, el hueco se declara en una nota. Se
// pide una línea más que el tope: esa centinela es la que
// delata si hubo recorte que declarar, sin leer el diario
// entero de la ventana para contar el total.
func erroresDelDiario(ctx context.Context, desde time.Duration) []string {
	if _, err := exec.LookPath("journalctl"); err != nil {
		return []string{"journalctl no disponible en esta máquina"}
	}
	ventana := "-" + strconv.Itoa(int(desde.Hours())) + "h"
	salida, err := exec.CommandContext(ctx, "journalctl",
		"-p", "err", "--since", ventana, "--no-pager", "-o", "short",
		"-n", strconv.Itoa(topeLineasDiario+1)).Output()
	if err != nil {
		return []string{"sin lectura del diario: " + err.Error()}
	}
	var lineas []string
	for _, l := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		if l != "" && !strings.HasPrefix(l, "-- No entries") {
			lineas = append(lineas, l)
		}
	}
	return cerrarLineasDiario(lineas)
}

// estadoDocker juzga la lista de contenedores sin mentir:
// activo solo si todos están en pie; a medias es degradado
// (1 de 10 no es «activo», medias repasada 2026-12-15);
// ninguno en pie es caido; sin contenedores, desconocido.
func estadoDocker(contenedores []services.Contenedor) core.Servicio {
	enPie := 0
	for _, c := range contenedores {
		if strings.HasPrefix(strings.ToLower(c.Estado), "up") || c.Estado == "running" {
			enPie++
		}
	}
	detalle := strconv.Itoa(enPie) + " de " + strconv.Itoa(len(contenedores)) + " contenedores en pie"
	estado := "desconocido"
	switch {
	case len(contenedores) > 0 && enPie == len(contenedores):
		estado = "activo"
	case enPie > 0:
		estado = "degradado"
	case len(contenedores) > 0:
		estado = "caido"
	}
	return core.Servicio{Nombre: "docker", Estado: estado, Detalle: detalle}
}
