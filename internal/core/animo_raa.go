// ============================================================
// ÁNIMO LEGIBLE RAA — gancho en el coordinador
// (rebanada 5, 2026-12-14, fallo de Esequiel).
//
// Tras clasificar en los cinco centros, se calcula la
// sumatoria ponderada y se guarda una foto fechada en el
// libro. Termómetro, no volante: no devuelve nada, no
// bloquea la respuesta, no toca conducta ni autoriza.
// Se lee en GET /animo (autenticado).
// ============================================================

package core

import "igor/internal/behavior"

func (c *Coordinador) registrarAnimoRAA() {
	defer func() { _ = recover() }()
	if _, err := behavior.RegistrarAnimo(
		behavior.RutaLibro()); err != nil && c.log != nil {
		c.log.Aviso("libro RAA: ánimo no registrado: %v", err)
	}
}
