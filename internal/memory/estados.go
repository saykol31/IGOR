package memory

import (
	"context"
	"database/sql"
	"errors"
	"time"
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

// EdadesDeEstados devuelve la fecha de actualización de
// cada clave de la tabla de estados: la materia prima
// del vigía de partes. Una fecha ilegible se salta, no
// tumba la ronda.
func (a *Almacen) EdadesDeEstados(ctx context.Context) (map[string]time.Time, error) {
	filas, err := a.db.QueryContext(ctx, `SELECT clave, actualizado FROM estados`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	edades := map[string]time.Time{}
	for filas.Next() {
		var clave, actualizado string
		if err := filas.Scan(&clave, &actualizado); err != nil {
			return nil, err
		}
		if fecha, err := time.Parse(time.RFC3339, actualizado); err == nil {
			edades[clave] = fecha
		}
	}
	return edades, filas.Err()
}
