#!/usr/bin/env python3
# Parche: la pieza del dataset de Igor (primera ley).
#
# Igor empieza a guardar los ejemplos que un día entrenarán
# su adaptador: triples (petición, contexto, respuesta
# buena) en data/dataset.jsonl, una línea JSON por ejemplo,
# con el sistema (la identidad compuesta) que los gobernó.
#
# - memory.Dataset: el archivo y su disciplina — una sola
#   mano escribe (mutex), duplicados fuera por huella
#   (petición+respuesta), y la deduplicación sobrevive a
#   los reinicios porque AbrirDataset relee lo guardado.
# - Dos puertas, las dos SOLO de Esequiel (el criterio de
#   «buena» es suyo):
#     POST /dataset/marcar   — guarda el último intercambio
#       de su conversación como ejemplo (origen «marcada»).
#     POST /dataset/agregar  — guarda un ejemplo dictado
#       {peticion, contexto, respuesta} (origen
#       «correccion»): la respuesta buena que él dicta.
#     GET  /dataset          — cuántos ejemplos van.
# - El adaptador NO entra: esta pieza solo junta la leña.
#   Cuando haya dataset, el entrenamiento es otra pieza.
#
# Uso: python3 parche_dataset.py [raiz]
# Base: 1cf57fd (C-02 completo).
import sys
from pathlib import Path

RAIZ = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent

