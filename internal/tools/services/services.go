// Herramientas de servicios.
package services

import (
	"context"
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
				return tools.Resultado{Texto: "Docker sin contenedores o no disponible.", Datos: contenedores}, nil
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
	if unidad == "" {
		return "desconocido"
	}
	ctx2, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	salida, err := exec.CommandContext(ctx2, "systemctl", "is-active", unidad).Output()
	estado := strings.TrimSpace(string(salida))
	if err != nil && estado == "" {
		return "desconocido"
	}
	if estado == "active" {
		return "activo"
	}
	return estado
}
