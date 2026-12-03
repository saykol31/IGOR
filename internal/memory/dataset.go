package memory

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
	suma := sha256.Sum256([]byte(e.Peticion + "\x00" + e.Respuesta))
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
	if _, err := f.Write(append(linea, '\n')); err != nil {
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
