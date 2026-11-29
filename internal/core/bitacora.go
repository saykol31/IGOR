// La bitácora de Igor: el registro de actividad. Lo que no se
// escribió, no pasó. Cada arranque, cada ciclo, cada decisión y cada
// error deja su línea con fecha, en el archivo y en la consola.
package core

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Bitácora escribe el registro de actividad de Igor.
type Bitacora struct {
	mu      sync.Mutex
	archivo *os.File
	salida  io.Writer
}

// AbrirBitacora abre (o crea) el registro dentro de data/logs.
func AbrirBitacora(dirDatos string) (*Bitacora, error) {
	dir := filepath.Join(dirDatos, "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("crear el directorio de registros: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "igor.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("abrir la bitácora: %w", err)
	}
	return &Bitacora{archivo: f, salida: io.MultiWriter(os.Stderr, f)}, nil
}

// BitacoraEnMemoria sirve para las pruebas: escribe solo a la salida dada.
func BitacoraEnMemoria(w io.Writer) *Bitacora {
	if w == nil {
		w = io.Discard
	}
	return &Bitacora{salida: w}
}

func (b *Bitacora) escribir(nivel, formato string, args ...any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	linea := fmt.Sprintf("%s [%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), nivel, fmt.Sprintf(formato, args...))
	fmt.Fprint(b.salida, linea)
}

// Info anota un hecho normal del servicio.
func (b *Bitacora) Info(formato string, args ...any) { b.escribir("info", formato, args...) }

// Aviso anota algo que merece atención sin ser un fallo.
func (b *Bitacora) Aviso(formato string, args ...any) { b.escribir("aviso", formato, args...) }

// Error anota un fallo, con su causa.
func (b *Bitacora) Error(formato string, args ...any) { b.escribir("error", formato, args...) }

// Evento anota un paso del ciclo o una acción con nombre propio.
func (b *Bitacora) Evento(tipo, detalle string) {
	b.escribir("evento", "%s — %s", tipo, detalle)
}

// Cerrar cierra el archivo de la bitácora.
func (b *Bitacora) Cerrar() error {
	if b.archivo != nil {
		return b.archivo.Close()
	}
	return nil
}
