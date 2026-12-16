// El parte vigente de las actualizaciones: la mano
// refresca los índices de apt en la Legion y cuenta —
// solo contar, nunca upgrade — y el ingreso fija la
// cuenta como estado. Nació del fallo del 2026-12-11:
// sin refresco, el conteo decía 5 cuando eran 22.
package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"igor/internal/monitor"
)

// textoParteActualizaciones compone el parte vigente:
// cuántos paquetes esperan y cuáles, con su fecha.
// Lleva las palabras de sus preguntas.
func textoParteActualizaciones(paquetes []string, fecha time.Time) string {
	if len(paquetes) == 0 {
		return fmt.Sprintf("Actualizaciones del servidor — parte vigente del %s: "+
			"ningún paquete pendiente en la Legion.",
			fecha.Format("2006-01-02 15:04 -07:00"))
	}
	return fmt.Sprintf("Actualizaciones del servidor — parte vigente del %s: "+
		"%d paquetes pendientes en la Legion: %s. "+
		"Aplicarlas es orden de Esequiel; Igor solo cuenta.",
		fecha.Format("2006-01-02 15:04 -07:00"), len(paquetes),
		strings.Join(paquetes, ", "))
}

// preguntaDeActualizaciones dice si el texto pregunta
// por las actualizaciones pendientes del servidor. Una
// orden de aplicar («actualiza el servidor») no es
// pregunta y va por otra ruta: la cerca manda.
func preguntaDeActualizaciones(minusculas string) bool {
	if !strings.Contains(minusculas, "actualiz") {
		return false
	}
	for _, palabra := range []string{"cuántas", "cuantas", "cuántos", "cuantos",
		"pendientes", "hay", "quedan", "tiene"} {
		if strings.Contains(minusculas, palabra) {
			return true
		}
	}
	return false
}

// ProcesarActualizaciones cuenta por el brazo — apt
// update y cuenta, nunca upgrade — y fija el parte
// vigente, con su informe en la memoria y el difusor.
// El vigía de partes vigila su vejez.
func (c *Coordinador) ProcesarActualizaciones(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	paquetes, err := c.brazo.ContarActualizaciones(ctx)
	if err != nil {
		return 0, err
	}
	parte := textoParteActualizaciones(paquetes, time.Now())
	if err := c.memoria.FijarEstado(ctx, "actualizaciones", parte); err != nil {
		c.log.Error("coordinador: fijar el parte de actualizaciones: %v", err)
		return 0, err
	}
	if err := c.memoria.Aprender(ctx, "actualizaciones", parte, "actualizaciones"); err != nil {
		c.log.Error("coordinador: aprender el parte de actualizaciones: %v", err)
	}
	c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelInfo,
		Titulo:  "Actualizaciones contadas",
		Detalle: fmt.Sprintf("%d paquetes pendientes en la Legion", len(paquetes)),
	})
	c.log.Evento("actualizaciones", "parte vigente fijado: "+parte)
	return 1, nil
}
