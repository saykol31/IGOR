package memory

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"

	"igor/internal/utilidades"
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

// huellaEjemplo identifica un ejemplo por su contenido
// entero de entrenamiento: sistema, contexto, petición y
// respuesta, cada campo con su longitud. El mismo
// intercambio marcado dos veces es un solo ejemplo; el
// mismo texto con otro contexto u otro sistema es otro
// ejemplo y no se descarta (bajas familia 9).
func huellaEjemplo(e Ejemplo) string {
	h := sha256.New()
	for _, campo := range []string{e.Sistema, e.Contexto, e.Peticion, e.Respuesta} {
		h.Write([]byte(strconv.Itoa(len(campo))))
		h.Write([]byte{':'})
		h.Write([]byte(campo))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// techoLineaDataset es el tamaño máximo de un ejemplo en
// una línea: el que el lector de AbrirDataset acepta. Sin
// techo al escribir, un ejemplo mayor entraba y dejaba el
// archivo ilegible al reabrir (bajas familia 8).
const techoLineaDataset = 4 * 1024 * 1024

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
	_ = utilidades.ApretarArchivo(ruta, 0o640)
	f, err := os.Open(ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return d, nil
		}
		return nil, fmt.Errorf("abrir el dataset: %w", err)
	}
	defer f.Close()
	lector := bufio.NewReader(f)
	for {
		linea, desbocada, err := leerLineaDataset(lector)
		if !desbocada && len(linea) > 0 {
			var e Ejemplo
			if err := json.Unmarshal(linea, &e); err == nil {
				d.vistos[huellaEjemplo(e)] = struct{}{}
				d.n++
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("leer el dataset: %w", err)
		}
	}
	return d, nil
}

// leerLineaDataset lee una línea con techo: la que lo pasa
// se descarta entera hasta su salto y se declara desbocada,
// para saltarla sin tumbar la apertura (una línea así solo
// puede venir de antes del techo al escribir).
func leerLineaDataset(lector *bufio.Reader) (linea []byte, desbocada bool, err error) {
	for {
		fragmento, err := lector.ReadSlice('\n')
		if !desbocada {
			// +2: el techo es del ejemplo, no del salto
			// (\n o \r\n) que lo cierra.
			if len(linea)+len(fragmento) > techoLineaDataset+2 {
				desbocada = true
				linea = nil
			} else {
				linea = append(linea, fragmento...)
			}
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		return linea, desbocada, err
	}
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
	if len(linea) > techoLineaDataset {
		return false, fmt.Errorf("ejemplo de %d bytes pasa el techo de %d: no se escribe, al reabrir sería ilegible",
			len(linea), techoLineaDataset)
	}
	if err := utilidades.AgregarDurable(d.ruta, linea, 0o640); err != nil {
		return false, fmt.Errorf("escribir el ejemplo: %w", err)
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