NUEVOS = {
    "internal/memory/dataset.go": '''package memory

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// El dataset de Igor: los ejemplos de los que un día saldrá
// su adaptador. La primera ley de la casa: lo que viaja
// entre motores no son los pesos, es el dataset — peticiones
// con su contexto y la respuesta BUENA, marcadas por
// Esequiel. Este archivo es esa memoria: JSONL en data/,
// una línea por ejemplo, para que cualquier herramienta de
// entrenamiento lo lea sin pedir permiso a SQLite.

// Ejemplo es un triple del dataset: lo que se pidió, el
// contexto que lo rodeaba y la respuesta que Esequiel juzgó
// buena, con el sistema (la identidad compuesta) que la
// gobernó — así el ejemplo se basta solo al entrenar.
type Ejemplo struct {
	Fecha     string `json:"fecha"`
	Quien     string `json:"quien"`
	Canal     string `json:"canal"`
	Origen    string `json:"origen"` // marcada | correccion
	Sistema   string `json:"sistema"`
	Peticion  string `json:"peticion"`
	Contexto  string `json:"contexto,omitempty"`
	Respuesta string `json:"respuesta"`
}

// huellaEjemplo identifica un ejemplo por su petición y su
// respuesta: el mismo intercambio marcado dos veces es un
// solo ejemplo.
func huellaEjemplo(e Ejemplo) string {
	suma := sha256.Sum256([]byte(e.Peticion + "\\x00" + e.Respuesta))
	return hex.EncodeToString(suma[:])
}

// Dataset es el archivo de ejemplos y su disciplina: una
// sola mano escribe a la vez y ningún ejemplo entra dos
// veces. Abrirlo relee lo ya guardado, así que la
// deduplicación sobrevive a los reinicios.
type Dataset struct {
	ruta   string
	mu     sync.Mutex
	vistos map[string]struct{}
	n      int
}

// AbrirDataset abre el dataset de la ruta. Si el archivo no
// existe todavía, el dataset nace vacío y el archivo se crea
// al primer ejemplo. Las líneas ilegibles se saltan: un
// corte a media escritura no tumba el arranque.
func AbrirDataset(ruta string) (*Dataset, error) {
	d := &Dataset{ruta: ruta, vistos: map[string]struct{}{}}
	f, err := os.Open(ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return d, nil
		}
		return nil, fmt.Errorf("abrir el dataset: %w", err)
	}
	defer f.Close()
	esc := bufio.NewScanner(f)
	esc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for esc.Scan() {
		var e Ejemplo
		if err := json.Unmarshal(esc.Bytes(), &e); err != nil {
			continue
		}
		d.vistos[huellaEjemplo(e)] = struct{}{}
		d.n++
	}
	if err := esc.Err(); err != nil {
		return nil, fmt.Errorf("leer el dataset: %w", err)
	}
	return d, nil
}

// Agregar anota un ejemplo al final del archivo. Devuelve
// false (sin error) si ese intercambio ya estaba: marcar lo
// mismo dos veces no duplica la leña.
func (d *Dataset) Agregar(e Ejemplo) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if e.Fecha == "" {
		e.Fecha = ahora()
	}
	h := huellaEjemplo(e)
	if _, ya := d.vistos[h]; ya {
		return false, nil
	}
	linea, err := json.Marshal(e)
	if err != nil {
		return false, fmt.Errorf("codificar el ejemplo: %w", err)
	}
	f, err := os.OpenFile(d.ruta, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, fmt.Errorf("abrir el dataset para escribir: %w", err)
	}
	if _, err := f.Write(append(linea, '\\n')); err != nil {
		f.Close()
		return false, fmt.Errorf("escribir el ejemplo: %w", err)
	}
	if err := f.Close(); err != nil {
		return false, fmt.Errorf("cerrar el dataset: %w", err)
	}
	d.vistos[h] = struct{}{}
	d.n++
	return true, nil
}

// Total dice cuántos ejemplos lleva el dataset.
func (d *Dataset) Total() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.n
}
''',
    "internal/memory/dataset_test.go": '''package memory

import (
	"bufio"
	"os"
	"path/filepath"
	"testing"
)

// La pieza del dataset: un ejemplo entra una sola vez, la
// deduplicación sobrevive a reabrir el archivo, y el JSONL
// queda legible línea a línea para el entrenamiento futuro.
func TestDatasetSinDuplicados(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatalf("abrir: %v", err)
	}
	e := Ejemplo{Quien: "esequiel", Canal: "api", Origen: "marcada",
		Sistema: "eres Igor", Peticion: "¿cómo está la casa?", Respuesta: "Todo en orden."}
	if ok, err := d.Agregar(e); err != nil || !ok {
		t.Fatalf("primer ejemplo: ok=%v err=%v", ok, err)
	}
	if ok, err := d.Agregar(e); err != nil || ok {
		t.Fatalf("duplicado: ok=%v err=%v (debía rechazarse sin error)", ok, err)
	}
	if d.Total() != 1 {
		t.Fatalf("total %d, se esperaba 1", d.Total())
	}

	// Reabrir: la huella sigue viva, el duplicado sigue fuera.
	d2, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	if d2.Total() != 1 {
		t.Fatalf("tras reabrir, total %d, se esperaba 1", d2.Total())
	}
	if ok, err := d2.Agregar(e); err != nil || ok {
		t.Fatalf("duplicado tras reabrir: ok=%v err=%v", ok, err)
	}
	e2 := e
	e2.Respuesta = "Todo en orden, amo."
	if ok, err := d2.Agregar(e2); err != nil || !ok {
		t.Fatalf("segundo ejemplo distinto: ok=%v err=%v", ok, err)
	}

	// El archivo: dos líneas, cada una un JSON completo.
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lineas := 0
	esc := bufio.NewScanner(f)
	esc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for esc.Scan() {
		lineas++
	}
	if lineas != 2 {
		t.Fatalf("el archivo tiene %d líneas, se esperaban 2", lineas)
	}
}
''',
}

