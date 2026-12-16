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
	return a.escribir(ctx, func(db ejecutorSQL) error {
		// Edad del dato, no de la fila: refijar el mismo
		// texto no rejuvenece el parte.
		_, err := db.ExecContext(ctx,
			`INSERT INTO estados (clave, texto, actualizado) VALUES (?, ?, ?)
			 ON CONFLICT(clave) DO UPDATE SET texto = excluded.texto,
			 actualizado = CASE WHEN estados.texto = excluded.texto
			 THEN estados.actualizado ELSE excluded.actualizado END`,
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

// EstadoConFecha devuelve el parte vigente y la fecha en
// que el dato cambió (medias repasada 2026-12-15): la
// ficha se presenta con la fecha del parte, no con la de
// presentarse. Fecha cero si nunca se fijó o es ilegible:
// sin fecha se declara, no se inventa.
func (a *Almacen) EstadoConFecha(ctx context.Context, clave string) (string, time.Time, error) {
	var texto, actualizado string
	err := a.db.QueryRowContext(ctx,
		`SELECT texto, actualizado FROM estados WHERE clave = ?`, clave).
		Scan(&texto, &actualizado)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, nil
	}
	if err != nil {
		return "", time.Time{}, err
	}
	fecha, _ := time.Parse(time.RFC3339, actualizado)
	return texto, fecha, nil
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
