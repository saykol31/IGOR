// Registro de conversaciones.
package memory

import (
	"context"
	"database/sql"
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
	var id int64
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		res, err := db.ExecContext(ctx,
			`INSERT INTO conversations (started_at, channel) VALUES (?, ?)`, ahora(), canal)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	return id, err
}

// UltimaConversacion devuelve la conversación más reciente
// registrada con ese canal (la clave canal|persona), si la
// hay. Es la resurrección del hilo tras un reinicio: el mapa
// del coordinador nace vacío, pero los mensajes siguen aquí.
func (a *Almacen) UltimaConversacion(ctx context.Context, canal string) (int64, bool, error) {
	var id int64
	err := a.db.QueryRowContext(ctx,
		`SELECT id FROM conversations WHERE channel = ? ORDER BY id DESC LIMIT 1`, canal).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// AnotarMensaje guarda un mensaje y lo indexa para buscarlo después.
func (a *Almacen) AnotarMensaje(ctx context.Context, conversacionID int64, papel, contenido string) (int64, error) {
	// Mensaje e índice son UN encargo de la cola (R-5).
	var id int64
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		var err error
		id, err = anotarEn(ctx, db, conversacionID, papel, contenido)
		return err
	})
	return id, err
}

// anotarEn inserta el mensaje y su índice dentro de un
// encargo de escritura ya abierto.
func anotarEn(ctx context.Context, db ejecutorSQL, conversacionID int64, papel, contenido string) (int64, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO messages (conversation_id, role, content, created_at) VALUES (?, ?, ?, ?)`,
		conversacionID, papel, contenido, ahora())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := indexarEn(ctx, db, "mensaje", fmt.Sprint(id), contenido); err != nil {
		return 0, fmt.Errorf("indexar el mensaje: %w", err)
	}
	return id, nil
}

// AnotarMensajeConEpoca anota el mensaje solo si la época de
// quien lo pensó sigue vigente (R-5): las palabras de un cerebro
// ya relevado no entran en la memoria. La comprobación va
// DENTRO del encargo de escritura (G): comprobar fuera y
// escribir dentro dejaba una ventana — el cercado podía subir
// entre la comprobación y la escritura efectiva, y el mensaje
// aterrizaba igual. Dentro del cauce, la época se comprueba
// en el instante mismo de escribir, y ninguna subida del
// cercado se le cuela por en medio.
func (a *Almacen) AnotarMensajeConEpoca(ctx context.Context, epoca uint64, conversacionID int64, papel, contenido string) (int64, error) {
	var id int64
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		if err := a.ComprobarEpoca(epoca); err != nil {
			return err
		}
		var err error
		id, err = anotarEn(ctx, db, conversacionID, papel, contenido)
		return err
	})
	return id, err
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
	return a.escribir(ctx, func(db ejecutorSQL) error {
		_, err := db.ExecContext(ctx,
			`UPDATE conversations SET summary = ? WHERE id = ?`, resumen, conversacionID)
		return err
	})
}
