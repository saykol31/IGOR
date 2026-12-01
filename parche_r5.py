#!/usr/bin/env python3
# Parche R-5 — Fiabilidad: trabajos, memoria y arrendamiento
# (plan_rebanadas_revision.md). Se aplica DESPUÉS de parche_r4.py.
#
# A) Trabajos: el plan de cada tarea se persiste en SQLite junto
#    a la tarea (sobre JSON: plan + petición) y el diario de
#    pasos (pasos_hechos) dice cuáles ya actuaron: al recuperar
#    no se repite lo hecho. Las reclamadas de un proceso muerto
#    vuelven a pendiente al arrancar el trabajador. La barrida de
#    huérfanas se conserva: sin plan persistido (pre-R-5) la tarea
#    va a en_espera, a fallo de Esequiel. La aprobación NO
#    sobrevive al proceso: lo recuperado vuelve sin ella.
# B) Memoria: la ley de la cabecera se hace realidad — una sola
#    goroutine escribe y las demás piden por canal (escribir).
#    Las escrituras compuestas (hecho+índice, mensaje+índice)
#    son UN encargo: la escritora no se pide a sí misma.
# C) Arrendamiento: deja de ser decorativo. El coordinador
#    registra qué extremo de Qwen respondió (Respuesta.Extremo):
#    si cambia el titular, Reclamar sube la época y la memoria
#    levanta el cercado; las palabras del cerebro (AnotarMensaje
#    del papel «igor») escriben con época y la memoria rechaza
#    las de un cerebro ya relevado.
#
# Uso: python3 parche_r5.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "internal/memory/schema.sql": [
        (
            """CREATE TABLE IF NOT EXISTS tasks (
    id         INTEGER PRIMARY KEY,
    title      TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'pendiente',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    detail     TEXT
);""",
            """CREATE TABLE IF NOT EXISTS tasks (
    id           INTEGER PRIMARY KEY,
    title        TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pendiente',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    detail       TEXT,
    plan         TEXT,
    pasos_hechos INTEGER NOT NULL DEFAULT 0
);""",
        ),
    ],
    "internal/memory/memory.go": [
        (
            """type Almacen struct {
\tdb *sql.DB
\t// epocaMinima es el token de cercado: las escrituras de un ciclo
\t// de pensamiento con época menor se rechazan.
\tepocaMinima atomic.Uint64
}""",
            """type Almacen struct {
\tdb *sql.DB
\t// epocaMinima es el token de cercado: las escrituras de un ciclo
\t// de pensamiento con época menor se rechazan.
\tepocaMinima atomic.Uint64
\t// La cola de escritura (R-5): una sola goroutine escribe y
\t// las demás piden por canal — la ley de la cabecera de este
\t// paquete, hecha realidad.
\tcola  chan peticionEscritura
\tlisto chan struct{} // se cierra cuando la escritora termina
}

// peticionEscritura es un encargo para la goroutine escritora:
// la función a ejecutar contra la base y dónde dejar el resultado.
type peticionEscritura struct {
\tfn    func(*sql.DB) error
\thecho chan error
}""",
        ),
        (
            """\ta := &Almacen{db: db}
\tif _, err := db.Exec(esquemaSQL); err != nil {
\t\tdb.Close()
\t\treturn nil, fmt.Errorf("aplicar el esquema: %w", err)
\t}
\treturn a, nil
}

// Cerrar cierra la base.
func (a *Almacen) Cerrar() error { return a.db.Close() }""",
            """\ta := &Almacen{db: db, cola: make(chan peticionEscritura, 64), listo: make(chan struct{})}
\tif _, err := db.Exec(esquemaSQL); err != nil {
\t\tdb.Close()
\t\treturn nil, fmt.Errorf("aplicar el esquema: %w", err)
\t}
\tgo a.servirEscrituras()
\treturn a, nil
}

// servirEscrituras es la única goroutine que escribe en la base:
// recibe encargos por el canal y los ejecuta en orden de llegada.
func (a *Almacen) servirEscrituras() {
\tdefer close(a.listo)
\tfor p := range a.cola {
\t\tp.hecho <- p.fn(a.db)
\t}
}

// escribir manda una escritura a la cola única y espera su
// resultado: quien llama no toca la base, pide por canal.
func (a *Almacen) escribir(ctx context.Context, fn func(*sql.DB) error) error {
\tp := peticionEscritura{fn: fn, hecho: make(chan error, 1)}
\tselect {
\tcase a.cola <- p:
\tcase <-ctx.Done():
\t\treturn ctx.Err()
\t}
\tselect {
\tcase err := <-p.hecho:
\t\treturn err
\tcase <-ctx.Done():
\t\treturn ctx.Err()
\t}
}

// Cerrar agota la cola de escritura y cierra la base.
func (a *Almacen) Cerrar() error {
\tclose(a.cola)
\t<-a.listo
\treturn a.db.Close()
}""",
        ),
        (
            """// Indexar mete un texto en el índice FTS5 para encontrarlo después.
func (a *Almacen) Indexar(ctx context.Context, clase, ref, texto string) error {
\t_, err := a.db.ExecContext(ctx,
\t\t`INSERT INTO search_index (kind, ref_id, content) VALUES (?, ?, ?)`,
\t\tclase, ref, texto)
\treturn err
}""",
            """// Indexar mete un texto en el índice FTS5 para encontrarlo después.
func (a *Almacen) Indexar(ctx context.Context, clase, ref, texto string) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\treturn indexarEn(ctx, db, clase, ref, texto)
\t})
}

// indexarEn es el cuerpo de Indexar sobre una conexión dada: lo
// usan los encargos compuestos que ya corren dentro de la
// escritora (la escritora no puede pedirse a sí misma).
func indexarEn(ctx context.Context, db *sql.DB, clase, ref, texto string) error {
\t_, err := db.ExecContext(ctx,
\t\t`INSERT INTO search_index (kind, ref_id, content) VALUES (?, ?, ?)`,
\t\tclase, ref, texto)
\treturn err
}""",
        ),
        (
            """\t_, err := a.db.ExecContext(ctx,
\t\t`INSERT INTO operations (tool, action, authorized, result, created_at) VALUES (?, ?, ?, ?, ?)`,
\t\therramienta, accion, aut, resultado, ahora())
\treturn err
}""",
            """\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\t_, err := db.ExecContext(ctx,
\t\t\t`INSERT INTO operations (tool, action, authorized, result, created_at) VALUES (?, ?, ?, ?, ?)`,
\t\t\therramienta, accion, aut, resultado, ahora())
\t\treturn err
\t})
}""",
        ),
    ],
    "internal/memory/facts.go": [
        (
            """import (
\t"context"
\t"fmt"
)""",
            """import (
\t"context"
\t"database/sql"
\t"fmt"
)""",
        ),
        (
            """func (a *Almacen) Aprender(ctx context.Context, tema, hecho, fuente string) error {
\tres, err := a.db.ExecContext(ctx,
\t\t`INSERT INTO facts (topic, fact, source, learned_at) VALUES (?, ?, ?, ?)
\t\t ON CONFLICT(topic, fact) DO NOTHING`,
\t\ttema, hecho, fuente, ahora())
\tif err != nil {
\t\treturn err
\t}
\tif n, _ := res.RowsAffected(); n > 0 {
\t\tid, _ := res.LastInsertId()
\t\tif err := a.Indexar(ctx, "hecho", fmt.Sprint(id), tema+": "+hecho); err != nil {
\t\t\treturn fmt.Errorf("indexar el hecho: %w", err)
\t\t}
\t}
\treturn nil
}""",
            """func (a *Almacen) Aprender(ctx context.Context, tema, hecho, fuente string) error {
\t// Hecho e índice son UN encargo de la cola (R-5): nacen
\t// juntos en la escritora o no nacen.
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`INSERT INTO facts (topic, fact, source, learned_at) VALUES (?, ?, ?, ?)
\t\t\t ON CONFLICT(topic, fact) DO NOTHING`,
\t\t\ttema, hecho, fuente, ahora())
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tif n, _ := res.RowsAffected(); n > 0 {
\t\t\tid, _ := res.LastInsertId()
\t\t\tif err := indexarEn(ctx, db, "hecho", fmt.Sprint(id), tema+": "+hecho); err != nil {
\t\t\t\treturn fmt.Errorf("indexar el hecho: %w", err)
\t\t\t}
\t\t}
\t\treturn nil
\t})
}""",
        ),
    ],
    "internal/memory/conversations.go": [
        (
            """import (
\t"context"
\t"fmt"
)""",
            """import (
\t"context"
\t"database/sql"
\t"fmt"
)""",
        ),
        (
            """func (a *Almacen) NuevaConversacion(ctx context.Context, canal string) (int64, error) {
\tres, err := a.db.ExecContext(ctx,
\t\t`INSERT INTO conversations (started_at, channel) VALUES (?, ?)`, ahora(), canal)
\tif err != nil {
\t\treturn 0, err
\t}
\treturn res.LastInsertId()
}""",
            """func (a *Almacen) NuevaConversacion(ctx context.Context, canal string) (int64, error) {
\tvar id int64
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`INSERT INTO conversations (started_at, channel) VALUES (?, ?)`, ahora(), canal)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tid, err = res.LastInsertId()
\t\treturn err
\t})
\treturn id, err
}""",
        ),
        (
            """func (a *Almacen) AnotarMensaje(ctx context.Context, conversacionID int64, papel, contenido string) (int64, error) {
\tres, err := a.db.ExecContext(ctx,
\t\t`INSERT INTO messages (conversation_id, role, content, created_at) VALUES (?, ?, ?, ?)`,
\t\tconversacionID, papel, contenido, ahora())
\tif err != nil {
\t\treturn 0, err
\t}
\tid, err := res.LastInsertId()
\tif err != nil {
\t\treturn 0, err
\t}
\tif err := a.Indexar(ctx, "mensaje", fmt.Sprint(id), contenido); err != nil {
\t\treturn id, fmt.Errorf("indexar el mensaje: %w", err)
\t}
\treturn id, nil
}""",
            """func (a *Almacen) AnotarMensaje(ctx context.Context, conversacionID int64, papel, contenido string) (int64, error) {
\t// Mensaje e índice son UN encargo de la cola (R-5).
\tvar id int64
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`INSERT INTO messages (conversation_id, role, content, created_at) VALUES (?, ?, ?, ?)`,
\t\t\tconversacionID, papel, contenido, ahora())
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tid, err = res.LastInsertId()
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tif err := indexarEn(ctx, db, "mensaje", fmt.Sprint(id), contenido); err != nil {
\t\t\treturn fmt.Errorf("indexar el mensaje: %w", err)
\t\t}
\t\treturn nil
\t})
\treturn id, err
}

// AnotarMensajeConEpoca anota el mensaje solo si la época de
// quien lo pensó sigue vigente (R-5): las palabras de un cerebro
// ya relevado no entran en la memoria.
func (a *Almacen) AnotarMensajeConEpoca(ctx context.Context, epoca uint64, conversacionID int64, papel, contenido string) (int64, error) {
\tif err := a.ComprobarEpoca(epoca); err != nil {
\t\treturn 0, err
\t}
\treturn a.AnotarMensaje(ctx, conversacionID, papel, contenido)
}""",
        ),
        (
            """func (a *Almacen) ResumirConversacion(ctx context.Context, conversacionID int64, resumen string) error {
\t_, err := a.db.ExecContext(ctx,
\t\t`UPDATE conversations SET summary = ? WHERE id = ?`, resumen, conversacionID)
\treturn err
}""",
            """func (a *Almacen) ResumirConversacion(ctx context.Context, conversacionID int64, resumen string) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\t_, err := db.ExecContext(ctx,
\t\t\t`UPDATE conversations SET summary = ? WHERE id = ?`, resumen, conversacionID)
\t\treturn err
\t})
}""",
        ),
    ],
    "internal/memory/tasks.go": [
        (
            """import "context\"""",
            """import (
\t"context"
\t"database/sql"
)""",
        ),
        (
            """// Estados de una tarea. El ciclo de vida es atómico por reclamo:
// pendiente → reclamada → ejecutada → verificada (o fallida).
// La recuperación pasa por Verificar, no por Ejecutar: una tarea
// reclamada cuyo dueño murió no se re-ejecuta a ciegas.""",
            """// Estados de una tarea. El ciclo de vida es atómico por reclamo:
// pendiente → reclamada → ejecutada → verificada (o fallida).
// La recuperación no re-ejecuta a ciegas (R-5): el plan viaja
// persistido con la tarea y el diario de pasos dice cuáles ya
// actuaron en el mundo; al recuperar se continúa por el primer
// paso sin hacer, y cada paso restante pasa su puerta y su
// verificación como la primera vez.""",
        ),
        (
            """type Tarea struct {
\tID          int64  `json:"id"`
\tTitulo      string `json:"titulo"`
\tEstado      string `json:"estado"`
\tDetalle     string `json:"detalle,omitempty"`
\tCreada      string `json:"creada"`
\tActualizada string `json:"actualizada"`
}""",
            """type Tarea struct {
\tID          int64  `json:"id"`
\tTitulo      string `json:"titulo"`
\tEstado      string `json:"estado"`
\tDetalle     string `json:"detalle,omitempty"`
\tCreada      string `json:"creada"`
\tActualizada string `json:"actualizada"`
\t// Plan es el plan persistido en JSON (R-5): la tarea se
\t// puede recuperar en otro proceso sin perder su encargo.
\tPlan string `json:"-"`
\t// PasosHechos es el diario: cuántos pasos del plan ya
\t// terminaron y no deben repetirse al recuperar.
\tPasosHechos int `json:"pasos_hechos"`
}""",
        ),
        (
            """// CrearTarea registra un encargo en estado pendiente.
func (a *Almacen) CrearTarea(ctx context.Context, titulo, detalle string) (int64, error) {
\tt := ahora()
\tres, err := a.db.ExecContext(ctx,
\t\t`INSERT INTO tasks (title, status, created_at, updated_at, detail) VALUES (?, ?, ?, ?, ?)`,
\t\ttitulo, TareaPendiente, t, t, detalle)
\tif err != nil {
\t\treturn 0, err
\t}
\treturn res.LastInsertId()
}""",
            """// CrearTarea registra un encargo en estado pendiente.
func (a *Almacen) CrearTarea(ctx context.Context, titulo, detalle string) (int64, error) {
\treturn a.CrearTareaConPlan(ctx, titulo, detalle, "")
}

// CrearTareaConPlan registra el encargo CON su plan persistido
// (R-5): el plan nace en la misma escritura que la tarea, para
// que ninguna tarea quede reclamable sin plan guardado.
func (a *Almacen) CrearTareaConPlan(ctx context.Context, titulo, detalle, plan string) (int64, error) {
\tvar id int64
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tt := ahora()
\t\tres, err := db.ExecContext(ctx,
\t\t\t`INSERT INTO tasks (title, status, created_at, updated_at, detail, plan) VALUES (?, ?, ?, ?, ?, ?)`,
\t\t\ttitulo, TareaPendiente, t, t, detalle, plan)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tid, err = res.LastInsertId()
\t\treturn err
\t})
\treturn id, err
}""",
        ),
        (
            """func (a *Almacen) ReclamarTarea(ctx context.Context, id int64) (bool, error) {
\tres, err := a.db.ExecContext(ctx,
\t\t`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
\t\tTareaReclamada, ahora(), id, TareaPendiente)
\tif err != nil {
\t\treturn false, err
\t}
\tn, err := res.RowsAffected()
\treturn n == 1, err
}""",
            """func (a *Almacen) ReclamarTarea(ctx context.Context, id int64) (bool, error) {
\tvar hecho bool
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
\t\t\tTareaReclamada, ahora(), id, TareaPendiente)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tn, err := res.RowsAffected()
\t\thecho = n == 1
\t\treturn err
\t})
\treturn hecho, err
}""",
        ),
        (
            """func (a *Almacen) CambiarEstadoTarea(ctx context.Context, id int64, desde, hacia, detalle string) (bool, error) {
\tres, err := a.db.ExecContext(ctx,
\t\t`UPDATE tasks SET status = ?, updated_at = ?, detail = COALESCE(NULLIF(?, ''), detail) WHERE id = ? AND status = ?`,
\t\thacia, ahora(), detalle, id, desde)
\tif err != nil {
\t\treturn false, err
\t}
\tn, err := res.RowsAffected()
\treturn n == 1, err
}""",
            """func (a *Almacen) CambiarEstadoTarea(ctx context.Context, id int64, desde, hacia, detalle string) (bool, error) {
\tvar hecho bool
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET status = ?, updated_at = ?, detail = COALESCE(NULLIF(?, ''), detail) WHERE id = ? AND status = ?`,
\t\t\thacia, ahora(), detalle, id, desde)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tn, err := res.RowsAffected()
\t\thecho = n == 1
\t\treturn err
\t})
\treturn hecho, err
}""",
        ),
        (
            """\terr := a.db.QueryRowContext(ctx,
\t\t`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at FROM tasks WHERE id = ?`, id).
\t\tScan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada)""",
            """\terr := a.db.QueryRowContext(ctx,
\t\t`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at, COALESCE(plan, ''), pasos_hechos FROM tasks WHERE id = ?`, id).
\t\tScan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada, &t.Plan, &t.PasosHechos)""",
        ),
        (
            """\tfilas, err := a.db.QueryContext(ctx,
\t\t`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at FROM tasks WHERE status = ? ORDER BY id LIMIT ?`,
\t\testado, limite)""",
            """\tfilas, err := a.db.QueryContext(ctx,
\t\t`SELECT id, title, status, COALESCE(detail, ''), created_at, updated_at, COALESCE(plan, ''), pasos_hechos FROM tasks WHERE status = ? ORDER BY id LIMIT ?`,
\t\testado, limite)""",
        ),
        (
            """\t\tif err := filas.Scan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada); err != nil {""",
            """\t\tif err := filas.Scan(&t.ID, &t.Titulo, &t.Estado, &t.Detalle, &t.Creada, &t.Actualizada, &t.Plan, &t.PasosHechos); err != nil {""",
        ),
    ],
}

