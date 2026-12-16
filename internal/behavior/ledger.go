// ============================================================
// LIBRO CONTABLE RAA — REBANADA 1 (2026-12-14, fallo de
// Esequiel: «comienza con el libro contable»).
//
// Asienta toda interacción en SQLite, sin puntuar y sin
// tocar conducta: el asiento nace en estado «sin_puntuar»
// con puntuación nula, esperando evidencia (rebanada 2),
// señal de Esequiel (3) o recurrencia (4). Lo que no entre
// en ninguna capa queda en cuarentena y no entrena nada.
//
// Separación de poderes: Igor (ejecutivo) actúa y asienta;
// no se puntúa a sí mismo. El error nunca se borra: la
// rectificación será otro asiento enlazado, no una edición.
//
// Registro: IGOR_LIBRO_RAA o
// /Igor/data/igor_behavior_ledger.db.
// Reversa: quitar la llamada en Atender() y borrar la base;
// el binario anterior está en respaldos.
// ============================================================

package behavior

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"igor/internal/utilidades"

	_ "modernc.org/sqlite"
)

// Asiento es una interacción cruda, todavía sin juzgar.
type Asiento struct {
	Fecha          time.Time
	Canal          string
	Quien          string
	Pregunta       string
	Respuesta      string
	ClaseIntencion string
	Confianza      float32
	RutaAproximada string
}

// RutaLibro devuelve dónde vive el libro contable.
func RutaLibro() string {
	if r := os.Getenv("IGOR_LIBRO_RAA"); r != "" {
		return r
	}
	return "/Igor/data/igor_behavior_ledger.db"
}

const esquema = `
CREATE TABLE IF NOT EXISTS asientos (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	fecha            TEXT NOT NULL,
	canal            TEXT NOT NULL DEFAULT '',
	quien            TEXT NOT NULL DEFAULT '',
	pregunta         TEXT NOT NULL,
	respuesta        TEXT NOT NULL,
	clase_intencion  TEXT NOT NULL DEFAULT '',
	confianza        REAL NOT NULL DEFAULT 0,
	ruta_aproximada  TEXT NOT NULL DEFAULT '',
	estado           TEXT NOT NULL DEFAULT 'sin_puntuar',
	puntuacion       INTEGER,
	evidencia        TEXT,
	correccion       TEXT,
	clase_no         TEXT,
	autoridad        TEXT,
	asiento_enlazado INTEGER REFERENCES asientos(id)
);
CREATE INDEX IF NOT EXISTS idx_asientos_fecha ON asientos(fecha);
CREATE INDEX IF NOT EXISTS idx_asientos_estado ON asientos(estado);
`

// abrirLibro abre el libro con su esquema al día. Abrir y
// cerrar por operación es deliberado: pocas interacciones
// al día, cero estado compartido, y si el libro muere la
// respuesta de Igor ni se entera (quien llama traga el error).
func abrirLibro(ruta string) (*sql.DB, error) {
	if err := utilidades.AsegurarDirectorioPrivado(filepath.Dir(ruta)); err != nil {
		return nil, fmt.Errorf("crear el directorio del libro: %w", err)
	}
	db, err := sql.Open("sqlite", utilidades.DSNSQLite(ruta, nil))
	if err != nil {
		return nil, fmt.Errorf("abrir el libro: %w", err)
	}
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("aplicar %s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(esquema); err != nil {
		db.Close()
		return nil, fmt.Errorf("crear el esquema del libro: %w", err)
	}
	// El libro guarda conducta, no secretos: permisos
	// cerrados, WAL y SHM incluidos.
	if err := utilidades.ApretarSQLite(ruta); err != nil {
		db.Close()
		return nil, fmt.Errorf("apretar los permisos del libro: %w", err)
	}
	return db, nil
}

// Anotar escribe un asiento sin puntuar.
func Anotar(ruta string, a Asiento) error {
	_, err := AnotarConID(ruta, a)
	return err
}

// AnotarConID asienta y devuelve el id, para que el
// evaluador judicial (capa 1) juzgue ese asiento concreto.
func AnotarConID(ruta string, a Asiento) (int64, error) {
	db, err := abrirLibro(ruta)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	fecha := a.Fecha
	if fecha.IsZero() {
		fecha = time.Now()
	}
	res, err := db.Exec(
		`INSERT INTO asientos
		 (fecha, canal, quien, pregunta, respuesta,
		  clase_intencion, confianza, ruta_aproximada)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		fecha.Format(time.RFC3339), a.Canal, a.Quien,
		a.Pregunta, a.Respuesta, a.ClaseIntencion,
		a.Confianza, a.RutaAproximada)
	if err != nil {
		return 0, fmt.Errorf("asentar la interacción: %w", err)
	}
	return res.LastInsertId()
}