PARES = {
    "internal/core/coordinator.go": [
        (
            """	avisador   monitor.Avisador
	muAvisador sync.RWMutex
}""",
            """	avisador   monitor.Avisador
	muAvisador sync.RWMutex

	// El dataset de ejemplos (la pieza del dataset): lo que
	// Esequiel marca como bueno queda guardado para el
	// adaptador del futuro. Se conecta al arrancar
	// (FijarDataset); sin él, marcar devuelve error.
	dataset *memory.Dataset
}""",
        ),
        (
            """// avisar entrega una alerta al difusor si está conectado: es""",
            """// FijarDataset conecta el dataset de ejemplos al
// coordinador: desde ahí, marcar un intercambio lo guarda.
func (c *Coordinador) FijarDataset(d *memory.Dataset) {
	c.dataset = d
}

// Dataset devuelve el dataset conectado (o nil).
func (c *Coordinador) Dataset() *memory.Dataset {
	return c.dataset
}

// MarcarParaDataset guarda en el dataset el último
// intercambio completo de la conversación de quien pide
// (la última petición y la respuesta que la cerró): es el
// gesto de Esequiel diciendo «esta respuesta es de las
// buenas». Devuelve el ejemplo y si de verdad se agregó
// (marcar dos veces el mismo intercambio no lo duplica).
func (c *Coordinador) MarcarParaDataset(ctx context.Context, canal, quien string) (memory.Ejemplo, bool, error) {
	if c.dataset == nil {
		return memory.Ejemplo{}, false, fmt.Errorf("el dataset no está conectado")
	}
	clave := canal + "|" + quien
	c.mu.Lock()
	convID, ok := c.conversaciones[clave]
	c.mu.Unlock()
	if !ok || convID == 0 {
		return memory.Ejemplo{}, false, fmt.Errorf("no hay conversación de %s en el canal %s que marcar", quien, canal)
	}
	msgs, err := c.memoria.UltimosMensajes(ctx, convID, 20)
	if err != nil {
		return memory.Ejemplo{}, false, err
	}
	// El último par usuario→igor, leído del final hacia atrás.
	var peticion, respuesta string
	for i := len(msgs) - 1; i >= 0; i-- {
		switch {
		case msgs[i].Papel == "igor" && respuesta == "":
			respuesta = msgs[i].Contenido
		case msgs[i].Papel == "usuario" && respuesta != "":
			peticion = msgs[i].Contenido
		}
		if peticion != "" {
			break
		}
	}
	if peticion == "" || respuesta == "" {
		return memory.Ejemplo{}, false, fmt.Errorf("la conversación no tiene un intercambio completo que marcar")
	}
	e := memory.Ejemplo{
		Quien: quien, Canal: canal, Origen: "marcada",
		Sistema: c.identidad, Peticion: peticion, Respuesta: respuesta,
	}
	agregado, err := c.dataset.Agregar(e)
	return e, agregado, err
}

// avisar entrega una alerta al difusor si está conectado: es""",
        ),
    ],
    "internal/core/igor.go": [
        (
            """	Memoria *memory.Almacen""",
            """	Memoria *memory.Almacen
	// Dataset es el archivo de ejemplos buenos (la pieza
	// del dataset): la leña del adaptador del futuro.
	Dataset *memory.Dataset""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """	ingerirConocimiento(context.Background(), mem, filepath.Join(cfg.BaseDir, "knowledge"), log)""",
            """	ingerirConocimiento(context.Background(), mem, filepath.Join(cfg.BaseDir, "knowledge"), log)

	// El dataset de ejemplos (la pieza del dataset): el
	// archivo donde lo que Esequiel marca como bueno se
	// guarda para el adaptador del futuro. Abrirlo relee lo
	// ya guardado: la deduplicación sobrevive a los
	// reinicios, y su cuenta se rinde al arrancar.
	ds, err := memory.AbrirDataset(filepath.Join(cfg.DirDatos(), "dataset.jsonl"))
	if err != nil {
		return nil, fmt.Errorf("abrir el dataset: %w", err)
	}
	if ds.Total() > 0 {
		log.Info("dataset: %d ejemplos guardados", ds.Total())
	}""",
        ),
        (
            """		Cfg: cfg, Log: log, Memoria: mem,""",
            """		Cfg: cfg, Log: log, Memoria: mem, Dataset: ds,""",
        ),
        (
            """	ig.Monitor = monitor.NuevoMonitor(log, ig.Salud, nil, 0)""",
            """	coordinador.FijarDataset(ds)
	ig.Monitor = monitor.NuevoMonitor(log, ig.Salud, nil, 0)""",
        ),
    ],
    "internal/api/routes.go": [
        (
            """	mux.HandleFunc("POST /aprobaciones", s.autenticar(s.manejarConceder))""",
            """	mux.HandleFunc("POST /aprobaciones", s.autenticar(s.manejarConceder))
	mux.HandleFunc("GET /dataset", s.autenticar(s.manejarDataset))
	mux.HandleFunc("POST /dataset/marcar", s.autenticar(s.manejarMarcarDataset))
	mux.HandleFunc("POST /dataset/agregar", s.autenticar(s.manejarAgregarDataset))""",
        ),
    ],
    "internal/api/handlers.go": [
        (
            """// manejarBuscar consulta el índice de la memoria.""",
            """// manejarDataset dice cuántos ejemplos buenos lleva el
// dataset: la leña juntada para el adaptador del futuro.
func (s *Servidor) manejarDataset(w http.ResponseWriter, r *http.Request) {
	total := 0
	if s.igor.Dataset != nil {
		total = s.igor.Dataset.Total()
	}
	escribirJSON(w, http.StatusOK, map[string]any{"total": total})
}

// manejarMarcarDataset guarda el último intercambio de la
// conversación de Esequiel como ejemplo bueno. Solo
// Esequiel marca: el criterio de «buena» es suyo, y sin su
// marca el dataset aprendería también de las malas.
func (s *Servidor) manejarMarcarDataset(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel marca ejemplos para el dataset")
		return
	}
	_, agregado, err := s.igor.Coordinador.MarcarParaDataset(r.Context(), "api", identidadDe(r))
	if err != nil {
		escribirError(w, http.StatusNotFound, err.Error())
		return
	}
	if !agregado {
		escribirError(w, http.StatusConflict, "ese intercambio ya está en el dataset")
		return
	}
	s.igor.Log.Evento("dataset", fmt.Sprintf("ejemplo marcado; total %d", s.igor.Dataset.Total()))
	escribirJSON(w, http.StatusCreated, map[string]any{"agregado": true, "total": s.igor.Dataset.Total()})
}

// manejarAgregarDataset guarda un ejemplo dictado por
// Esequiel: la petición y la respuesta BUENA tal como él la
// dicta (una corrección suya, no lo que Igor contestó). Solo
// Esequiel agrega, por la misma ley que el marcar.
func (s *Servidor) manejarAgregarDataset(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel agrega ejemplos al dataset")
		return
	}
	if s.igor.Dataset == nil {
		escribirError(w, http.StatusInternalServerError, "el dataset no está conectado")
		return
	}
	var entrada struct {
		Peticion  string `json:"peticion"`
		Contexto  string `json:"contexto"`
		Respuesta string `json:"respuesta"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	if entrada.Peticion == "" || entrada.Respuesta == "" {
		escribirError(w, http.StatusBadRequest, "un ejemplo necesita petición y respuesta")
		return
	}
	e := memory.Ejemplo{
		Quien: identidadDe(r), Canal: "api", Origen: "correccion",
		Sistema: s.igor.Coordinador.Identidad(), Peticion: entrada.Peticion,
		Contexto: entrada.Contexto, Respuesta: entrada.Respuesta,
	}
	agregado, err := s.igor.Dataset.Agregar(e)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !agregado {
		escribirError(w, http.StatusConflict, "ese ejemplo ya está en el dataset")
		return
	}
	s.igor.Log.Evento("dataset", fmt.Sprintf("ejemplo dictado; total %d", s.igor.Dataset.Total()))
	escribirJSON(w, http.StatusCreated, map[string]any{"agregado": true, "total": s.igor.Dataset.Total()})
}

// manejarBuscar consulta el índice de la memoria.""",
        ),
    ],
}

