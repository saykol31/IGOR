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
	"path/filepath"
	"sync"
	"time"

	"igor/internal/utilidades"

	_ "modernc.org/sqlite"
)

// podaOutbox es el margen de eventos que se conservan tras
// la marca confirmada más vieja de todos los clientes: un
// suscriptor que reconecta con una marca algo vieja aún
// encuentra lo suyo. Por detrás del margen, lo que todos
// confirmaron se borra al confirmar.
const podaOutbox = 1000

// limiteReposicionOutbox acota cada reposición: sin límite,
// un cliente con la marca en cero se llevaba la outbox
// entera en una sola llamada (familia 8, 2026-12-15). El
// resto sale en la siguiente reposición, tras confirmar
// este lote y volver a pedir.
const limiteReposicionOutbox = 1000

// Outbox es la bandeja de salida persistente de los eventos:
// una tabla SQLite en el directorio de datos de Igor.
type Outbox struct {
	mu sync.Mutex
	db *sql.DB
}

// AbrirOutbox abre (o crea) la outbox en la ruta dada.
func AbrirOutbox(ruta string) (*Outbox, error) {
	if err := utilidades.AsegurarDirectorioPrivado(filepath.Dir(ruta)); err != nil {
		return nil, fmt.Errorf("crear el directorio de la outbox: %w", err)
	}
	db, err := sql.Open("sqlite", utilidades.DSNSQLite(ruta, nil))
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
	// La confirmación es POR CLIENTE (repasada 2026-12-15,
	// alta 12): cada identidad demostrada guarda su marca de
	// agua; confirmar uno no confirma por los demás ni borra
	// sus pendientes.
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS outbox_confirmaciones (
		cliente TEXT PRIMARY KEY,
		hasta INTEGER NOT NULL DEFAULT 0,
		cuando TEXT NOT NULL
	)`); err != nil {
		db.Close()
		return nil, fmt.Errorf("crear las confirmaciones de la outbox: %w", err)
	}
	if err := utilidades.ApretarSQLite(ruta); err != nil {
		db.Close()
		return nil, fmt.Errorf("apretar los permisos de la outbox: %w", err)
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

// PendientesPara devuelve los eventos que ese cliente aún
// no confirmó, con ID mayor que desde y que su marca
// guardada — la mayor de las dos manda —, en orden, hasta
// limiteReposicionOutbox por llamada. Reponer NO cuenta
// intentos: mirar los pendientes no es entregarlos, y
// contar antes de entregar inflaba el contador aunque la
// entrega nunca saliera (familia 8, 2026-12-15); la columna
// intentos queda como legado sin uso.
func (o *Outbox) PendientesPara(cliente string, desde int64) ([]Evento, error) {
	if cliente == "" {
		return nil, fmt.Errorf("pendientes de la outbox sin cliente: la marca es por identidad")
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	var marca int64
	err := o.db.QueryRow(`SELECT hasta FROM outbox_confirmaciones WHERE cliente = ?`, cliente).Scan(&marca)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("leer la marca de %s en la outbox: %w", cliente, err)
	}
	if marca > desde {
		desde = marca
	}
	filas, err := o.db.Query(`SELECT id, trabajo_id, peticion_id, tipo,
		titulo, detalle, nivel, cuando FROM outbox
		WHERE id > ? ORDER BY id LIMIT ?`, desde, limiteReposicionOutbox)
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
		// Fecha ilegible no se disfraza de tiempo cero: el
		// evento roto se declara, no se entrega con una
		// fecha inventada (familia 8, 2026-12-15).
		fecha, err := time.Parse(time.RFC3339Nano, cuando)
		if err != nil {
			return nil, fmt.Errorf("evento %d de la outbox con fecha ilegible %q: %w",
				e.ID, cuando, err)
		}
		e.Cuando = fecha
		eventos = append(eventos, e)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("recorrer los pendientes de la outbox: %w", err)
	}
	return eventos, nil
}

// ConfirmarPara anota la marca de agua de UN cliente y poda
// lo que todos los clientes conocidos confirmaron hace más
// de podaOutbox eventos. La marca tiene TECHO (alta 12): no
// puede pasar del último evento que existe — un
// confirmar_hasta enorme ya no borra los pendientes de
// nadie — y nunca retrocede.
func (o *Outbox) ConfirmarPara(cliente string, hasta int64) error {
	if cliente == "" {
		return fmt.Errorf("confirmar en la outbox sin cliente: la marca es por identidad")
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	var maximo sql.NullInt64
	if err := o.db.QueryRow(`SELECT MAX(id) FROM outbox`).Scan(&maximo); err != nil {
		return fmt.Errorf("leer el techo de la outbox: %w", err)
	}
	if hasta < 0 || (maximo.Valid && hasta > maximo.Int64) || (!maximo.Valid && hasta > 0) {
		return fmt.Errorf("marca %d fuera de la outbox: el último evento es %d", hasta, maximo.Int64)
	}
	// Una marca menor o igual no mueve nada, tampoco el
	// cuando: antes actualizaba la fecha sin avanzar la
	// marca y la confirmación parecía recién hecha
	// (familia 8, 2026-12-15).
	if _, err := o.db.Exec(`INSERT INTO outbox_confirmaciones (cliente, hasta, cuando)
		VALUES (?, ?, ?)
		ON CONFLICT(cliente) DO UPDATE SET
		  cuando = CASE WHEN excluded.hasta > outbox_confirmaciones.hasta
		                THEN excluded.cuando
		                ELSE outbox_confirmaciones.cuando END,
		  hasta = MAX(outbox_confirmaciones.hasta, excluded.hasta)`,
		cliente, hasta, time.Now().Format(time.RFC3339Nano)); err != nil {
		return fmt.Errorf("confirmar en la outbox: %w", err)
	}
	var minima sql.NullInt64
	if err := o.db.QueryRow(`SELECT MIN(hasta) FROM outbox_confirmaciones`).Scan(&minima); err != nil {
		return fmt.Errorf("leer la marca más vieja de la outbox: %w", err)
	}
	if minima.Valid {
		if _, err := o.db.Exec(`DELETE FROM outbox WHERE id <= ?`,
			minima.Int64-podaOutbox); err != nil {
			return fmt.Errorf("podar la outbox: %w", err)
		}
	}
	return nil
}

// Cerrar cierra la base de la outbox.
func (o *Outbox) Cerrar() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.db.Close()
}
