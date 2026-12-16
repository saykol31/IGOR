// El diario por paso de una tarea (S-05 completo).
package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
// el inicio de un paso ya iniciado con la misma huella (la
// re-ejecución tras una reconciliación que lo halló
// ausente) refresca su marca. Un paso terminal —hecho o
// saldado— NO resucita (repasada 2026-12-15, alta 10):
// re-iniciarlo es error, no una vuelta a «iniciado».
func (a *Almacen) IniciarPasoTarea(ctx context.Context, tareaID int64, indice int, huella string, previo string) error {
	return a.escribir(ctx, func(db ejecutorSQL) error {
		res, err := db.ExecContext(ctx,
			`INSERT INTO task_steps (task_id, idx, huella, previo, estado, verificado, iniciado)
			 VALUES (?, ?, ?, ?, ?, 0, ?)
			 ON CONFLICT(task_id, idx) DO UPDATE SET
			   previo = excluded.previo, iniciado = excluded.iniciado, terminado = NULL
			 WHERE task_steps.estado = ? AND task_steps.huella = excluded.huella`,
			tareaID, indice, huella, previo, PasoIniciado, ahora(), PasoIniciado)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			estado, huellaVieja, err := estadoPaso(ctx, db, tareaID, indice)
			if err != nil {
				return err
			}
			return fmt.Errorf("el paso %d de la tarea %d no se puede iniciar: consta %q con huella %q", indice, tareaID, estado, huellaVieja)
		}
		return nil
	})
}

// estadoPaso lee el estado y la huella de un paso dentro de
// la escritura en curso.
func estadoPaso(ctx context.Context, db ejecutorSQL, tareaID int64, indice int) (string, string, error) {
	var estado, huella string
	err := db.QueryRowContext(ctx,
		`SELECT estado, huella FROM task_steps WHERE task_id = ? AND idx = ?`,
		tareaID, indice).Scan(&estado, &huella)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", fmt.Errorf("el paso %d de la tarea %d no consta en el diario", indice, tareaID)
	}
	return estado, huella, err
}

// recontarPasos deriva pasos_hechos de los cierres en la
// misma escritura: una sola verdad.
func recontarPasos(ctx context.Context, db ejecutorSQL, tareaID int64, t string) error {
	_, err := db.ExecContext(ctx,
		`UPDATE tasks SET pasos_hechos = (SELECT COUNT(*) FROM task_steps WHERE task_id = ? AND estado IN (?, ?)), updated_at = ? WHERE id = ?`,
		tareaID, PasoHecho, PasoSaldado, t, tareaID)
	return err
}

// CerrarPasoTarea anota el CIERRE de un paso ya verificado
// (S-05): el paso queda «hecho» y no se repite jamás. Sin
// verificación no hay cierre (repasada 2026-12-15, alta
// 11): verificado=false es error y el paso sigue iniciado,
// a reconciliar o a fallo — nunca cuenta como hecho.
// Cerrar lo inexistente también es error; cerrar dos veces
// el mismo hecho verificado es inocuo.
func (a *Almacen) CerrarPasoTarea(ctx context.Context, tareaID int64, indice int, verificado bool) error {
	if !verificado {
		return fmt.Errorf("el paso %d de la tarea %d no se cierra sin verificación", indice, tareaID)
	}
	return a.escribir(ctx, func(db ejecutorSQL) error {
		estado, _, err := estadoPaso(ctx, db, tareaID, indice)
		if err != nil {
			return err
		}
		switch estado {
		case PasoHecho:
			return nil
		case PasoIniciado:
		default:
			return fmt.Errorf("el paso %d de la tarea %d consta %q: no se cierra como hecho", indice, tareaID, estado)
		}
		t := ahora()
		if _, err := db.ExecContext(ctx,
			`UPDATE task_steps SET estado = ?, verificado = 1, terminado = ? WHERE task_id = ? AND idx = ? AND estado = ?`,
			PasoHecho, t, tareaID, indice, PasoIniciado); err != nil {
			return err
		}
		return recontarPasos(ctx, db, tareaID, t)
	})
}

// SaldarPasoTarea cierra un paso por la palabra de
// Esequiel (Z): su efecto no se pudo verificar, él lo da
// por bueno, y el paso queda «saldado» — hecho a efectos
// de no repetirse, y marcado para siempre como cerrado
// por una persona. Saldar no es verificar (bajas familia
// 9): verificado queda en 0, como manda la definición de
// PasoSaldado. El contador lo cuenta con los hechos.
// Solo se salda un paso iniciado (alta 11): lo inexistente
// y lo ya hecho son error; saldar dos veces es inocuo.
func (a *Almacen) SaldarPasoTarea(ctx context.Context, tareaID int64, indice int) error {
	return a.escribir(ctx, func(db ejecutorSQL) error {
		estado, _, err := estadoPaso(ctx, db, tareaID, indice)
		if err != nil {
			return err
		}
		switch estado {
		case PasoSaldado:
			return nil
		case PasoIniciado:
		default:
			return fmt.Errorf("el paso %d de la tarea %d consta %q: no se salda", indice, tareaID, estado)
		}
		t := ahora()
		if _, err := db.ExecContext(ctx,
			`UPDATE task_steps SET estado = ?, verificado = 0, terminado = ? WHERE task_id = ? AND idx = ? AND estado = ?`,
			PasoSaldado, t, tareaID, indice, PasoIniciado); err != nil {
			return err
		}
		return recontarPasos(ctx, db, tareaID, t)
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
		// Saldado nunca es verificado (bajas familia 9):
		// las filas anteriores al arreglo guardan 1 y al
		// leerlas manda la definición, no el dato viejo.
		p.Verificado = v != 0 && p.Estado != PasoSaldado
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
