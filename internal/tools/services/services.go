// Herramientas de servicios.
package services

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"igor/internal/tools"
)

// Registrar añade las herramientas de servicios: Jellyfin, Docker
// y unidades de systemd. Todas de lectura.
func Registrar(r *tools.Registro, urlJellyfin string) {
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "servicios.jellyfin",
		DescripcionH: "Estado de Jellyfin en la dirección configurada.",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(ctx context.Context, _ tools.Argumentos) (tools.Resultado, error) {
			e := EstadoJellyfin(ctx, urlJellyfin)
			texto := "Jellyfin: " + e.Estado
			if e.Detalle != "" {
				texto += " (" + e.Detalle + ")"
			}
			return tools.Resultado{Texto: texto, Datos: e}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "servicios.docker",
		DescripcionH: "Contenedores Docker de esta máquina y su estado.",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(ctx context.Context, _ tools.Argumentos) (tools.Resultado, error) {
			contenedores, err := Contenedores(ctx)
			if err != nil {
				// Un sentido que falta se declara, no tumba el
				// informe: si Docker no está, la respuesta es eso.
				if _, lookErr := exec.LookPath("docker"); lookErr != nil {
					return tools.Resultado{Texto: "Docker no está instalado en esta máquina.", Datos: []Contenedor{}}, nil
				}
				return tools.Resultado{}, err
			}
			if len(contenedores) == 0 {
				return tools.Resultado{Texto: "Docker sin contenedores.", Datos: contenedores}, nil
			}
			var lineas []string
			for _, c := range contenedores {
				lineas = append(lineas, fmt.Sprintf("%s: %s", c.Nombre, c.Estado))
			}
			return tools.Resultado{Texto: strings.Join(lineas, "\n"), Datos: contenedores}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "servicios.unidad",
		DescripcionH: "Estado de una unidad de systemd (argumento: unidad).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "unidad", Tipo: tools.ArgTexto}},
		Funcion: func(ctx context.Context, args tools.Argumentos) (tools.Resultado, error) {
			estado := EstadoUnidad(ctx, args.Texto("unidad"))
			return tools.Resultado{
				Texto: fmt.Sprintf("Unidad %s: %s", args.Texto("unidad"), estado),
				Datos: map[string]any{"unidad": args.Texto("unidad"), "estado": estado},
			}, nil
		},
	})
}

// EstadoUnidad pregunta a systemd si una unidad está activa.
func EstadoUnidad(ctx context.Context, unidad string) string {
	if !validarUnidad(unidad) {
		return "desconocido"
	}
	ctx2, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	salida, err := exec.CommandContext(ctx2, "systemctl", "is-active", "--", unidad).Output()
	codigo := 0
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			codigo = ee.ExitCode()
		} else if len(salida) == 0 {
			return "desconocido"
		}
	}
	return interpretarEstadoUnidad(string(salida), codigo)
}

// interpretarEstadoUnidad traduce la salida de is-active. La
// unidad inexistente también imprime «inactive», pero sale con
// código 4 (la inactiva de verdad, con 3): sin mirar el código
// una unidad que no existe se disfrazaba de inactiva (bajas
// familia 6). Lo no reconocido se declara desconocido, no se
// reenvía crudo.
func interpretarEstadoUnidad(salida string, codigo int) string {
	if codigo == 4 {
		return "no existe"
	}
	switch strings.TrimSpace(salida) {
	case "active":
		return "activo"
	case "inactive":
		return "inactivo"
	case "failed":
		return "fallido"
	case "activating":
		return "activando"
	case "deactivating":
		return "desactivando"
	case "reloading":
		return "recargando"
	case "maintenance":
		return "mantenimiento"
	default:
		return "desconocido"
	}
}

// validarUnidad: nombre systemd simple, jamás opción. Los
// nombres escapados (dev-disk-by\x2duuid-….device) son unidades
// reales y se aceptan en su forma \xHH; otra barra, no.
func validarUnidad(u string) bool {
	if u == "" || len(u) > 256 || strings.HasPrefix(u, "-") || strings.Contains(u, "..") {
		return false
	}
	esHex := func(c byte) bool {
		return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
	}
	for i := 0; i < len(u); i++ {
		c := u[i]
		if c == '\\' {
			if i+3 >= len(u) || u[i+1] != 'x' || !esHex(u[i+2]) || !esHex(u[i+3]) {
				return false
			}
			i += 3
			continue
		}
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_.@:-", rune(c))) {
			return false
		}
	}
	return true
}
