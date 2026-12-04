// La outbox persistente de los eventos del difusor: la bandeja
// de salida que garantiza el flujo 2. Antes el difusor repartía
// por canales en memoria y lo que no cabía se perdía (contado,
// nunca recuperado); ahora cada evento se guarda primero en
// SQLite con su ID, y un suscriptor que vuelve pide lo que no
// confirmó y lo recupera. La entrega se confirma por marca de
// agua: el cliente dice «hasta este ID, todo recibido» y la
// outbox lo anota.
package communication

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// podaOutbox es el margen de eventos ya entregados que se
// conservan tras la marca de agua confirmada: un suscriptor que
// reconecta con una marca algo vieja aún encuentra lo suyo. Por
// detrás del margen, lo entregado se borra al confirmar.
const podaOutbox = 1000

// Outbox es la bandeja de salida persistente de los eventos:
// una tabla SQLite en el directorio de datos de Igor.
type Outbox struct {
	mu sync.Mutex
	db *sql.DB
}

// AbrirOutbox abre (o crea) la outbox en la ruta dada.
func AbrirOutbox(ruta string) (*Outbox, error) {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return nil, fmt.Errorf("crear el directorio de la outbox: %w", err)
	}
	db, err := sql.Open("sqlite", "file:"+ruta)
	if err != nil {
		return nil, fmt.Errorf("abrir la outbox: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("aplicar %s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS outbox (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		trabajo_id INTEGER NOT NULL DEFAULT 0,
		peticion_id TEXT NOT NULL DEFAULT '',
		tipo TEXT NOT NULL,
		titulo TEXT NOT NULL DEFAULT '',
		detalle TEXT NOT NULL DEFAULT '',
		nivel INTEGER NOT NULL DEFAULT 0,
		cuando TEXT NOT NULL,
		intentos INTEGER NOT NULL DEFAULT 0,
		entregado_en TEXT
	)`); err != nil {
		db.Close()
		return nil, fmt.Errorf("crear la tabla de la outbox: %w", err)
	}
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_outbox_pendientes
		ON outbox (entregado_en, id)`); err != nil {
		db.Close()
		return nil, fmt.Errorf("crear el índice de la outbox: %w", err)
	}
	return &Outbox{db: db}, nil
}

// Guardar anota un evento en la outbox y devuelve su ID. El ID
// es la identidad del evento: con él se repone y se confirma.
func (o *Outbox) Guardar(e Evento) (int64, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	res, err := o.db.Exec(`INSERT INTO outbox
		(trabajo_id, peticion_id, tipo, titulo, detalle, nivel, cuando)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.TrabajoID, e.PeticionID, e.Tipo, e.Titulo, e.Detalle, e.Nivel,
		e.Cuando.Format(time.RFC3339Nano))
	if err != nil {
		return 0, fmt.Errorf("guardar el evento en la outbox: %w", err)
	}
	return res.LastInsertId()
}

// Pendientes devuelve los eventos no confirmados con ID mayor
// que desde, en orden, y anota un intento más en cada uno: cada
// reposición cuenta como un nuevo intento de entrega.
func (o *Outbox) Pendientes(desde int64) ([]Evento, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	filas, err := o.db.Query(`SELECT id, trabajo_id, peticion_id, tipo,
		titulo, detalle, nivel, cuando FROM outbox
		WHERE entregado_en IS NULL AND id > ? ORDER BY id`, desde)
	if err != nil {
		return nil, fmt.Errorf("leer los pendientes de la outbox: %w", err)
	}
	defer filas.Close()
	var eventos []Evento
	for filas.Next() {
		var e Evento
		var cuando string
		if err := filas.Scan(&e.ID, &e.TrabajoID, &e.PeticionID, &e.Tipo,
			&e.Titulo, &e.Detalle, &e.Nivel, &cuando); err != nil {
			return nil, fmt.Errorf("leer un evento de la outbox: %w", err)
		}
		e.Cuando, _ = time.Parse(time.RFC3339Nano, cuando)
		eventos = append(eventos, e)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer los pendientes de la outbox: %w", err)
	}
	for _, e := range eventos {
		if _, err := o.db.Exec(`UPDATE outbox SET intentos = intentos + 1
			WHERE id = ?`, e.ID); err != nil {
			return nil, fmt.Errorf("anotar el intento en la outbox: %w", err)
		}
	}
	return eventos, nil
}

// Confirmar marca como entregados los eventos con ID hasta la
// marca dada y poda los ya entregados que quedan muy por detrás
// de ella (margen podaOutbox): lo confirmado y viejo no se
// guarda para siempre.
func (o *Outbox) Confirmar(hasta int64) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if _, err := o.db.Exec(`UPDATE outbox SET entregado_en = ?
		WHERE entregado_en IS NULL AND id <= ?`,
		time.Now().Format(time.RFC3339Nano), hasta); err != nil {
		return fmt.Errorf("confirmar en la outbox: %w", err)
	}
	if _, err := o.db.Exec(`DELETE FROM outbox
		WHERE entregado_en IS NOT NULL AND id <= ?`,
		hasta-podaOutbox); err != nil {
		return fmt.Errorf("podar la outbox: %w", err)
	}
	return nil
}

// Cerrar cierra la base de la outbox.
func (o *Outbox) Cerrar() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.db.Close()
}
