// Procesar los censos de red: el informe de la mano que
// mira la LAN entra en la memoria y en el difusor, como
// el de las fotos. Hasta que esta pieza existió, Igor no
// veía la red interna: le preguntaban cuántos
// dispositivos había conectados y el modelo rellenaba
// con lo que tuviera a mano. Con el censo procesado, la
// respuesta sale de la mano, no del modelo.
package core

import (
	"context"
	"fmt"

	"igor/internal/monitor"
	"igor/internal/tools/remote"
)

// ProcesarCensos recoge los censos de red del brazo y
// deja su informe en la memoria y en el difusor.
func (c *Coordinador) ProcesarCensos(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	nombres, err := c.brazo.ListarCensos(ctx)
	if err != nil {
		return 0, err
	}
	procesados := 0
	for _, nombre := range nombres {
		censo, err := c.brazo.LeerCenso(ctx, nombre)
		if err != nil {
			c.log.Aviso("coordinador: censo %s ilegible: %v", nombre, err)
			continue
		}
		resumen := remote.ResumenCenso(censo)
		_ = c.memoria.Aprender(ctx, "red", resumen, "censo")
		if c.avisador != nil {
			c.avisador.Avisar(monitor.Alerta{
				Nivel:  monitor.NivelInfo,
				Titulo: "Censo de red listo",
				Detalle: fmt.Sprintf("%d dispositivos respondieron en %s",
					censo.Total, censo.Red),
			})
		}
		c.log.Evento("censo", "procesado el del "+censo.Fecha)
		procesados++
	}
	return procesados, nil
}
