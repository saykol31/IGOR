// ============================================================
// LIBRO CONTABLE RAA — gancho en el coordinador
// (rebanada 1, 2026-12-14, fallo de Esequiel).
//
// Toda interacción atendida deja un asiento crudo en el
// libro, incluidos los saludos triviales: desde ahora cada
// pregunta es una prueba real registrada. Sin puntos y sin
// tocar conducta: no devuelve nada, no bloquea la respuesta
// y traga sus errores. Si el libro muere, la casa ni se
// entera; el aviso queda en bitácora.
// ============================================================

package core

import (
	"context"
	"strings"
	"time"

	"igor/internal/behavior"
	"igor/internal/brain"
)

func (c *Coordinador) anotarLibroRAA(ctx context.Context, pet Peticion, texto, respuesta string) {
	defer func() { _ = recover() }()
	clase, confianza, ok := brain.ClasificarIntencionMini(texto)
	if !ok {
		v := brain.ClasificarIntencionSombra(texto)
		clase, confianza = v.Clase, v.Confianza
	}
	id, err := behavior.AnotarConID(behavior.RutaLibro(), behavior.Asiento{
		Fecha:          time.Now(),
		Canal:          pet.Canal,
		Quien:          pet.Quien,
		Pregunta:       texto,
		Respuesta:      respuesta,
		ClaseIntencion: clase,
		Confianza:      confianza,
		RutaAproximada: rutaRealAproximada(pet, texto, strings.ToLower(texto)),
	})
	if err != nil {
		if c.log != nil {
			c.log.Aviso("libro RAA: asiento no escrito: %v", err)
		}
		return
	}
	// Rebanada 2: el evaluador judicial capa 1 juzga con
	// evidencia dura o manda a cuarentena. Después de
	// responder, sin tocar conducta.
	c.evaluarLibroRAA(ctx, id, texto, respuesta)
	// Rebanada 3: la señal de Esequiel juzga el asiento
	// anterior con clase de no; duda a cuarentena.
	c.procesarSenalRAA(pet, id, texto)
	// Rebanada 4: recurrencia y cinco centros en sombra,
	// almacenamiento y clasificación sin tocar conducta.
	c.clasificarCentrosRAA(id)
	// Rebanada 5: ánimo legible, sumatoria ponderada de
	// los centros guardada como foto fechada — como máximo
	// una por minuto y podadas a las últimas mil, para que
	// cada mensaje no barra el libro ni deje un JSON más
	// sin cota (familia 8, 2026-12-15) —. Termómetro, no
	// volante: no toca conducta ni autoriza.
	c.registrarAnimoRAA()
}