fallos = 0
for rel, contenido in NUEVOS.items():
    p = RAIZ / rel
    if p.exists():
        actual = p.read_bytes().decode("utf-8").replace("\r\n", "\n")
        if actual != contenido:
            print(f"FALLO {rel}: ya existe con otro contenido; no se toca.")
            fallos += 1
        else:
            print(f"OK {rel}: ya existía idéntico")
        continue
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_bytes(contenido.encode("utf-8"))
    print(f"OK {rel}: archivo nuevo")

for rel, pares in PARES.items():
    p = RAIZ / rel
    datos = p.read_bytes()
    crlf = b"\r\n" in datos
    texto = datos.decode("utf-8").replace("\r\n", "\n")
    for viejo, nuevo in pares:
        n = texto.count(viejo)
        if n != 1:
            print(f"FALLO {rel}: ancla encontrada {n} veces:\n---\n{viejo[:160]}...\n---")
            fallos += 1
            continue
        texto = texto.replace(viejo, nuevo, 1)
    if crlf:
        texto = texto.replace("\n", "\r\n")
    p.write_bytes(texto.encode("utf-8"))
    print(f"OK {rel}: {len(pares)} pares")

if fallos:
    print(f"\n{fallos} fallos: revisa antes de compilar.")
    sys.exit(1)
print("\nParche aplicado. Compila y corre la suite antes de commitear.")
