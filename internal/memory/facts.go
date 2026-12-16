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
	Version   int    `json:"version"`
}

// migrarHechos añade la columna de versión a los hechos
// de las bases anteriores a Y (idempotente).
func migrarHechos(db *sql.DB) error {
	filas, err := db.Query(`PRAGMA table_info(facts)`)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		var cid, notnull, pk int
		var nombre, tipo string
		var defecto sql.NullString
		if err := filas.Scan(&cid, &nombre, &tipo, &notnull, &defecto, &pk); err != nil {
			return err
		}
		if nombre == "version" {
			return nil
		}
	}
	if err := filas.Err(); err != nil {
		return err
	}
	if err := filas.Close(); err != nil {
		return err
	}
	_, err = db.Exec(`ALTER TABLE facts ADD COLUMN version INTEGER NOT NULL DEFAULT 1`)
	return err
}

// VersionHecho es un texto saliente de un hecho: lo que
// decía antes de una corrección, con su número.
type VersionHecho struct {
	Version   int    `json:"version"`
	Hecho     string `json:"hecho"`
	Fuente    string `json:"fuente,omitempty"`
	Aprendido string `json:"aprendido"`
}

// CorregirHecho sustituye el texto de un hecho SIN
// borrar su historia (Y): la versión saliente se archiva
// en fact_versions con su número, el hecho queda con la
// versión siguiente y su índice se repone — el buscador
// encuentra lo nuevo y deja de encontrar lo corregido.
func (a *Almacen) CorregirHecho(ctx context.Context, id int64, nuevo, fuente string) error {
	return a.escribir(ctx, func(db ejecutorSQL) error {
		var tema, viejo, fuenteVieja, aprendidoViejo string
		var version int
		err := db.QueryRowContext(ctx,
			`SELECT topic, fact, COALESCE(source, ''), learned_at, version FROM facts WHERE id = ?`, id).
			Scan(&tema, &viejo, &fuenteVieja, &aprendidoViejo, &version)
		if err == sql.ErrNoRows {
			return fmt.Errorf("hecho desconocido: %d", id)
		}
		if err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO fact_versions (fact_id, version, fact, source, learned_at) VALUES (?, ?, ?, ?, ?)`,
			id, version, viejo, fuenteVieja, aprendidoViejo); err != nil {
			return fmt.Errorf("archivar la versión saliente: %w", err)
		}
		if _, err := db.ExecContext(ctx,
			`UPDATE facts SET fact = ?, source = ?, learned_at = ?, version = version + 1 WHERE id = ?`,
			nuevo, fuente, ahora(), id); err != nil {
			return fmt.Errorf("corregir el hecho: %w", err)
		}
		if _, err := db.ExecContext(ctx,
			`DELETE FROM search_index WHERE kind = 'hecho' AND ref_id = ?`, fmt.Sprint(id)); err != nil {
			return fmt.Errorf("retirar el índice viejo: %w", err)
		}
		if err := indexarEn(ctx, db, "hecho", fmt.Sprint(id), tema+": "+nuevo); err != nil {
			return fmt.Errorf("indexar el hecho corregido: %w", err)
		}
		return nil
	})
}

// HistorialDeHecho devuelve las versiones salientes de
// un hecho, de la primera a la última: su historia
// antes de cada corrección.
func (a *Almacen) HistorialDeHecho(ctx context.Context, id int64) ([]VersionHecho, error) {
	filas, err := a.db.QueryContext(ctx,
		`SELECT version, fact, COALESCE(source, ''), learned_at FROM fact_versions WHERE fact_id = ? ORDER BY version`, id)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var salida []VersionHecho
	for filas.Next() {
		var v VersionHecho
		if err := filas.Scan(&v.Version, &v.Hecho, &v.Fuente, &v.Aprendido); err != nil {
			return nil, err
		}
		salida = append(salida, v)
	}
	return salida, filas.Err()
}

// Aprender guarda un hecho (o lo confirma si ya estaba) y lo indexa.
// Un hecho sin fuente vale menos: la fuente dice de dónde salió.
func (a *Almacen) Aprender(ctx context.Context, tema, hecho, fuente string) error {
	// Hecho e índice son UN encargo de la cola (R-5): nacen
	// juntos en la escritora o no nacen.
	return a.escribir(ctx, func(db ejecutorSQL) error {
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
		`SELECT id, topic, fact, COALESCE(source, ''), learned_at, version FROM facts WHERE topic = ? ORDER BY id`, tema)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var salida []Hecho
	for filas.Next() {
		var h Hecho
		if err := filas.Scan(&h.ID, &h.Tema, &h.Hecho, &h.Fuente, &h.Aprendido, &h.Version); err != nil {
			return nil, err
		}
		salida = append(salida, h)
	}
	return salida, filas.Err()
}
