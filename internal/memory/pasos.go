// El diario por paso de una tarea (S-05 completo).
package memory

import (
	"context"
	"database/sql"
)

// Los estados de un paso en el diario: iniciado (su efecto
// puede haber ocurrido o no: reconciliable) y hecho (cerrado
// tras quedar verificado: no se repite jamás).
const (
	PasoIniciado = "iniciado"
	PasoHecho    = "hecho"
	// PasoSaldado: el paso cuyo efecto no se pudo
	// verificar y Esequiel saldó con su palabra (Z): en
	// el diario consta para siempre que lo cerró una
	// persona, no una comprobación.
	PasoSaldado = "saldado"
)

// PasoRegistrado es lo que el diario guarda de una operación:
// su índice en el plan, su huella idempotente y su estado.
type PasoRegistrado struct {
	Indice     int
	Huella     string
	Previo     string
	Estado     string
	Verificado bool
}

// IniciarPasoTarea anota el INICIO de un paso antes de que
// toque el mundo (S-05): si el proceso muere a mitad, el
// registro queda en «iniciado» y la recuperación reconcilia
// el efecto por su verificación antes de repetirlo. Anotar
// el inicio de un paso ya iniciado (la re-ejecución tras una
// reconciliación que lo halló ausente) refresca su marca.
func (a *Almacen) IniciarPasoTarea(ctx context.Context, tareaID int64, indice int, huella string, previo string) error {
	return a.escribir(ctx, func(db *sql.DB) error {
		_, err := db.ExecContext(ctx,
			`INSERT INTO task_steps (task_id, idx, huella, previo, estado, verificado, iniciado)
			 VALUES (?, ?, ?, ?, ?, 0, ?)
			 ON CONFLICT(task_id, idx) DO UPDATE SET
			   huella = excluded.huella, previo = excluded.previo, estado = excluded.estado,
			   verificado = 0, iniciado = excluded.iniciado, terminado = NULL`,
			tareaID, indice, huella, previo, PasoIniciado, ahora())
		return err
	})
}

// CerrarPasoTarea anota el CIERRE de un paso ya verificado
// (S-05): el paso queda «hecho» y no se repite jamás. El
// contador pasos_hechos de la tarea se deriva de los cierres
// en la misma escritura: una sola verdad.
func (a *Almacen) CerrarPasoTarea(ctx context.Context, tareaID int64, indice int, verificado bool) error {
	return a.escribir(ctx, func(db *sql.DB) error {
		v := 0
		if verificado {
			v = 1
		}
		t := ahora()
		if _, err := db.ExecContext(ctx,
			`UPDATE task_steps SET estado = ?, verificado = ?, terminado = ? WHERE task_id = ? AND idx = ?`,
			PasoHecho, v, t, tareaID, indice); err != nil {
			return err
		}
		_, err := db.ExecContext(ctx,
			`UPDATE tasks SET pasos_hechos = (SELECT COUNT(*) FROM task_steps WHERE task_id = ? AND estado IN (?, ?)), updated_at = ? WHERE id = ?`,
			tareaID, PasoHecho, PasoSaldado, t, tareaID)
		return err
	})
}

// SaldarPasoTarea cierra un paso por la palabra de
// Esequiel (Z): su efecto no se pudo verificar, él lo da
// por bueno, y el paso queda «saldado» — hecho a efectos
// de no repetirse, y marcado para siempre como cerrado
// por una persona. El contador lo cuenta con los hechos.
func (a *Almacen) SaldarPasoTarea(ctx context.Context, tareaID int64, indice int) error {
	return a.escribir(ctx, func(db *sql.DB) error {
		t := ahora()
		if _, err := db.ExecContext(ctx,
			`UPDATE task_steps SET estado = ?, verificado = 1, terminado = ? WHERE task_id = ? AND idx = ?`,
			PasoSaldado, t, tareaID, indice); err != nil {
			return err
		}
		_, err := db.ExecContext(ctx,
			`UPDATE tasks SET pasos_hechos = (SELECT COUNT(*) FROM task_steps WHERE task_id = ? AND estado IN (?, ?)), updated_at = ? WHERE id = ?`,
			tareaID, PasoHecho, PasoSaldado, t, tareaID)
		return err
	})
}

// PasosDeTarea levanta el diario por paso de una tarea: el
// mapa índice → registro que la recuperación reconcilia.
func (a *Almacen) PasosDeTarea(ctx context.Context, tareaID int64) (map[int]PasoRegistrado, error) {
	filas, err := a.db.QueryContext(ctx,
		`SELECT idx, huella, previo, estado, verificado FROM task_steps WHERE task_id = ?`, tareaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	salida := map[int]PasoRegistrado{}
	for filas.Next() {
		var p PasoRegistrado
		var v int
		if err := filas.Scan(&p.Indice, &p.Huella, &p.Previo, &p.Estado, &v); err != nil {
			return nil, err
		}
		p.Verificado = v != 0
		salida[p.Indice] = p
	}
	return salida, filas.Err()
}

// migrar añade a las bases ya vivas las columnas que el
// esquema no puede crear sobre una tabla que ya existe (P):
// el previo de task_steps. Idempotente: si la columna está,
// no hace nada.
func migrar(db *sql.DB) error {
	filas, err := db.Query(`PRAGMA table_info(task_steps)`)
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
		if nombre == "previo" {
			return nil
		}
	}
	if err := filas.Err(); err != nil {
		return err
	}
	if err := filas.Close(); err != nil {
		return err
	}
	_, err = db.Exec(`ALTER TABLE task_steps ADD COLUMN previo TEXT NOT NULL DEFAULT ''`)
	return err
}
