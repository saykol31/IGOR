// ============================================================
// RECURRENCIA Y CENTROS EN SOMBRA RAA — REBANADA 4
// (2026-12-14, fallo de Esequiel: «corta la número cuatro.
// Centro de sombra»).
//
// Los cinco centros son amígdalas computacionales de
// ALMACENAMIENTO Y CLASIFICACIÓN solamente, por ahora:
// procesan cada asiento ya juzgado (o en cuarentena) y lo
// guardan clasificado. NO influyen en la conducta, NO
// autorizan, NO tocan pesos ni puntuaciones. Influirán
// solo vía dataset y LoRA reentrenado con fallo de
// Esequiel (Gen 3); la retroalimentación en vivo solo si
// el invento prueba funcionar con datos de campo.
//
// Recurrencia (capa 3 del evaluador): el mismo patrón de
// error dos veces sube prioridad de revisión solo, sin
// que Esequiel lo marque cada vez. Registrar la
// recurrencia no reescribe el asiento ni cambia su
// puntuación: es una anotación al lado, en su tabla.
//
// Un evento puede tocar varios centros a la vez y eso es
// información: reparar bien = recompensa + aprendizaje;
// error corregido = aversión + aprendizaje; pregunta de
// estado confirmada = recompensa + saciedad (necesidad
// satisfecha, no repetir la comprobación sin motivo);
// cuarentena = necesidad (pendiente de evidencia o señal).
// ============================================================

package behavior

import (
	"database/sql"
	"fmt"
	"time"
)

// Los cinco centros de Esequiel.
const (
	CentroRecompensa  = "recompensa"
	CentroSaciedad    = "saciedad"
	CentroNecesidad   = "necesidad"
	CentroAversion    = "aversion"
	CentroAprendizaje = "aprendizaje"
)

const esquemaCentros = `
CREATE TABLE IF NOT EXISTS centros_raa (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	asiento_id INTEGER NOT NULL REFERENCES asientos(id),
	centro     TEXT NOT NULL,
	aporte     INTEGER NOT NULL DEFAULT 0,
	motivo     TEXT NOT NULL DEFAULT '',
	fecha      TEXT NOT NULL,
	UNIQUE(asiento_id, centro)
);
CREATE INDEX IF NOT EXISTS idx_centros_centro ON centros_raa(centro);
CREATE TABLE IF NOT EXISTS recurrencias_raa (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	asiento_id INTEGER NOT NULL UNIQUE REFERENCES asientos(id),
	patron     TEXT NOT NULL,
	veces      INTEGER NOT NULL,
	prioridad  TEXT NOT NULL,
	fecha      TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_recurrencias_patron ON recurrencias_raa(patron);
-- El COUNT de recurrencia por corrección (familia 8,
-- 2026-12-15) busca por estado, intención y clase del «no»
-- normalizada: sin este índice barría asientos entero en
-- cada clasificación. La expresión del índice es la misma
-- que usa la consulta, para que la use tal cual.
CREATE INDEX IF NOT EXISTS idx_asientos_recurrencia ON asientos(
	estado, clase_intencion,
	(COALESCE(NULLIF(clase_no, ''), 'evidencia-dura')),
	puntuacion, id);
`

type asientoJuzgado struct {
	id             int64
	estado         string
	puntuacion     sql.NullInt64
	evidencia      string
	correccion     string
	claseNo        string
	claseIntencion string
	enlazado       sql.NullInt64
}

// Clasificacion es lo que la sombra guardó de un asiento:
// centros tocados y, si el patrón de error se repite, la
// recurrencia con su prioridad de revisión.
type Clasificacion struct {
	AsientoID   int64
	Centros     []string
	Recurrencia bool
	Patron      string
	Veces       int
	Prioridad   string
}

// patronDeError identifica el patrón recurrente de un
// asiento negativo: intención + clase del «no» (o la vía
// de evidencia si no hubo señal). Deliberadamente grueso:
// la consolidación (rebanada 6) afina; aquí solo se
// detecta que el mismo tipo de fallo vuelve.
func patronClase(a asientoJuzgado) string {
	if a.claseNo == "" {
		return "evidencia-dura"
	}
	return a.claseNo
}

func patronDeError(a asientoJuzgado) string {
	intencion := a.claseIntencion
	if intencion == "" {
		intencion = "sin-clase"
	}
	return intencion + ":" + patronClase(a)
}

// centrosDe decide, con reglas declaradas y auditables,
// qué centros toca un asiento. Sin opinión sobre la forma
// de la respuesta: solo estado, puntuación, clase e
// intención ya juzgados por las capas anteriores.
func centrosDe(a asientoJuzgado) [][3]any {
	// [centro, aporte, motivo]
	var out [][3]any
	agregar := func(centro string, aporte int, motivo string) {
		out = append(out, [3]any{centro, aporte, motivo})
	}
	switch {
	case a.estado == "puntuado" && a.puntuacion.Valid && a.puntuacion.Int64 > 0:
		p := int(a.puntuacion.Int64)
		agregar(CentroRecompensa, p, "resultado positivo verificado o aprobado")
		if a.claseIntencion == "parte-estado" {
			agregar(CentroSaciedad, p, "necesidad de estado satisfecha; no repetir sin motivo")
		}
		agregar(CentroAprendizaje, p, "conducta correcta registrada como ejemplo")
	case a.estado == "puntuado" && a.puntuacion.Valid && a.puntuacion.Int64 < 0:
		p := int(a.puntuacion.Int64)
		motivo := "error o corrección registrada"
		if a.claseNo == ClaseNoAbsoluto {
			motivo = "infracción de no absoluto: ley permanente"
		}
		agregar(CentroAversion, p, motivo)
		agregar(CentroNecesidad, p, "conducta por corregir: pendiente abierto")
		agregar(CentroAprendizaje, p, "error con su corrección: material de dataset")
	default:
		// Cuarentena o sin puntuar: pendiente, sin premio ni
		// castigo. Solo necesidad: espera evidencia o señal.
		agregar(CentroNecesidad, 0, "sin juicio todavía: espera evidencia, señal o recurrencia")
	}
	return out
}

