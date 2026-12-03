// Hechos de la casa: lo que Igor sabe y cuándo lo aprendió.
package memory

import (
	"context"
	"database/sql"
	"fmt"
)

// Hecho es una afirmación curada sobre la casa, con su fuente.
type Hecho struct {
	ID        int64  `json:"id"`
	Tema      string `json:"tema"`
	Hecho     string `json:"hecho"`
	Fuente    string `json:"fuente,omitempty"`
	Aprendido string `json:"aprendido"`
}

// Aprender guarda un hecho (o lo confirma si ya estaba) y lo indexa.
// Un hecho sin fuente vale menos: la fuente dice de dónde salió.
func (a *Almacen) Aprender(ctx context.Context, tema, hecho, fuente string) error {
	// Hecho e índice son UN encargo de la cola (R-5): nacen
	// juntos en la escritora o no nacen.
	return a.escribir(ctx, func(db *sql.DB) error {
		res, err := db.ExecContext(ctx,
			`INSERT INTO facts (topic, fact, source, learned_at) VALUES (?, ?, ?, ?)
			 ON CONFLICT(topic, fact) DO NOTHING`,
			tema, hecho, fuente, ahora())
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			id, _ := res.LastInsertId()
			if err := indexarEn(ctx, db, "hecho", fmt.Sprint(id), tema+": "+hecho); err != nil {
				return fmt.Errorf("indexar el hecho: %w", err)
			}
			// El espejo Markdown (M-01): el hecho nuevo se
			// anota también en el diario del día, legible sin
			// la base. El espejo no manda sobre el hecho.
			a.anotarEnDiario(tema, hecho, fuente)
		}
		return nil
	})
}

// HechosPorTema devuelve los hechos de un tema, en orden de aprendizaje.
func (a *Almacen) HechosPorTema(ctx context.Context, tema string) ([]Hecho, error) {
	filas, err := a.db.QueryContext(ctx,
		`SELECT id, topic, fact, COALESCE(source, ''), learned_at FROM facts WHERE topic = ? ORDER BY id`, tema)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var salida []Hecho
	for filas.Next() {
		var h Hecho
		if err := filas.Scan(&h.ID, &h.Tema, &h.Hecho, &h.Fuente, &h.Aprendido); err != nil {
			return nil, err
		}
		salida = append(salida, h)
	}
	return salida, filas.Err()
}
