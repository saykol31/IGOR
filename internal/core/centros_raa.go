// ============================================================
// CENTROS EN SOMBRA RAA — gancho en el coordinador
// (rebanada 4, 2026-12-14, fallo de Esequiel).
//
// Tras juzgar (capa 1 evidencia dura, capa 2 señal), el
// asiento pasa por los cinco centros y la detección de
// recurrencia. Almacenamiento y clasificación solamente:
// no devuelve nada, no bloquea la respuesta, no toca
// conducta ni autoriza. Los centros influirán solo vía
// dataset y LoRA reentrenado con fallo (Gen 3).
// ============================================================

package core

import "igor/internal/behavior"

func (c *Coordinador) clasificarCentrosRAA(id int64) {
	defer func() { _ = recover() }()
	if _, err := behavior.ClasificarCentros(
		behavior.RutaLibro(), id); err != nil && c.log != nil {
		c.log.Aviso("libro RAA: centros no clasificados: %v", err)
	}
}
