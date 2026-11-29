// Tareas encargadas y su estado.
package memory

import "context"

// Estados de una tarea. El ciclo de vida es atómico por reclamo:
// pendiente → reclamada → ejecutada → verificada (o fallida).
// La recuperación pasa por Verificar, no por Ejecutar: una tarea
// reclamada cuyo dueño murió no se re-ejecuta a ciegas.
const (
	TareaPendiente  = "pendiente"
	TareaReclamada  = "reclamada"
	TareaEjecutada  = "ejecutada"
	TareaVerificada = "verificada"
	TareaFallida    = "fallida"
	TareaEnEspera   = "en_espera" // espera el fallo de Esequiel
)

// Tarea es un encargo con su estado y su detalle.
type Tarea struct {
	ID          int64  `json:"id"`
	Titulo      string `json:"titulo"`
	Estado      string `json:"estado"`
	Detalle     string `json:"detalle,omitempty"`
	Creada      string `json:"creada"`
	Actualizada string `json:"actualizada"`
}

// CrearTarea registra un encargo en estado pendiente.
func (a *Almacen) CrearTarea(ctx context.Context, titulo, detalle string) (int64, error) {
	t := ahora()
	res, err := a.db.ExecContext(ctx,
		`INSERT INTO tasks (title, status, created_at, updated_at, detail) VALUES (?, ?, ?, ?, ?)`,
		titulo, TareaPendiente, t, t, detalle)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ReclamarTarea toma una tarea pendiente de forma atómica: solo el
// primero que llega la mueve a reclamada. Es el reclamo del §11.3.
func (a *Almacen) ReclamarTarea(ctx context.Context, id int64) (bool, error) {
	res, err := a.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
		TareaReclamada, ahora(), id, TareaPendiente)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// CambiarEstadoTarea mueve una tarea de un estado a otro, solo si
// está en el estado esperado. Devuelve si el cambio ocurrió.
func (a *Almacen) CambiarEstadoTarea(ctx context.Context, id int64, desde, hacia, detalle string) (bool, error) {
	res, err := a.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ?, detail = COALESCE(NULLIF(?, ''), detail) WHERE id = ? AND status = ?`,
		hacia, ahora(), detalle, id, desde)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ObtenerTarea lee una tarea por su identificador.
func (a *Almacen) ObtenerTarea(ctx context.Context, id int64) (*Tarea, error) {
	var t Tarea
	err := a.db.QueryRowContext(ctx,
		`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at FROM tasks WHERE id = ?`, id).
		Scan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada)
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
		`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at FROM tasks WHERE status = ? ORDER BY id LIMIT ?`,
		estado, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var salida []Tarea
	for filas.Next() {
		var t Tarea
		if err := filas.Scan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada); err != nil {
			return nil, err
		}
		salida = append(salida, t)
	}
	return salida, filas.Err()
}
