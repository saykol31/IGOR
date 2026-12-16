// Conexión SQLite y cola única de escritura.
package memory

import (
	"database/sql"
	"fmt"
	"path/filepath"

	"igor/internal/utilidades"

	_ "modernc.org/sqlite"
)

// abrirSQLite abre la base con una sola conexión: en SQLite el
// escritor es uno, y aquí eso no es una metáfora — el pool tiene
// tamaño uno y el modo WAL deja leer mientras se escribe.
func abrirSQLite(ruta string) (*sql.DB, error) {
	if err := utilidades.AsegurarDirectorioPrivado(filepath.Dir(ruta)); err != nil {
		return nil, fmt.Errorf("crear el directorio de la base: %w", err)
	}
	db, err := sql.Open("sqlite", utilidades.DSNSQLite(ruta, nil))
	if err != nil {
		return nil, fmt.Errorf("abrir SQLite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
		"PRAGMA busy_timeout = 5000",
		"PRAGMA synchronous = FULL",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("aplicar %s: %w", pragma, err)
		}
	}
	// La base y su WAL/SHM quedan cerrados (640): la memoria
	// de la casa no es legible por todos.
	if err := utilidades.ApretarSQLite(ruta); err != nil {
		db.Close()
		return nil, fmt.Errorf("apretar los permisos de la base: %w", err)
	}
	return db, nil
}
