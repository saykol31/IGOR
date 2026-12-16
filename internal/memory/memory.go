// La memoria de Igor: una sola goroutine escribe; las demás piden por canal.
package memory

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed schema.sql
var esquemaSQL string

// ahora devuelve el instante en el formato de la casa (RFC 3339, UTC).
func ahora() string { return time.Now().UTC().Format(time.RFC3339) }

// Almacen es la memoria completa de Igor: la base SQLite (estados,
// hechos, tareas, operaciones y el índice FTS5) y los archivos .md
// que el sistema de memoria mantiene. Solo este tipo escribe.
type Almacen struct {
	db *sql.DB
	// epocaMinima es el token de cercado: las escrituras de un ciclo
	// de pensamiento con época menor se rechazan.
	epocaMinima atomic.Uint64
	// La cola de escritura (R-5): una sola goroutine escribe y
	// las demás piden por canal — la ley de la cabecera de este
	// paquete, hecha realidad.
	cola  chan *peticionEscritura
	listo chan struct{} // se cierra cuando la escritora termina
	// El cierre ordenado (M-05): muCierre excluye a Cerrar de
	// las escrituras en curso, cerrado dice «ya no» a las
	// nuevas, y cerrarUnaVez hace el segundo Cerrar inocuo.
	muCierre     sync.RWMutex
	cerrado      atomic.Bool
	cerrarUnaVez sync.Once
	errCierre    error
	// dirDiario es la carpeta del diario Markdown (M-01);
	// muDiario guarda su fijación y lectura (familia 8).
	muDiario  sync.RWMutex
	dirDiario string
}

// ejecutorSQL es lo que un encargo puede hacer contra la
// base: ejecutar y consultar, nada más. Lo cumple la
// conexión dedicada de la transacción (*sql.Conn) — el
// encargo nunca recibe el pool entero (repasada 2026-12-15,
// alta 13).
type ejecutorSQL interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Los estados de un encargo en la cola (alta 14): la
// cancelación y la escritora se disputan el paso de
// encolado a ejecutando con un CAS — quien gana manda. Si
// gana la cancelación, el encargo no se ejecuta jamás; si
// gana la escritora, ya está en marcha y su contexto manda.
const (
	encargoEncolado int32 = iota
	encargoEjecutando
	encargoCancelado
)

// peticionEscritura es un encargo para la goroutine escritora:
// la función a ejecutar contra la base y dónde dejar el resultado.
type peticionEscritura struct {
	ctx    context.Context
	fn     func(ejecutorSQL) error
	hecho  chan error
	estado atomic.Int32
}

// Abrir abre (o crea) la memoria en la ruta dada y aplica el esquema.
func Abrir(ruta string) (*Almacen, error) {
	db, err := abrirSQLite(ruta)
	if err != nil {
		return nil, err
	}
	a := &Almacen{db: db, cola: make(chan *peticionEscritura, 64), listo: make(chan struct{})}
	if _, err := db.Exec(esquemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("aplicar el esquema: %w", err)
	}
	if err := migrar(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrar la base: %w", err)
	}
	if err := migrarDiario(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrar el diario: %w", err)
	}
	if err := migrarHechos(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrar los hechos: %w", err)
	}
	// La integridad se comprueba ANTES de despertar (Y):
	// una memoria rota no se sirve — Igor no se levanta
	// sobre podredumbre fingiendo que recuerda.
	if err := comprobarIntegridad(db); err != nil {
		db.Close()
		return nil, err
	}
	go a.servirEscrituras()
	return a, nil
}

// comprobarIntegridad pasa el integrity_check de SQLite
// entero: cualquier fila que no diga «ok» nombra el daño.
func comprobarIntegridad(db *sql.DB) error {
	filas, err := db.Query(`PRAGMA integrity_check`)
	if err != nil {
		return fmt.Errorf("comprobar la integridad: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var linea string
		if err := filas.Scan(&linea); err != nil {
			return err
		}
		if linea != "ok" {
			return fmt.Errorf("la memoria no está íntegra: %s", linea)
		}
	}
	return filas.Err()
}

// servirEscrituras es la única goroutine que escribe en la base:
// recibe encargos por el canal y los ejecuta en orden de llegada.
func (a *Almacen) servirEscrituras() {
	defer close(a.listo)
	for p := range a.cola {
		if !p.estado.CompareAndSwap(encargoEncolado, encargoEjecutando) {
			continue
		}
		if err := p.ctx.Err(); err != nil {
			p.hecho <- err
			continue
		}
		p.hecho <- a.enTransaccion(p.ctx, p.fn)
	}
}

// enTransaccion corre un encargo compuesto entero o nada
// (rebanada 7 de medias): BEGIN antes, COMMIT si la función
// devuelve nil, ROLLBACK si devuelve error. La transacción
// vive en una conexión DEDICADA retenida hasta el COMMIT
// (repasada 2026-12-15, alta 13): antes BEGIN salía por el
// pool de una conexión y volvía a él, y una lectura
// concurrente entraba dentro de la transacción y veía lo
// sin confirmar. Con la conexión retenida, la lectura
// espera fuera. Un pánico del encargo revierte y vuelve
// como error: la escritora no muere con él (alta 14). Los
// efectos fuera de la base (espejo Markdown) no revierten:
// son reflejo, no dueño.
func (a *Almacen) enTransaccion(ctx context.Context, fn func(ejecutorSQL) error) (err error) {
	conn, err := a.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
			err = fmt.Errorf("encargo de memoria en pánico, revertido: %v", r)
		}
	}()
	if err := fn(conn); err != nil {
		_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		return err
	}
	if _, err := conn.ExecContext(context.Background(), "COMMIT"); err != nil {
		_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		return err
	}
	return nil
}

