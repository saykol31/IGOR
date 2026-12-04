package memory

import (
	"context"
	"database/sql"
	"errors"
)

// Los estados: el parte vigente de cada cosa — un solo
// texto por clave que pisa al anterior. Los hechos son la
// historia (cada informe que un ciclo dejó); el estado es
// lo que vale ahora. La pregunta por el estado se responde
// del estado, no de la pila de informes.

// FijarEstado guarda el parte vigente de una clave,
// reemplazando el que hubiera.
func (a *Almacen) FijarEstado(ctx context.Context, clave, texto string) error {
	return a.escribir(ctx, func(db *sql.DB) error {
		_, err := db.ExecContext(ctx,
			`INSERT INTO estados (clave, texto, actualizado) VALUES (?, ?, ?)
			 ON CONFLICT(clave) DO UPDATE SET texto = excluded.texto, actualizado = excluded.actualizado`,
			clave, texto, ahora())
		return err
	})
}

// Estado devuelve el parte vigente de una clave, o "" si
// nunca se fijó.
func (a *Almacen) Estado(ctx context.Context, clave string) (string, error) {
	var texto string
	err := a.db.QueryRowContext(ctx,
		`SELECT texto FROM estados WHERE clave = ?`, clave).Scan(&texto)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return texto, err
}
