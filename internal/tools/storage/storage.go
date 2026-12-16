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
			var lineas []string
			for _, v := range vols {
				lineas = append(lineas, TextoVolumen(v))
			}
			if err != nil {
				// Parcial declarado: lo medido se dice y el
				// hueco se nombra, no se tira todo.
				lineas = append(lineas, "Sin medir: "+err.Error())
			}
			if len(lineas) == 0 {
				lineas = append(lineas, "Sin volúmenes legibles.")
			}
			return tools.Resultado{Texto: strings.Join(lineas, "\n"), Datos: vols}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "discos.smart",
		DescripcionH: "Salud SMART de un disco (argumentos: disco, p. ej. /dev/sda; sat: true si va tras puente USB/SATA, con reintento sntasmedia para puentes ASMedia como el del T7).",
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
	// El desgaste solo se dice si se midió: sin bloque NVMe no
	// hay número que inventar (repasada 2026-12-15).
	// Solo se dice lo medido: el hueco no se imprime como 0.
	var partes []string
	if d.TemperaturaC != nil {
		partes = append(partes, fmt.Sprintf("%d °C", *d.TemperaturaC))
	}
	if d.HorasEncendido != nil {
		partes = append(partes, fmt.Sprintf("%d h", *d.HorasEncendido))
	}
	if d.SectoresReasignados != nil {
		partes = append(partes, fmt.Sprintf("reasignados %d", *d.SectoresReasignados))
	}
	if d.SectoresPendientes != nil {
		partes = append(partes, fmt.Sprintf("pendientes %d", *d.SectoresPendientes))
	}
	if d.DesgastePct != nil {
		partes = append(partes, fmt.Sprintf("desgaste %d%%", *d.DesgastePct))
	}
	if d.RepuestosPct != nil {
		partes = append(partes, fmt.Sprintf("repuestos %d%%", *d.RepuestosPct))
	}
	detalle := ""
	if len(partes) > 0 {
		detalle = ", " + strings.Join(partes, ", ")
	}
	if d.ErrorDisponible != "" {
		return fmt.Sprintf("SMART de %s no disponible: %s%s", d.Dispositivo, d.ErrorDisponible, detalle)
	}
	return fmt.Sprintf("SMART %s: %s%s", d.Dispositivo, d.Salud, detalle)
}