// escribir manda una escritura a la cola única y espera su
// resultado: quien llama no toca la base, pide por canal.
func (a *Almacen) escribir(ctx context.Context, fn func(ejecutorSQL) error) error {
	// El cierre y la escritura se excluyen (M-05): mientras una
	// escritura corre, Cerrar espera a que termine; una vez
	// cerrado, escribir devuelve error en vez de enviar sobre
	// un canal cerrado, que era un panic.
	a.muCierre.RLock()
	defer a.muCierre.RUnlock()
	if a.cerrado.Load() {
		return fmt.Errorf("la memoria está cerrada")
	}
	p := &peticionEscritura{ctx: ctx, fn: fn, hecho: make(chan error, 1)}
	select {
	case a.cola <- p:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-p.hecho:
		return err
	case <-ctx.Done():
		p.estado.CompareAndSwap(encargoEncolado, encargoCancelado)
		return ctx.Err()
	}
}

// Cerrar agota la cola de escritura y cierra la base. Es
// seguro llamarlo dos veces y con escrituras en curso (M-05):
// el segundo Cerrar no hace nada, y las escrituras que están
// dentro terminan antes de que la cola se cierre.
func (a *Almacen) Cerrar() error {
	a.cerrarUnaVez.Do(func() {
		a.muCierre.Lock()
		a.cerrado.Store(true)
		close(a.cola)
		a.muCierre.Unlock()
		<-a.listo
		a.errCierre = a.db.Close()
	})
	return a.errCierre
}

// No hay DB() público (repasada 2026-12-15, alta 13): la
// conexión no sale del paquete, o cualquiera escribiría
// fuera de la cola única y de su transacción.

// FijarEpocaMinima sube el cercado: a partir de aquí, toda escritura
// de pensamiento con época menor queda rechazada.
func (a *Almacen) FijarEpocaMinima(epoca uint64) {
	for {
		actual := a.epocaMinima.Load()
		if epoca <= actual || a.epocaMinima.CompareAndSwap(actual, epoca) {
			return
		}
	}
}

// ComprobarEpoca valida el token de cercado de una escritura.
// Con el cercado levantado (época mínima > 0), la época 0 ya
// no es un pase libre (C-06): «sin época» no es un token, y una
// escritura de pensamiento sin época se rechaza igual que una
// vieja. Sin cercado (mínima 0: Igor en modo script, sin cerebro
// al que relevar), la época 0 sigue valiendo.
func (a *Almacen) ComprobarEpoca(epoca uint64) error {
	minima := a.epocaMinima.Load()
	if epoca < minima {
		return fmt.Errorf("escritura rechazada: época %d vieja (mínima %d)", epoca, minima)
	}
	return nil
}

// ResultadoBusqueda es un hallazgo del índice de texto completo.
type ResultadoBusqueda struct {
	Clase string `json:"clase"` // mensaje | hecho | documento | nota
	Ref   string `json:"ref"`
	Texto string `json:"texto"`
}

// Indexar mete un texto en el índice FTS5 para encontrarlo después.
func (a *Almacen) Indexar(ctx context.Context, clase, ref, texto string) error {
	return a.escribir(ctx, func(db ejecutorSQL) error {
		return indexarEn(ctx, db, clase, ref, texto)
	})
}

// IndexarDocumento mete un documento de knowledge/ en el
// índice (M-02), con renovación: si el documento ya estaba,
// su texto viejo sale y entra el nuevo — reindexar al
// arrancar refleja la edición, no la duplica.
func (a *Almacen) IndexarDocumento(ctx context.Context, nombre, texto string) error {
	return a.escribir(ctx, func(db ejecutorSQL) error {
		if _, err := db.ExecContext(ctx,
			`DELETE FROM search_index WHERE kind = 'documento' AND ref_id = ?`, nombre); err != nil {
			return err
		}
		return indexarEn(ctx, db, "documento", nombre, texto)
	})
}

