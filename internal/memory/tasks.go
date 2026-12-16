// Tareas encargadas y su estado.
package memory

import (
	"context"
	"time"
)

// Estados de una tarea. El ciclo de vida es atómico por reclamo:
// pendiente → reclamada → ejecutada → verificada (o fallida).
// La recuperación no re-ejecuta a ciegas (R-5): el plan viaja
// persistido con la tarea y el diario de pasos dice cuáles ya
// actuaron en el mundo; al recuperar se continúa por el primer
// paso sin hacer, y cada paso restante pasa su puerta y su
// verificación como la primera vez.
const (
	TareaPendiente  = "pendiente"
	TareaReclamada  = "reclamada"
	TareaEjecutada  = "ejecutada"
	TareaVerificada = "verificada"
	TareaFallida    = "fallida"
	TareaEnEspera   = "en_espera" // espera el fallo de Esequiel
	// TareaNoVerificable: el trabajo corrió pero su resultado no
	// se puede demostrar (la verificación fue incierta): no es
	// un fracaso ni un éxito — es un «no se puede saber», y así
	// se queda registrado hasta que Esequiel lo mire.
	TareaNoVerificable = "no_verificable"
)

// Tarea es un encargo con su estado y su detalle.
type Tarea struct {
	ID          int64  `json:"id"`
	Titulo      string `json:"titulo"`
	Estado      string `json:"estado"`
	Detalle     string `json:"detalle,omitempty"`
	Creada      string `json:"creada"`
	Actualizada string `json:"actualizada"`
	// Plan es el plan persistido en JSON (R-5): la tarea se
	// puede recuperar en otro proceso sin perder su encargo.
	Plan string `json:"-"`
	// PasosHechos es el diario: cuántos pasos del plan ya
	// terminaron y no deben repetirse al recuperar.
	PasosHechos int `json:"pasos_hechos"`
}

// CrearTarea registra un encargo en estado pendiente.
func (a *Almacen) CrearTarea(ctx context.Context, titulo, detalle string) (int64, error) {
	return a.CrearTareaConPlan(ctx, titulo, detalle, "")
}

// CrearTareaConPlan registra el encargo CON su plan persistido
// (R-5): el plan nace en la misma escritura que la tarea, para
// que ninguna tarea quede reclamable sin plan guardado.
func (a *Almacen) CrearTareaConPlan(ctx context.Context, titulo, detalle, plan string) (int64, error) {
	var id int64
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		t := ahora()
		res, err := db.ExecContext(ctx,
			`INSERT INTO tasks (title, status, created_at, updated_at, detail, plan) VALUES (?, ?, ?, ?, ?, ?)`,
			titulo, TareaPendiente, t, t, detalle, plan)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	return id, err
}

// ReclamarTarea toma una tarea pendiente de forma atómica: solo el
// primero que llega la mueve a reclamada. Es el reclamo del §11.3.
func (a *Almacen) ReclamarTarea(ctx context.Context, id int64) (bool, error) {
	var hecho bool
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		res, err := db.ExecContext(ctx,
			`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
			TareaReclamada, ahora(), id, TareaPendiente)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		hecho = n == 1
		return err
	})
	return hecho, err
}

// CambiarEstadoTarea mueve una tarea de un estado a otro, solo si
// está en el estado esperado. Devuelve si el cambio ocurrió.
func (a *Almacen) CambiarEstadoTarea(ctx context.Context, id int64, desde, hacia, detalle string) (bool, error) {
	var hecho bool
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		res, err := db.ExecContext(ctx,
			`UPDATE tasks SET status = ?, updated_at = ?, detail = COALESCE(NULLIF(?, ''), detail) WHERE id = ? AND status = ?`,
			hacia, ahora(), detalle, id, desde)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		hecho = n == 1
		return err
	})
	return hecho, err
}

// ObtenerTarea lee una tarea por su identificador.
func (a *Almacen) ObtenerTarea(ctx context.Context, id int64) (*Tarea, error) {
	var t Tarea
	err := a.db.QueryRowContext(ctx,
		`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at, COALESCE(plan, ''), pasos_hechos FROM tasks WHERE id = ?`, id).
		Scan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada, &t.Plan, &t.PasosHechos)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// TareasPorEstado lista las tareas en un estado dado.
func (a *Almacen) TareasPorEstado(ctx context.Context, estado string, limite int) ([]Tarea, error) {
	if limite <= 0 {
		limite = 50
	}
	filas, err := a.db.QueryContext(ctx,
		`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at, COALESCE(plan, ''), pasos_hechos FROM tasks WHERE status = ? ORDER BY id LIMIT ?`,
		estado, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var salida []Tarea
	for filas.Next() {
		var t Tarea
		if err := filas.Scan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada, &t.Plan, &t.PasosHechos); err != nil {
			return nil, err
		}
		salida = append(salida, t)
	}
	return salida, filas.Err()
}

// TareasCreadasDesde lista TODAS las tareas creadas desde el
// instante dado, sin techo: quien reconcilia una deuda o una
// vuelta busca entre lo reciente, y un límite sobre las más
// viejas le escondía justo la tarea que buscaba (repasada
// 2026-12-15, alta 20).
func (a *Almacen) TareasCreadasDesde(ctx context.Context, desde time.Time) ([]Tarea, error) {
	filas, err := a.db.QueryContext(ctx,
		`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at, COALESCE(plan, ''), pasos_hechos FROM tasks WHERE created_at >= ? ORDER BY id`,
		desde.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var salida []Tarea
	for filas.Next() {
		var t Tarea
		if err := filas.Scan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada, &t.Plan, &t.PasosHechos); err != nil {
			return nil, err
		}
		salida = append(salida, t)
	}
	return salida, filas.Err()
}

// RegistrarPasoTarea anota en el diario cuántos pasos del plan
// ya terminaron (R-5): el diario solo crece.
func (a *Almacen) RegistrarPasoTarea(ctx context.Context, id int64, hechos int) error {
	return a.escribir(ctx, func(db ejecutorSQL) error {
		_, err := db.ExecContext(ctx,
			`UPDATE tasks SET pasos_hechos = MAX(pasos_hechos, ?), updated_at = ? WHERE id = ?`,
			hechos, ahora(), id)
		return err
	})
}

// RecuperarReclamadas devuelve a pendiente las tareas que un
// proceso muerto dejó reclamadas (R-5): su plan persistido y su
// diario las hacen recuperables sin repetir pasos. Y rescata
// las que un corte dejó en «ejecutada» (C-08): no vuelven a la
// cola — sus efectos pueden haber ocurrido —, pasan a
// en_espera, a fallo de Esequiel. Ningún estado queda sin
// salida. Devuelve cuántas se movieron en total.
func (a *Almacen) RecuperarReclamadas(ctx context.Context) (int64, error) {
	var n int64
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		res, err := db.ExecContext(ctx,
			`UPDATE tasks SET status = ?, updated_at = ? WHERE status = ?`,
			TareaPendiente, ahora(), TareaReclamada)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		if err != nil {
			return err
		}
		res, err = db.ExecContext(ctx,
			`UPDATE tasks SET status = ?, updated_at = ? WHERE status = ?`,
			TareaEnEspera, ahora(), TareaEjecutada)
		if err != nil {
			return err
		}
		huerfanas, err := res.RowsAffected()
		n += huerfanas
		return err
	})
	return n, err
}
