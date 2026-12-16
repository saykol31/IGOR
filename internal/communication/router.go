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
	banco       *BancoAcuses
}

// NuevoEnrutador crea el enrutador sobre el coordinador.
func NuevoEnrutador(c *core.Coordinador, d *Difusor) *Enrutador {
	return &Enrutador{coordinador: c, difusor: d}
}

// FijarBanco carga el banco de acuses del patrón de los dos
// carriles. Sin banco, Atender no acusa: responde como siempre.
func (e *Enrutador) FijarBanco(b *BancoAcuses) { e.banco = b }

// Atender mueve una petición por el flujo completo y devuelve la
// respuesta para el canal.
func (e *Enrutador) Atender(ctx context.Context, p PeticionEntrante) RespuestaSaliente {
	// Carril 1 del patrón de los dos carriles: el acuse de
	// recibo sale al instante por el difusor, desde el banco,
	// sin modelo. Carril 2: la respuesta, por el cauce de
	// siempre. El cliente que escucha eventos oye a Igor
	// acusar recibo antes de que la respuesta exista.
	// Rebanada 4 (2026-12-14): el mini escoge la sección del
	// banco ampliado acorde a la intención; el detalle del
	// evento guarda la sección para auditar coherencia.
	// Rebanada 5: sin motor no hay acuse de espera fingiendo
	// respuesta; manda la clase M del banco.
	if e.coordinador != nil && !e.coordinador.HayMotor(ctx) {
		frase, seccion := e.acuseSinMotor()
		e.difusor.Publicar(Evento{Tipo: "acuse", Titulo: frase, Detalle: seccion, PeticionID: p.ID})
	} else if frase, seccion := e.acusePara(p.Texto); frase != "" {
		e.difusor.Publicar(Evento{Tipo: "acuse", Titulo: frase, Detalle: seccion, PeticionID: p.ID})
	}
	texto, err := e.coordinador.Atender(ctx, p.ComoPeticion(), p.Texto)
	if err != nil {
		return RespuestaSaliente{ID: p.ID, Error: err.Error()}
	}
	return RespuestaSaliente{ID: p.ID, Texto: texto}
}

// Difusor expone el difusor de eventos (el flujo 2).
func (e *Enrutador) Difusor() *Difusor { return e.difusor }
