// Registro de conversaciones.
package memory

import (
	"context"
	"fmt"
)

// Conversacion es un hilo de mensajes con un interlocutor.
type Conversacion struct {
	ID       int64  `json:"id"`
	Iniciada string `json:"iniciada"`
	Canal    string `json:"canal"`
	Resumen  string `json:"resumen,omitempty"`
}

// Mensaje es una intervención dentro de una conversación.
type Mensaje struct {
	ID             int64  `json:"id"`
	ConversacionID int64  `json:"conversacion_id"`
	Papel          string `json:"papel"` // usuario | igor | sistema
	Contenido      string `json:"contenido"`
	Creado         string `json:"creado"`
}

// NuevaConversacion abre un hilo y devuelve su identificador.
func (a *Almacen) NuevaConversacion(ctx context.Context, canal string) (int64, error) {
	res, err := a.db.ExecContext(ctx,
		`INSERT INTO conversations (started_at, channel) VALUES (?, ?)`, ahora(), canal)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AnotarMensaje guarda un mensaje y lo indexa para buscarlo después.
func (a *Almacen) AnotarMensaje(ctx context.Context, conversacionID int64, papel, contenido string) (int64, error) {
	res, err := a.db.ExecContext(ctx,
		`INSERT INTO messages (conversation_id, role, content, created_at) VALUES (?, ?, ?, ?)`,
		conversacionID, papel, contenido, ahora())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := a.Indexar(ctx, "mensaje", fmt.Sprint(id), contenido); err != nil {
		return id, fmt.Errorf("indexar el mensaje: %w", err)
	}
	return id, nil
}

// UltimosMensajes devuelve los mensajes recientes de una conversación,
// del más viejo al más nuevo: la conversación reciente de la arena.
func (a *Almacen) UltimosMensajes(ctx context.Context, conversacionID int64, limite int) ([]Mensaje, error) {
	filas, err := a.db.QueryContext(ctx,
		`SELECT id, conversation_id, role, content, created_at FROM messages
		 WHERE conversation_id = ? ORDER BY id DESC LIMIT ?`, conversacionID, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var alReves []Mensaje
	for filas.Next() {
		var m Mensaje
		if err := filas.Scan(&m.ID, &m.ConversacionID, &m.Papel, &m.Contenido, &m.Creado); err != nil {
			return nil, err
		}
		alReves = append(alReves, m)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(alReves)-1; i < j; i, j = i+1, j-1 {
		alReves[i], alReves[j] = alReves[j], alReves[i]
	}
	return alReves, nil
}

// ResumirConversacion guarda el resumen curado de un hilo.
func (a *Almacen) ResumirConversacion(ctx context.Context, conversacionID int64, resumen string) error {
	_, err := a.db.ExecContext(ctx,
		`UPDATE conversations SET summary = ? WHERE id = ?`, resumen, conversacionID)
	return err
}
