// El formato de la instantánea: SMART, espacio, estado de servicios
// y registros nuevos, cerrados y con su fecha real. Es el contrato
// entre las manos (Legion) y la mesa de decisiones (MSI): Igor lee
// instantáneas, nunca números sueltos.
package main

import (
	"context"
	"os"
	"os/exec"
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
	if vols, err := storage.Volumenes(); err == nil {
		inst.Volumenes = vols
	} else {
		inst.Notas = append(inst.Notas, "volúmenes no legibles: "+err.Error())
	}

	// Servicios: Jellyfin por su /health y Docker por su lista.
	inst.Servicios = append(inst.Servicios, services.EstadoJellyfin(ctx, op.urlJellyfin))
	if contenedores, err := services.Contenedores(ctx); err == nil {
		detalle := ""
		enPie := 0
		for _, c := range contenedores {
			if strings.HasPrefix(strings.ToLower(c.Estado), "up") || c.Estado == "running" {
				enPie++
			}
		}
		detalle = itoa(enPie) + " de " + itoa(len(contenedores)) + " contenedores en pie"
		estado := "activo"
		if len(contenedores) > 0 && enPie == 0 {
			estado = "caido"
		}
		inst.Servicios = append(inst.Servicios, core.Servicio{Nombre: "docker", Estado: estado, Detalle: detalle})
	} else {
		inst.Servicios = append(inst.Servicios, core.Servicio{Nombre: "docker", Estado: "desconocido", Detalle: "docker no responde"})
	}

	// Errores nuevos del diario desde la ventana de la corrida.
	inst.ErroresDelRegistro = erroresDelDiario(ctx, op.desde)
	return inst
}

// erroresDelDiario lee los errores del journal en la ventana.
// Si journalctl no está, el hueco se declara en una nota.
func erroresDelDiario(ctx context.Context, desde time.Duration) []string {
	if _, err := exec.LookPath("journalctl"); err != nil {
		return []string{"journalctl no disponible en esta máquina"}
	}
	ventana := "-" + itoa(int(desde.Hours())) + "h"
	salida, err := exec.CommandContext(ctx, "journalctl",
		"-p", "err", "--since", ventana, "--no-pager", "-o", "short", "-n", "50").Output()
	if err != nil {
		return []string{"sin lectura del diario: " + err.Error()}
	}
	var lineas []string
	for _, l := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		if l != "" && !strings.HasPrefix(l, "-- No entries") {
			lineas = append(lineas, l)
		}
	}
	if len(lineas) == 0 {
		return []string{"sin errores en la ventana"}
	}
	return lineas
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	return string(d)
}
