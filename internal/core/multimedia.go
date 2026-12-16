// El parte vigente del multimedia de Jellyfin: el
// espejo del de fotos, sobre el catálogo que la mano
// ejecutora va a trabajar. El recolector lo inventaría
// por la API de Jellyfin; Igor lo procesa, lo fija como
// estado y lo dice por la médula — cirugía del reloj
// del 2026-12-05: un dato fijado no se expresa, se dice.
package core

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"igor/internal/contrato"
	"igor/internal/monitor"
	"igor/internal/tools/remote"
)

// textoParteMultimedia compone el parte vigente del
// multimedia desde un inventario: el único texto que
// responde por el catálogo hasta que otro inventario lo
// pise. Lleva las palabras de sus preguntas — jellyfin,
// multimedia, películas, series, episodios, bibliotecas
// — y su fecha.
func textoParteMultimedia(inv contrato.InventarioMultimedia) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Multimedia en Jellyfin — parte vigente del inventario del %s: %d películas, %d series con %d episodios, %d canciones y %d otros vídeos.",
		inv.Fecha, inv.Peliculas, inv.Series, inv.Episodios, inv.Canciones, inv.Videos))
	if len(inv.Bibliotecas) > 0 {
		sb.WriteString(" Bibliotecas:")
		for _, bib := range inv.Bibliotecas {
			sb.WriteString(fmt.Sprintf(" «%s» (%s): %d elementos;", bib.Nombre, bib.Tipo, bib.Elementos))
		}
	}
	return sb.String()
}

// preguntaDeMultimedia dice si el texto pregunta por el
// CONTENIDO de Jellyfin — su catálogo — y no por el
// estado del servicio: nombrar Jellyfin o el multimedia
// y pedir contenido (películas, series, episodios,
// bibliotecas, el catálogo) es esta ruta; «¿está
// jellyfin arriba?» es del servicio y va por la suya.
func preguntaDeMultimedia(minusculas string) bool {
	if !strings.Contains(minusculas, "jellyfin") && !strings.Contains(minusculas, "multimedia") {
		return false
	}
	for _, palabra := range []string{"película", "pelicula", "series", "serie", "episodio",
		"canción", "cancion", "música", "musica", "biblioteca", "catálogo", "catalogo",
		"contenido", "qué hay", "que hay", "cuántas", "cuantas", "cuántos", "cuantos"} {
		if strings.Contains(minusculas, palabra) {
			return true
		}
	}
	return false
}

// ProcesarMultimedia recoge los inventarios del
// multimedia del brazo y deja su informe en la memoria
// y en el difusor, como el de fotos. El parte se
// refresca con CADA inventario leído — la lección de
// la cirugía de fotos: fijarlo solo al presentar
// convertía un fallo transitorio en daño permanente —
// y su error se dice en la bitácora, nunca tragado.
func (c *Coordinador) ProcesarMultimedia(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	nombres, err := c.brazo.ListarMultimedia(ctx)
	if err != nil {
		return 0, err
	}
	sort.Strings(nombres)
	procesados := 0
	for _, nombre := range nombres {
		inv, err := c.brazo.LeerMultimedia(ctx, nombre)
		if err != nil {
			c.log.Aviso("coordinador: inventario multimedia %s ilegible: %v", nombre, err)
			continue
		}
		fijado := true
		if err := c.memoria.FijarEstado(ctx, "multimedia", textoParteMultimedia(inv)); err != nil {
			c.log.Error("coordinador: fijar el parte multimedia del inventario %s: %v", nombre, err)
			fijado = false
		}
		ya, errYa := c.memoria.YaProcesado(ctx, "multimedia", nombre)
		if errYa != nil {
			c.log.Aviso("coordinador: no sé si el multimedia %s ya se procesó: %v", nombre, errYa)
		}
		if errYa == nil && !ya {
			aprendido := true
			if err := c.memoria.Aprender(ctx, "multimedia", remote.ResumenMultimedia(inv), "multimedia"); err != nil {
				c.log.Error("coordinador: aprender el inventario multimedia %s: %v", nombre, err)
				aprendido = false
			}
			c.avisar(monitor.Alerta{
				Nivel:  monitor.NivelInfo,
				Titulo: "Multimedia de Jellyfin inventariado",
				Detalle: fmt.Sprintf("%d películas, %d series con %d episodios, %d canciones",
					inv.Peliculas, inv.Series, inv.Episodios, inv.Canciones),
			})
			c.log.Evento("multimedia", "procesado el inventario del "+inv.Fecha)
			if fijado && aprendido {
				if err := c.memoria.MarcarProcesado(ctx, "multimedia", nombre); err != nil {
					c.log.Error("coordinador: marcar procesado el multimedia %s: %v", nombre, err)
				}
			}
			procesados++
		}
	}
	return procesados, nil
}