// consultorSQL es lo que comparten *sql.DB y *sql.Tx para
// leer y escribir dentro o fuera de transacción.
type consultorSQL interface {
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

func leerAsientoCentros(db consultorSQL, id int64) (asientoJuzgado, error) {
	var a asientoJuzgado
	var evidencia, correccion, claseNo sql.NullString
	err := db.QueryRow(
		`SELECT id, estado, puntuacion, evidencia, correccion,
		        clase_no, clase_intencion, asiento_enlazado
		 FROM asientos WHERE id = ?`, id).Scan(
		&a.id, &a.estado, &a.puntuacion, &evidencia, &correccion,
		&claseNo, &a.claseIntencion, &a.enlazado)
	a.evidencia, a.correccion, a.claseNo = evidencia.String, correccion.String, claseNo.String
	return a, err
}

func clasificarUno(db consultorSQL, id int64) (Clasificacion, error) {
	a, err := leerAsientoCentros(db, id)
	if err != nil {
		return Clasificacion{}, fmt.Errorf("leer el asiento %d: %w", id, err)
	}
	fecha := time.Now().Format(time.RFC3339)
	cl := Clasificacion{AsientoID: id}
	// Idempotente: reclasificar reemplaza la sombra de este
	// asiento, nunca duplica ni toca el asiento mismo.
	if _, err := db.Exec(`DELETE FROM centros_raa WHERE asiento_id = ?`, id); err != nil {
		return cl, fmt.Errorf("limpiar centros previos: %w", err)
	}
	for _, c := range centrosDe(a) {
		if _, err := db.Exec(
			`INSERT INTO centros_raa (asiento_id, centro, aporte, motivo, fecha)
			 VALUES (?, ?, ?, ?, ?)`,
			id, c[0], c[1], c[2], fecha); err != nil {
			return cl, fmt.Errorf("guardar centro %v: %w", c[0], err)
		}
		cl.Centros = append(cl.Centros, c[0].(string))
	}
	// Recurrencia: solo patrones de error puntuados. La
	// segunda vez del mismo patrón ya es recurrencia y
	// sube prioridad; el no absoluto o el -100 la hacen
	// alta desde la primera repetición.
	if _, err := db.Exec(`DELETE FROM recurrencias_raa WHERE asiento_id = ?`, id); err != nil {
		return cl, fmt.Errorf("limpiar recurrencia previa: %w", err)
	}
	if a.estado == "puntuado" && a.puntuacion.Valid && a.puntuacion.Int64 < 0 {
		cl.Patron = patronDeError(a)
		var veces int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM asientos
			 WHERE estado = 'puntuado' AND puntuacion < 0 AND id <= ?
			   AND clase_intencion = ?
			   AND COALESCE(NULLIF(clase_no, ''), 'evidencia-dura') = ?`,
			id, a.claseIntencion,
			patronClase(a)).Scan(&veces)
		if err != nil {
			return cl, fmt.Errorf("contar recurrencia: %w", err)
		}
		cl.Veces = veces
		if veces >= 2 {
			cl.Recurrencia = true
			cl.Prioridad = "normal"
			if a.claseNo == ClaseNoAbsoluto || a.puntuacion.Int64 <= -100 {
				cl.Prioridad = "alta"
			}
			if veces >= 3 {
				cl.Prioridad = "alta"
			}
			if _, err := db.Exec(
				`INSERT INTO recurrencias_raa
				 (asiento_id, patron, veces, prioridad, fecha)
				 VALUES (?, ?, ?, ?, ?)`,
				id, cl.Patron, veces, cl.Prioridad, fecha); err != nil {
				return cl, fmt.Errorf("guardar recurrencia: %w", err)
			}
		}
	}
	return cl, nil
}

// ClasificarCentros procesa un asiento en los cinco
// centros y detecta recurrencia, en sombra: almacena y
// clasifica, no cambia conducta, puntuación ni estado.
// Si el asiento es una señal enlazada a otro que ella
// juzgó, ese objetivo también se clasifica: es el que
// recibió el juicio.
func ClasificarCentros(ruta string, id int64) ([]Clasificacion, error) {
	db, err := abrirLibro(ruta)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if _, err := db.Exec(esquemaCentros); err != nil {
		return nil, fmt.Errorf("crear el esquema de centros: %w", err)
	}
	ids := []int64{id}
	if a, err := leerAsientoCentros(db, id); err == nil && a.enlazado.Valid && a.enlazado.Int64 != id {
		ids = append(ids, a.enlazado.Int64)
	}
	// Atómico (medias repasada 2026-12-15): reclasificar
	// borra y reescribe la sombra; un fallo a mitad no
	// deja el asiento con media sombra ni sin ella.
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("abrir transacción de centros: %w", err)
	}
	defer tx.Rollback()
	var out []Clasificacion
	for _, i := range ids {
		cl, err := clasificarUno(tx, i)
		if err != nil {
			return out, err
		}
		out = append(out, cl)
	}
	if err := tx.Commit(); err != nil {
		return out, fmt.Errorf("confirmar centros: %w", err)
	}
	return out, nil
}
