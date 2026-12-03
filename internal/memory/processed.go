// El registro de lo ya procesado: qué informes del brazo ya
// pasaron por su ciclo (C-01).
package memory

import (
	"context"
	"database/sql"
)

// YaProcesado dice si un informe del brazo (una instantánea,
// un inventario o un ingreso, por su nombre de archivo) ya
// tuvo su ciclo. Sin esta marca, cada llamada a procesar
// repetía la historia entera: otra vez el cerebro, otra vez
// las alertas, otra vez el informe.
func (a *Almacen) YaProcesado(ctx context.Context, clase, nombre string) (bool, error) {
	var n int
	err := a.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM processed WHERE kind = ? AND name = ?`,
		clase, nombre).Scan(&n)
	return n > 0, err
}

// MarcarProcesado deja la marca: este informe ya tuvo su
// ciclo y no lo tendrá dos veces.
func (a *Almacen) MarcarProcesado(ctx context.Context, clase, nombre string) error {
	return a.escribir(ctx, func(db *sql.DB) error {
		_, err := db.ExecContext(ctx,
			`INSERT INTO processed (kind, name, processed_at) VALUES (?, ?, ?)
			 ON CONFLICT(kind, name) DO NOTHING`,
			clase, nombre, ahora())
		return err
	})
}
