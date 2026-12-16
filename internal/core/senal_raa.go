// ============================================================
// SEÑAL DE ESEQUIEL RAA — gancho en el coordinador
// (rebanada 3, 2026-12-14, fallo de Esequiel).
//
// Poder legislativo: solo un mensaje de Esequiel aprueba o
// corrige en el libro. La señal de Muse o del sistema no
// legisla nada. Esequiel no etiqueta cada palabra: cuando
// su mensaje trae aprobación o corrección reconocible, se
// juzga el asiento anterior con su clase de «no»; la duda
// de clase va a cuarentena sin puntos. Después de
// responder, sin tocar conducta ni autorizar nada.
// ============================================================

package core

import "igor/internal/behavior"

func (c *Coordinador) procesarSenalRAA(pet Peticion, id int64, texto string) {
	defer func() { _ = recover() }()
	if pet.Quien != QuienEsequiel {
		return // solo Esequiel legisla
	}
	s, ok := behavior.ClasificarSenal(texto)
	if !ok {
		return
	}
	if _, _, _, err := behavior.AplicarSenal(
		behavior.RutaLibro(), id, s, texto); err != nil && c.log != nil {
		c.log.Aviso("libro RAA: señal no aplicada: %v", err)
	}
}
