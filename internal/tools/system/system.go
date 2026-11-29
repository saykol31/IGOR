// Herramientas del sistema.
package system

import "igor/internal/tools"

// Registrar añade al registro las herramientas de esta máquina:
// CPU, memoria, tiempo encendido y temperatura. Todas de lectura.
func Registrar(r *tools.Registro) {
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "sistema.cpu",
		DescripcionH: "Uso de CPU de esta máquina, en porcentaje.",
		PermisoH:     tools.PermisoLectura,
		Funcion:      herramientaCPU,
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "sistema.ram",
		DescripcionH: "Uso de memoria RAM de esta máquina.",
		PermisoH:     tools.PermisoLectura,
		Funcion:      herramientaRAM,
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "sistema.uptime",
		DescripcionH: "Tiempo encendido y carga media de esta máquina.",
		PermisoH:     tools.PermisoLectura,
		Funcion:      herramientaUptime,
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "sistema.temperatura",
		DescripcionH: "Temperaturas de las zonas térmicas de esta máquina.",
		PermisoH:     tools.PermisoLectura,
		Funcion:      herramientaTemperatura,
	})
}