// IndexarNota guarda una nota de Igor en el índice, con
// clase propia: «nota». La nota no se renueva como el
// documento — cada nota es suya, con su referencia única
// y su sello dentro del texto —; una nota mala se extirpa
// por su frase, con la cirugía del reloj.
func (a *Almacen) IndexarNota(ctx context.Context, ref, texto string) error {
	return a.Indexar(ctx, "nota", ref, texto)
}

// indexarEn es el cuerpo de Indexar sobre una conexión dada: lo
// usan los encargos compuestos que ya corren dentro de la
// escritora (la escritora no puede pedirse a sí misma).
func indexarEn(ctx context.Context, db ejecutorSQL, clase, ref, texto string) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO search_index (kind, ref_id, content) VALUES (?, ?, ?)`,
		clase, ref, texto)
	return err
}

// Buscar consulta el índice FTS5 y devuelve los hallazgos
// por ORDEN DE AUTORIDAD antes que por rango de texto: los
// hechos pesan más que las notas, las notas más que los
// documentos, y los mensajes — la conversación, incluidas
// las respuestas del propio Igor — van últimos. Es la ley
// de la capa de memoria: una respuesta, acertada o no, no
// es conocimiento; si el rango de texto mandara solo, una
// negativa larga y repetida enterraría al hecho seco que
// la desmiente (visto en el campo el 2026-12-05 con la IP
// de la Surface: cuatro «no se conoce» del propio Igor
// rankeaban sobre el hecho que la trae). Dentro de cada
// clase manda el rango FTS de siempre.
// techoBusqueda acota cuántos hallazgos devuelve Buscar
// aunque el llamador pida más (la API pasa el limite de la
// query tal cual): sin techo, una petición se llevaba el
// índice entero con su contenido (rebanada 5 medias
// repasada, 2026-12-15).
const techoBusqueda = 100

func (a *Almacen) Buscar(ctx context.Context, consulta string, limite int) ([]ResultadoBusqueda, error) {
	if limite <= 0 {
		limite = 10
	}
	if limite > techoBusqueda {
		limite = techoBusqueda
	}
	consulta = strings.TrimSpace(consulta)
	if consulta == "" {
		return nil, nil
	}
	filas, err := a.db.QueryContext(ctx,
		`SELECT kind, ref_id, content FROM search_index WHERE search_index MATCH ?
		 ORDER BY CASE kind
		   WHEN 'hecho' THEN 0
		   WHEN 'nota' THEN 1
		   WHEN 'documento' THEN 2
		   ELSE 3
		 END, rank LIMIT ?`,
		consultaFTS(consulta), limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var salida []ResultadoBusqueda
	for filas.Next() {
		var r ResultadoBusqueda
		if err := filas.Scan(&r.Clase, &r.Ref, &r.Texto); err != nil {
			return nil, err
		}
		salida = append(salida, r)
	}
	return salida, filas.Err()
}

// consultaFTS convierte las palabras del usuario en una consulta FTS5
// segura: cada palabra como frase entre comillas, unidas por OR.
func consultaFTS(texto string) string {
	palabras := strings.Fields(texto)
	for i, p := range palabras {
		palabras[i] = `"` + strings.ReplaceAll(p, `"`, ``) + `"`
	}
	return strings.Join(palabras, " OR ")
}

// RegistrarOperacion deja constancia de una acción de herramienta:
// qué se hizo, si estaba autorizada y cómo salió. La bitácora de la
// base es el respaldo de la bitácora de texto.
func (a *Almacen) RegistrarOperacion(ctx context.Context, herramienta, accion string, autorizada bool, resultado string) error {
	aut := 0
	if autorizada {
		aut = 1
	}
	return a.escribir(ctx, func(db ejecutorSQL) error {
		// El asiento nace encadenado (X): dentro de la
		// misma escritura se lee la última huella y se
		// calcula la propia — la escritora única hace
		// que la cadena no tenga carreras.
		var previa string
		err := db.QueryRowContext(ctx,
			`SELECT huella FROM operations WHERE huella != '' ORDER BY id DESC LIMIT 1`).Scan(&previa)
		if err == sql.ErrNoRows {
			previa = genesisDiario
		} else if err != nil {
			return err
		}
		creada := ahora()
		huella := huellaOperacion(previa, herramienta, accion, autorizada, resultado, creada)
		_, err = db.ExecContext(ctx,
			`INSERT INTO operations (tool, action, authorized, result, created_at, previa, huella) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			herramienta, accion, aut, resultado, creada, previa, huella)
		return err
	})
}

// Salud comprueba que la base responde.
func (a *Almacen) Salud(ctx context.Context) error { return a.db.PingContext(ctx) }
