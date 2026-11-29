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
	Cerebro   string              `json:"cerebro"` // extremo que responde, o ""
	Servicios []contrato.Servicio `json:"servicios"`
}

// ChequeoSalud es la función que el monitor usa para saber si la
// casa respira; el coordinador la provee con sus piezas reales.
type ChequeoSalud func(ctx context.Context) SaludCasa

// ChequeoJellyfin adapta la herramienta de Jellyfin a un Servicio.
func ChequeoJellyfin(ctx context.Context, url string) contrato.Servicio {
	return services.EstadoJellyfin(ctx, url)
}