PARES.update({
    "internal/memory/tasks.go": PARES["internal/memory/tasks.go"] + [
        (
            """\treturn salida, filas.Err()
}""",
            """\treturn salida, filas.Err()
}

// RegistrarPasoTarea anota en el diario cuántos pasos del plan
// ya terminaron (R-5): el diario solo crece.
func (a *Almacen) RegistrarPasoTarea(ctx context.Context, id int64, hechos int) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\t_, err := db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET pasos_hechos = MAX(pasos_hechos, ?), updated_at = ? WHERE id = ?`,
\t\t\thechos, ahora(), id)
\t\treturn err
\t})
}

// RecuperarReclamadas devuelve a pendiente las tareas que un
// proceso muerto dejó reclamadas (R-5): su plan persistido y su
// diario las hacen recuperables sin repetir pasos. Devuelve
// cuántas se recuperaron.
func (a *Almacen) RecuperarReclamadas(ctx context.Context) (int64, error) {
\tvar n int64
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET status = ?, updated_at = ? WHERE status = ?`,
\t\t\tTareaPendiente, ahora(), TareaReclamada)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tn, err = res.RowsAffected()
\t\treturn err
\t})
\treturn n, err
}""",
        ),
    ],
    "internal/jobs/jobs.go": [
        (
            """// Trabajo es un plan encargado a la cola, con la petición que lo
// parió (quién lo pidió y con qué aprobación viajaba).
type Trabajo struct {
\tPlan     planner.TareaPlan
\tPeticion contrato.Peticion
}""",
            """// Trabajo es un plan encargado a la cola, con la petición que lo
// parió (quién lo pidió y con qué aprobación viajaba).
type Trabajo struct {
\tPlan     planner.TareaPlan
\tPeticion contrato.Peticion
\t// PasosHechos es el diario al reclamar (R-5): los pasos que
\t// ya terminaron en una vida anterior de la tarea.
\tPasosHechos int
}

// sobreTrabajo es la forma persistida de un Trabajo (R-5): el
// plan y su petición, en JSON junto a la tarea en la memoria.
type sobreTrabajo struct {
\tPlan     planner.TareaPlan `json:"plan"`
\tPeticion contrato.Peticion `json:"peticion"`
}""",
        ),
    ],
    "internal/jobs/queue.go": [
        (
            """import (
\t"context"
\t"sync"

\t"igor/internal/memory"
\t"igor/internal/planner"
)""",
            """import (
\t"context"
\t"encoding/json"
\t"fmt"
\t"sync"

\t"igor/internal/memory"
\t"igor/internal/planner"
)""",
        ),
        (
            """// Cola registra los trabajos en la memoria y los sirve a los
// trabajadores. El registro en la base es la fuente de verdad de
// los estados; el plan completo viaja en un registro del proceso
// mientras el proceso vive.""",
            """// Cola registra los trabajos en la memoria y los sirve a los
// trabajadores. El registro en la base es la fuente de verdad de
// los estados Y del plan (R-5): el plan viaja persistido con la
// tarea; el mapa del proceso es solo la vía rápida para los
// trabajos nacidos en esta vida.""",
        ),
        (
            """\tmu     sync.Mutex
\tplanes map[int64]Trabajo // planes en vuelo, por id de tarea""",
            """\tmu     sync.Mutex
\tplanes map[int64]Trabajo // vía rápida: nacidos en este proceso, por id de tarea""",
        ),
        (
            """func (c *Cola) EncolarTrabajo(ctx context.Context, t Trabajo) (int64, error) {
\tid, err := c.memoria.CrearTarea(ctx, t.Plan.Titulo, t.Plan.Objetivo)""",
            """func (c *Cola) EncolarTrabajo(ctx context.Context, t Trabajo) (int64, error) {
\tsobre, err := json.Marshal(sobreTrabajo{Plan: t.Plan, Peticion: t.Peticion})
\tif err != nil {
\t\treturn 0, fmt.Errorf("persistir el plan: %w", err)
\t}
\tid, err := c.memoria.CrearTareaConPlan(ctx, t.Plan.Titulo, t.Plan.Objetivo, string(sobre))""",
        ),
        (
            """// Reclamar busca la próxima tarea pendiente y la reclama de forma
// atómica. Si la tarea nació en un proceso anterior (su plan ya no
// está en este proceso), no se ejecuta a ciegas: pasa a en_espera,
// a fallo de Esequiel — la recuperación pasa por Verificar, no
// por Ejecutar (la ley del §11.3).""",
            """// Reclamar busca la próxima tarea pendiente y la reclama de forma
// atómica. Si la tarea nació en un proceso anterior, su plan se
// levanta de la base con su diario (R-5): no se ejecuta a ciegas
// — los pasos del diario no se repiten y cada paso restante pasa
// su puerta y su verificación. Solo la tarea sin plan persistido
// (anterior a la R-5) pasa a en_espera, a fallo de Esequiel.""",
        ),
        (
            """\t\tif !existe {
\t\t\t_, _ = c.memoria.CambiarEstadoTarea(ctx, cand.ID,
\t\t\t\tmemory.TareaReclamada, memory.TareaEnEspera,
\t\t\t\t"tarea huérfana de un proceso anterior: a fallo de Esequiel")
\t\t\tcontinue
\t\t}
\t\tt.Plan.ID = cand.ID
\t\treturn t, true, nil""",
            """\t\tif !existe {
\t\t\t// Recuperación (R-5): el plan se levanta de la base.
\t\t\t// Sin plan persistido (tareas anteriores a la R-5) la
\t\t\t// huérfana va a fallo de Esequiel, como siempre.
\t\t\tvar sobre sobreTrabajo
\t\t\tif cand.Plan == "" || json.Unmarshal([]byte(cand.Plan), &sobre) != nil {
\t\t\t\t_, _ = c.memoria.CambiarEstadoTarea(ctx, cand.ID,
\t\t\t\t\tmemory.TareaReclamada, memory.TareaEnEspera,
\t\t\t\t\t"tarea huérfana sin plan persistido: a fallo de Esequiel")
\t\t\t\tcontinue
\t\t\t}
\t\t\tt = Trabajo{Plan: sobre.Plan, Peticion: sobre.Peticion}
\t\t\t// La aprobación no sobrevive al proceso que la vio
\t\t\t// nacer: lo recuperado vuelve sin ella, y lo
\t\t\t// destructivo pedirá aprobación expresa nueva.
\t\t\tt.Peticion.ConAprobacion = false
\t\t}
\t\tt.Plan.ID = cand.ID
\t\tt.PasosHechos = cand.PasosHechos
\t\treturn t, true, nil""",
        ),
        (
            """// PlanDesdeTitulo resuelve los planes cerrados conocidos por su
// título (lo cerrado va a regla, no al modelo).""",
            """// Recuperar devuelve a la cola las tareas que un proceso
// muerto dejó reclamadas (R-5): se llama al arrancar el
// trabajador, antes de atender.
func (c *Cola) Recuperar(ctx context.Context) (int64, error) {
\treturn c.memoria.RecuperarReclamadas(ctx)
}

// AnotarPaso escribe en el diario de la tarea cuántos pasos ya
// terminaron (R-5).
func (c *Cola) AnotarPaso(ctx context.Context, id int64, hechos int) error {
\treturn c.memoria.RegistrarPasoTarea(ctx, id, hechos)
}

// PlanDesdeTitulo resuelve los planes cerrados conocidos por su
// título (lo cerrado va a regla, no al modelo).""",
        ),
    ],
    "internal/jobs/worker.go": [
        (
            """import (
\t"context"
\t"time"

\t"igor/internal/planner"
)""",
            """import (
\t"context"
\t"fmt"
\t"time"

\t"igor/internal/planner"
)""",
        ),
        (
            """func (t *Trabajador) Servir(ctx context.Context) {
\tfor {""",
            """func (t *Trabajador) Servir(ctx context.Context) {
\t// Recuperación al arrancar (R-5): lo que un proceso muerto
\t// dejó reclamado vuelve a la cola con su plan y su diario.
\tif n, err := t.cola.Recuperar(ctx); err != nil {
\t\tif t.bitacora != nil {
\t\t\tt.bitacora.Error("trabajador: recuperar reclamadas: %v", err)
\t\t}
\t} else if n > 0 && t.bitacora != nil {
\t\tt.bitacora.Evento("trabajo", fmt.Sprintf("%d tarea(s) recuperada(s) de un proceso anterior", n))
\t}
\tfor {""",
        ),
        (
            """\tinf := t.ejecutor.Ejecutar(ctx, trabajo.Peticion, trabajo.Plan)""",
            """\tinf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan, trabajo.PasosHechos,
\t\tfunc(hechos int) { _ = t.cola.AnotarPaso(ctx, id, hechos) })""",
        ),
    ],
    "internal/planner/executor.go": [
        (
            """// Ejecutar corre el plan dentro de la petición dada.
func (e *Ejecutor) Ejecutar(ctx context.Context, pet contrato.Peticion, plan TareaPlan) Informe {
\tinf := Informe{Tarea: plan.Titulo}
\tfor i, paso := range plan.Pasos {""",
            """// Ejecutar corre el plan dentro de la petición dada.
func (e *Ejecutor) Ejecutar(ctx context.Context, pet contrato.Peticion, plan TareaPlan) Informe {
\treturn e.EjecutarConDiario(ctx, pet, plan, 0, nil)
}

// EjecutarConDiario corre el plan sabiendo cuántos pasos ya
// terminaron (el diario de la tarea, R-5): esos pasos NO se
// repiten — constan en el informe como hechos — y cada paso que
// termina se anota en el diario en el acto, para que un corte a
// mitad de plan no pierda lo ya hecho.
func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, yaHechos int, diario func(hechos int)) Informe {
\tinf := Informe{Tarea: plan.Titulo}
\tfor i, paso := range plan.Pasos {
\t\tif i < yaHechos {
\t\t\tinf.Pasos = append(inf.Pasos, ResultadoPaso{
\t\t\t\tPaso:       paso,
\t\t\t\tResultado:  tools.Resultado{Texto: "ya hecho según el diario: no se repite"},
\t\t\t\tVerificado: true,
\t\t\t})
\t\t\tcontinue
\t\t}""",
        ),
        (
            """\t\tif !rp.Verificado {
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = "el paso «" + paso.Herramienta + "» no quedó verificado"
\t\t\treturn inf
\t\t}
\t}""",
            """\t\tif !rp.Verificado {
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = "el paso «" + paso.Herramienta + "» no quedó verificado"
\t\t\treturn inf
\t\t}
\t\tif diario != nil {
\t\t\tdiario(i + 1)
\t\t}
\t}""",
        ),
    ],
    "internal/core/coordinator.go": [
        (
            """import (
\t"context"
\t"fmt"
\t"os"
\t"path/filepath"
\t"strings"
\t"sync"
""",
            """import (
\t"context"
\t"fmt"
\t"os"
\t"path/filepath"
\t"strings"
\t"sync"
\t"time"
""",
        ),
        (
            """\tmu             sync.Mutex
\tconversaciones map[string]int64 // canal → conversación en curso
\tultimaInst     *Instantanea     // última instantánea procesada (para diferencias)
}""",
            """\tmu             sync.Mutex
\tconversaciones map[string]int64 // canal → conversación en curso
\tultimaInst     *Instantanea     // última instantánea procesada (para diferencias)

\t// El arrendamiento del cerebro (R-5): qué extremo de Qwen es
\t// el cerebro con autoridad y con qué época escribe.
\tarrend *Arrendamiento
\tepoca  uint64
}""",
        ),
        (
            """func NuevoCoordinador(cfg *Config, log *Bitacora, m *memory.Almacen, cerebro brain.Cerebro,
\tpl *planner.Planificador, ej *planner.Ejecutor, brazo *remote.Brazo) *Coordinador {""",
            """func NuevoCoordinador(cfg *Config, log *Bitacora, m *memory.Almacen, cerebro brain.Cerebro,
\tpl *planner.Planificador, ej *planner.Ejecutor, brazo *remote.Brazo, arrend *Arrendamiento) *Coordinador {""",
        ),
        (
            """\treturn &Coordinador{
\t\tcfg: cfg, log: log, memoria: m, cerebro: cerebro,
\t\tplanificador: pl, ejecutor: ej, brazo: brazo,
\t\tarena: arena, identidad: leerIdentidad(cfg.DirMemoria()),
\t\tconversaciones: map[string]int64{},
\t}""",
            """\treturn &Coordinador{
\t\tcfg: cfg, log: log, memoria: m, cerebro: cerebro,
\t\tplanificador: pl, ejecutor: ej, brazo: brazo, arrend: arrend,
\t\tarena: arena, identidad: leerIdentidad(cfg.DirMemoria()),
\t\tconversaciones: map[string]int64{},
\t}""",
        ),
        (
            """\tif convID != 0 {
\t\t_, _ = c.memoria.AnotarMensaje(ctx, convID, "igor", respuesta)
\t}""",
            """\tif convID != 0 {
\t\tif c.epoca != 0 {
\t\t\t// Las palabras del cerebro escriben con su época
\t\t\t// (R-5): si ya fue relevado, la memoria las rechaza.
\t\t\tif _, err := c.memoria.AnotarMensajeConEpoca(ctx, c.epoca, convID, "igor", respuesta); err != nil {
\t\t\t\tc.log.Aviso("coordinador: respuesta no anotada: %v", err)
\t\t\t}
\t\t} else {
\t\t\t_, _ = c.memoria.AnotarMensaje(ctx, convID, "igor", respuesta)
\t\t}
\t}""",
        ),
        (
            """\tresp, err := c.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: c.arena.Reserva})
\tif err != nil {
\t\treturn "", fmt.Errorf("el cerebro no respondió: %w", err)
\t}
\treturn resp.Texto, nil
}""",
            """\tresp, err := c.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: c.arena.Reserva})
\tif err != nil {
\t\treturn "", fmt.Errorf("el cerebro no respondió: %w", err)
\t}
\tc.asegurarCerebro(resp.Extremo)
\treturn resp.Texto, nil
}

// ttlArrendamiento es la ventana del arrendamiento del cerebro:
// cada pensamiento que acierta lo renueva con su latido.
const ttlArrendamiento = 10 * time.Minute

// asegurarCerebro registra qué extremo respondió como cerebro
// con autoridad (R-5): si cambió el titular, el arrendamiento
// sube la época y la memoria levanta el cercado a esa época —
// las palabras del cerebro relevado ya no escriben.
func (c *Coordinador) asegurarCerebro(maquina string) {
\tif c.arrend == nil || maquina == "" {
\t\treturn
\t}
\ttitular, _ := c.arrend.Titular()
\tif titular == maquina && c.epoca != 0 {
\t\tif c.arrend.Latido(maquina, c.epoca, ttlArrendamiento) {
\t\t\treturn
\t\t}
\t}
\tif epoca, ok := c.arrend.Reclamar(maquina, ttlArrendamiento); ok {
\t\tc.epoca = epoca
\t\tc.memoria.FijarEpocaMinima(epoca)
\t}
}""",
        ),
        (
            """\t\tresp, err := c.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: c.arena.Reserva})
\t\tif err == nil {
\t\t\tinforme = resp.Texto
\t\t}""",
            """\t\tresp, err := c.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: c.arena.Reserva})
\t\tif err == nil {
\t\t\tc.asegurarCerebro(resp.Extremo)
\t\t\tinforme = resp.Texto
\t\t}""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """\tcoordinador := NuevoCoordinador(cfg, log, mem, cerebro,
\t\tplanner.NuevoPlanificador(cerebro, registro, arena, ""), // la identidad la fija el coordinador abajo
\t\tplanner.NuevoEjecutor(registro, puerta, mem, log), brazo)""",
            """\tarrend := NuevoArrendamiento()
\tcoordinador := NuevoCoordinador(cfg, log, mem, cerebro,
\t\tplanner.NuevoPlanificador(cerebro, registro, arena, ""), // la identidad la fija el coordinador abajo
\t\tplanner.NuevoEjecutor(registro, puerta, mem, log), brazo, arrend)""",
        ),
        (
            """\t\tCerebro: cerebro, ClienteQwen: cliente, Arrendamiento: NuevoArrendamiento(),""",
            """\t\tCerebro: cerebro, ClienteQwen: cliente, Arrendamiento: arrend,""",
        ),
    ],
})

NUEVOS = {
    "internal/memory/r5_test.go": '''package memory

import (
	"context"
	"sync"
	"testing"
)

// R-5: la cola escritora única admite escrituras concurrentes
// sin perder ninguna ni romper la base.
func TestEscritoraUnicaConcurrente(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := a.RegistrarOperacion(ctx, "prueba", "escritura concurrente", true, "ok"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var n int
	if err := a.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM operations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 20 {
		t.Fatalf("la escritora debe completar las 20 escrituras: hay %d", n)
	}
}

// R-5: el plan y el diario viajan con la tarea, y las reclamadas
// de un proceso muerto vuelven a pendiente.
func TestPlanPersistidoYRecuperacion(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTareaConPlan(ctx, "Recuperable", "objetivo", `{"titulo":"Recuperable"}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RegistrarPasoTarea(ctx, id, 2); err != nil {
		t.Fatal(err)
	}
	if ok, err := a.ReclamarTarea(ctx, id); err != nil || !ok {
		t.Fatalf("reclamar: %v %v", ok, err)
	}
	n, err := a.RecuperarReclamadas(ctx)
	if err != nil || n != 1 {
		t.Fatalf("recuperar: %d %v", n, err)
	}
	tarea, err := a.ObtenerTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if tarea.Estado != TareaPendiente || tarea.Plan == "" || tarea.PasosHechos != 2 {
		t.Fatalf("la tarea recuperada conserva plan y diario: %+v", tarea)
	}
}

// R-5: un mensaje pensado con época vieja no entra en la memoria.
func TestMensajeConEpocaViejaRechazado(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	conv, err := a.NuevaConversacion(ctx, "prueba")
	if err != nil {
		t.Fatal(err)
	}
	a.FijarEpocaMinima(3)
	if _, err := a.AnotarMensajeConEpoca(ctx, 2, conv, "igor", "palabras de un cerebro relevado"); err == nil {
		t.Fatal("la época vieja debe ser rechazada")
	}
	if _, err := a.AnotarMensajeConEpoca(ctx, 3, conv, "igor", "palabras del cerebro vigente"); err != nil {
		t.Fatalf("la época vigente debe escribir: %v", err)
	}
}
''',
    "internal/jobs/queue_test.go": '''package jobs

import (
	"context"
	"path/filepath"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
)

func colaDePrueba(t *testing.T) (*Cola, *memory.Almacen) {
	t.Helper()
	a, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatalf("abrir memoria: %v", err)
	}
	t.Cleanup(func() { a.Cerrar() })
	return NuevaCola(a), a
}

// R-5: un trabajo encolado en un proceso se reclama en otro con
// su plan y su diario; la aprobación no sobrevive al proceso.
func TestRecuperarTrabajoDeOtroProceso(t *testing.T) {
	ctx := context.Background()
	cola1, a := colaDePrueba(t)
	plan := planner.TareaPlan{Titulo: "Revisión", Objetivo: "mirar la casa", Pasos: []planner.Paso{{Herramienta: "sistema.salud"}}}
	id, err := cola1.EncolarTrabajo(ctx, Trabajo{
		Plan:     plan,
		Peticion: contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RegistrarPasoTarea(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	// Segundo proceso: cola nueva, mapa vacío, la misma memoria.
	cola2 := NuevaCola(a)
	trabajo, ok, err := cola2.Reclamar(ctx)
	if err != nil || !ok {
		t.Fatalf("reclamar lo recuperado: %v %v", ok, err)
	}
	if trabajo.Plan.Titulo != "Revisión" || len(trabajo.Plan.Pasos) != 1 {
		t.Fatalf("el plan no viajó: %+v", trabajo.Plan)
	}
	if trabajo.PasosHechos != 1 {
		t.Fatalf("el diario no viajó: %d", trabajo.PasosHechos)
	}
	if trabajo.Peticion.ConAprobacion {
		t.Fatal("la aprobación no sobrevive al proceso")
	}
	if trabajo.Peticion.Quien != contrato.QuienEsequiel {
		t.Fatalf("quién pidió sí viaja: %+v", trabajo.Peticion)
	}
}

// R-5: la tarea vieja sin plan persistido sigue yendo a
// en_espera, a fallo de Esequiel (la barrida se conserva).
func TestHuerfanaSinPlanAEspera(t *testing.T) {
	ctx := context.Background()
	cola, a := colaDePrueba(t)
	if _, err := a.CrearTarea(ctx, "Vieja sin plan", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := cola.Reclamar(ctx); err != nil || ok {
		t.Fatalf("la huérfana no se reclama: %v %v", ok, err)
	}
	enEspera, err := cola.PorEstado(ctx, memory.TareaEnEspera)
	if err != nil || len(enEspera) != 1 {
		t.Fatalf("la huérfana debe quedar en espera: %v %+v", err, enEspera)
	}
}
''',
    "internal/planner/executor_test.go": '''package planner

import (
	"context"
	"testing"

	"igor/internal/contrato"
	"igor/internal/security"
	"igor/internal/tools"
)

// R-5: con diario, los pasos ya hechos no se repiten y cada paso
// terminado se anota en el acto.
func TestEjecutarConDiarioNoRepite(t *testing.T) {
	llamadas := 0
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			llamadas++
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), nil), nil, nil)
	plan := TareaPlan{Titulo: "Dos lecturas", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.leer"},
	}}
	var diario []int
	inf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, 1,
		func(hechos int) { diario = append(diario, hechos) })
	if !inf.Completo {
		t.Fatalf("el plan debe completarse: %+v", inf)
	}
	if llamadas != 1 {
		t.Fatalf("el paso del diario no se repite: la herramienta corrió %d veces", llamadas)
	}
	if len(diario) != 1 || diario[0] != 2 {
		t.Fatalf("el diario anota el paso 2 al terminar: %v", diario)
	}
}
''',
}


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    fallos = 0
    for ruta_rel, pares in PARES.items():
        ruta = raiz / ruta_rel
        texto = ruta.read_text(encoding="utf-8")
        tocado = False
        for i, (viejo, nuevo) in enumerate(pares, 1):
            n = texto.count(viejo)
            if n != 1:
                print(f"FALLO {ruta_rel} par {i}: {n} ocurrencias (se exige 1)")
                fallos += 1
                continue
            texto = texto.replace(viejo, nuevo)
            tocado = True
            print(f"ok    {ruta_rel} par {i}")
        if tocado and fallos == 0:
            ruta.write_text(texto, encoding="utf-8")
    for ruta_rel, contenido in NUEVOS.items():
        ruta = raiz / ruta_rel
        if ruta.exists():
            if ruta.read_text(encoding="utf-8") == contenido:
                print(f"ok    {ruta_rel} (nuevo, ya estaba idéntico)")
            else:
                print(f"FALLO {ruta_rel}: ya existe con otro contenido")
                fallos += 1
        else:
            ruta.write_text(contenido, encoding="utf-8")
            print(f"ok    {ruta_rel} (nuevo, creado)")
    if fallos:
        print(f"\n{fallos} pares sin aplicar: revisar antes de seguir.")
        return 1
    print("\nR-5 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
