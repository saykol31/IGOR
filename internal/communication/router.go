// El enrutador: cada mensaje llega a su capa (consola, audio, imagen, voz).
package communication

import (
	"context"

	"igor/internal/core"
)

// Enrutador es el paso intermedio del flujo de Igor entre la API
// (que autentica) y el coordinador (que piensa y actúa): traduce
// la petición del canal al contexto interno y la respuesta de
// vuelta. La puerta de autorización vive dentro del ejecutor;
// la memoria registra dentro del coordinador.
type Enrutador struct {
	coordinador *core.Coordinador
	difusor     *Difusor
}

// NuevoEnrutador crea el enrutador sobre el coordinador.
func NuevoEnrutador(c *core.Coordinador, d *Difusor) *Enrutador {
	return &Enrutador{coordinador: c, difusor: d}
}

// Atender mueve una petición por el flujo completo y devuelve la
// respuesta para el canal.
func (e *Enrutador) Atender(ctx context.Context, p PeticionEntrante) RespuestaSaliente {
	texto, err := e.coordinador.Atender(ctx, p.ComoPeticion(), p.Texto)
	if err != nil {
		return RespuestaSaliente{ID: p.ID, Error: err.Error()}
	}
	return RespuestaSaliente{ID: p.ID, Texto: texto}
}

// Difusor expone el difusor de eventos (el flujo 2).
func (e *Enrutador) Difusor() *Difusor { return e.difusor }
