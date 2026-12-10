// Salud de los servicios vigilados.
package monitor

import (
	"context"

	"igor/internal/contrato"
	"igor/internal/tools/services"
)

// SaludCasa toma el pulso rápido de la casa desde esta máquina:
// la base de la memoria, el cerebro y Jellyfin.
type SaludCasa struct {
	MemoriaOK bool                `json:"memoria_ok"`
	Cerebro   string              `json:"cerebro"`   // extremo que responde, o ""
	Primitivo string              `json:"primitivo"` // "presente" o "ausente": la propiocepción del primitivo (rebanada 4)
	Servicios []contrato.Servicio `json:"servicios"`
}

// ChequeoSalud es la función que el monitor usa para saber si la
// casa respira; el coordinador la provee con sus piezas reales.
type ChequeoSalud func(ctx context.Context) SaludCasa

// ChequeoJellyfin adapta la herramienta de Jellyfin a un Servicio.
func ChequeoJellyfin(ctx context.Context, url string) contrato.Servicio {
	return services.EstadoJellyfin(ctx, url)
}

// VeredictoJellyfin cruza las dos vías que miran a Jellyfin —
// la sonda HTTP desde esta máquina y el contenedor en la Legion
// por el brazo — y deja un solo estado, el verificado (el
// patrón de C-02: cuadra, no cuadra, no verificable). Una sonda
// caída con el contenedor corriendo no es un servicio caído:
// es una sonda que no llegó, y se dice así — la falsa alarma
// del 2026-12-03 nació de avisar la sonda sin cruzarla.
func VeredictoJellyfin(sonda contrato.Servicio, contenedor *contrato.Servicio) contrato.Servicio {
	if sonda.Estado != "caido" {
		return sonda
	}
	v := contrato.Servicio{Nombre: "jellyfin", Estado: "desconocido"}
	switch {
	case contenedor == nil:
		v.Detalle = "la sonda no responde y el brazo no alcanzó a verificar el contenedor"
	case contenedor.Estado == "activo":
		v.Detalle = "la sonda HTTP no responde, pero el contenedor corre en la Legion"
	case contenedor.Estado == "caido":
		v.Estado = "caido"
		v.Detalle = "verificado por dos vías: no responde y " + contenedor.Detalle
	default:
		v.Detalle = "la sonda no responde y el contenedor no se pudo verificar: " + contenedor.Detalle
	}
	return v
}
