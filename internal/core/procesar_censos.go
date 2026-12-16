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
	"sort"
	"strings"

	"igor/internal/monitor"
	"igor/internal/tools/remote"
)

// ProcesarCenso fija el parte vigente de la red: el
// resumen del censo MÁS NUEVO que el brazo haya traído,
// tal cual, como estado «censo». Es la cirugía del
// reloj para la red (2026-12-05, tras las de fotos y
// multimedia): hasta aquí, la presencia en la red solo
// vivía como resúmenes sueltos en el índice, y el
// cerebro respondía rumiando el que el índice le
// devolviera — llegó a hablar del barrido del mediodía
// a las nueve de la noche, y a concluir «no hay
// inactivos» de un censo que solo lista a los que
// respondieron. Con el parte fijado, la pregunta de
// presencia se responde del censo vigente, por la
// médula, y el parte se refresca en cada lectura.
func (c *Coordinador) ProcesarCenso(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	nombres, err := c.brazo.ListarCensos(ctx)
	if err != nil {
		return 0, err
	}
	if len(nombres) == 0 {
		return 0, nil
	}
	// El más nuevo manda, no el último de la lista tal
	// como el brazo la devolvió (medias repasada).
	sort.Strings(nombres)
	nuevo := nombres[len(nombres)-1]
	censo, err := c.brazo.LeerCenso(ctx, nuevo)
	if err != nil {
		return 0, err
	}
	if err := c.memoria.FijarEstado(ctx, "censo", remote.ResumenCenso(censo)); err != nil {
		c.log.Error("coordinador: fijar el parte del censo %s: %v", nuevo, err)
		return 0, err
	}
	return 1, nil
}

// estadoDeCenso sirve el parte vigente de la red
// refrescándolo primero: el ciclo corre en cada
// lectura, como el de fotos y el de multimedia tras
// sus cirugías. Si el refresco falla, el error queda
// en la bitácora y se sirve el parte guardado.
func (c *Coordinador) estadoDeCenso(ctx context.Context) (string, error) {
	if _, err := c.ProcesarCenso(ctx); err != nil {
		c.log.Aviso("coordinador: refrescar el parte del censo: %v", err)
	}
	return c.memoria.Estado(ctx, "censo")
}

// preguntaDeCenso dice si el texto pregunta por la
// PRESENCIA en la red — quién respondió, quién está
// conectado, qué equipos hay — y no por el estado de
// un servicio: nombrar la red o el censo con una
// palabra de presencia es esta ruta; sin nombrar la
// red, solo «dispositivos» con palabra de presencia
// («¿cuántos dispositivos hay conectados?»).
func preguntaDeCenso(minusculas string) bool {
	presencia := []string{"inactiv", "activ", "conectad", "apagad",
		"en línea", "en linea", "presentes", "respondieron", "barrido"}
	// «red» solo entera (o su plural): «credencial» y
	// «pared» la llevan dentro y no nombran la red
	// (bajas familia 2, 2026-12-15).
	if contienePalabra(minusculas, "red", "redes", "censo", "censos") {
		for _, p := range presencia {
			if strings.Contains(minusculas, p) {
				return true
			}
		}
		for _, p := range []string{"dispositiv", "equipo", "hay en"} {
			if strings.Contains(minusculas, p) {
				return true
			}
		}
		return false
	}
	if strings.Contains(minusculas, "dispositivos") {
		for _, p := range presencia {
			if strings.Contains(minusculas, p) {
				return true
			}
		}
	}
	return false
}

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
	sort.Strings(nombres)
	procesados := 0
	for _, nombre := range nombres {
		// Dedup C-01 (rebanada 3 medias): lo ya procesado
		// no se reavisa; la marca va tras avisar. Si no se
		// puede saber si ya se procesó, no se reavisa a
		// ciegas: se declara y se salta.
		ya, err := c.memoria.YaProcesado(ctx, "censo", nombre)
		if err != nil {
			c.log.Aviso("coordinador: no sé si el censo %s ya se procesó: %v", nombre, err)
			continue
		}
		if ya {
			continue
		}
		censo, err := c.brazo.LeerCenso(ctx, nombre)
		if err != nil {
			c.log.Aviso("coordinador: censo %s ilegible: %v", nombre, err)
			continue
		}
		resumen := remote.ResumenCenso(censo)
		if err := c.memoria.Aprender(ctx, "red", resumen, "censo"); err != nil {
			// Sin aprender no hay marca: marcar procesado
			// lo que no aterrizó lo perdía para siempre.
			c.log.Error("coordinador: aprender el censo %s: %v; no se marca procesado", nombre, err)
			continue
		}
		c.avisar(monitor.Alerta{
			Nivel:  monitor.NivelInfo,
			Titulo: "Censo de red listo",
			Detalle: fmt.Sprintf("%d dispositivos respondieron en %s",
				censo.Total, censo.Red),
		})
		c.log.Evento("censo", "procesado el del "+censo.Fecha)
		if err := c.memoria.MarcarProcesado(ctx, "censo", nombre); err != nil {
			c.log.Error("coordinador: marcar procesado el censo %s: %v", nombre, err)
		}
		procesados++
	}
	return procesados, nil
}
