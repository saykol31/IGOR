// Herramientas de almacenamiento.
package storage

import (
	"context"
	"fmt"
	"strings"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// Registrar añade las herramientas de discos: espacio, lista de
// volúmenes y salud SMART. Todas de lectura.
func Registrar(r *tools.Registro) {
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "discos.espacio",
		DescripcionH: "Espacio total, libre y usado de una ruta montada (argumento: ruta).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "ruta", Tipo: tools.ArgTexto}},
		Funcion: func(_ context.Context, args tools.Argumentos) (tools.Resultado, error) {
			v, err := Espacio(args.Texto("ruta"))
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: TextoVolumen(v), Datos: v}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "discos.lista",
		DescripcionH: "Volúmenes reales montados en esta máquina, con su espacio.",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(_ context.Context, _ tools.Argumentos) (tools.Resultado, error) {
			vols, err := Volumenes()
			if err != nil {
				return tools.Resultado{}, err
			}
			var lineas []string
			for _, v := range vols {
				lineas = append(lineas, TextoVolumen(v))
			}
			if len(lineas) == 0 {
				lineas = append(lineas, "Sin volúmenes legibles.")
			}
			return tools.Resultado{Texto: strings.Join(lineas, "\n"), Datos: vols}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "discos.smart",
		DescripcionH: "Salud SMART de un disco (argumentos: disco, p. ej. /dev/sda; sat: true si va tras puente USB/SATA).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH: []tools.ArgumentoSpec{
			{Nombre: "disco", Tipo: tools.ArgTexto},
			{Nombre: "sat", Tipo: tools.ArgLogico, Opcional: true},
		},
		Funcion: func(ctx context.Context, args tools.Argumentos) (tools.Resultado, error) {
			d, err := LeerSMART(ctx, args.Texto("disco"), args.Logico("sat"))
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: TextoSMART(d), Datos: d}, nil
		},
	})
}

// TextoVolumen resume un volumen en una línea de informe.
func TextoVolumen(v contrato.Volumen) string {
	return fmt.Sprintf("%s: %d%% usado, %.1f GiB libres de %.1f GiB",
		v.Ruta, v.UsadoPct,
		float64(v.LibreBytes)/(1024*1024*1024),
		float64(v.TotalBytes)/(1024*1024*1024))
}

// TextoSMART resume la salud de un disco en una línea de informe.
func TextoSMART(d contrato.DatosSMART) string {
	if d.ErrorDisponible != "" {
		return fmt.Sprintf("SMART de %s no disponible: %s", d.Dispositivo, d.ErrorDisponible)
	}
	return fmt.Sprintf("SMART %s: %s, %d °C, %d h, reasignados %d, pendientes %d",
		d.Dispositivo, d.Salud, d.TemperaturaC, d.HorasEncendido,
		d.SectoresReasignados, d.SectoresPendientes)
}
