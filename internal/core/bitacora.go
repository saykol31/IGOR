// La bitácora de Igor: el registro de actividad. Lo que no se
// escribió, no pasó. Cada arranque, cada ciclo, cada decisión y cada
// error deja su línea con fecha, en el archivo y en la consola.
//
// Bajas familia 1 (2026-12-15): el mensaje se sanea a una
// sola línea (un título con salto no forja una línea de
// bitácora ni un ESC pinta la consola), el directorio nace
// 750 y el archivo 640 apretando el preexistente flojo, y
// el archivo rota a igor.log.1 al pasar el techo en vez de
// crecer sin cota.
package core

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"igor/internal/utilidades"
)

// techoBitacora es el tamaño al que igor.log rota a
// igor.log.1 (una generación: el registro viejo se pisa).
const techoBitacora = 10 << 20

// Bitácora escribe el registro de actividad de Igor.
type Bitacora struct {
	mu             sync.Mutex
	archivo        *os.File
	salida         io.Writer
	ruta           string
	limiteRotacion int64
}

// AbrirBitacora abre (o crea) el registro dentro de data/logs.
func AbrirBitacora(dirDatos string) (*Bitacora, error) {
	dir := filepath.Join(dirDatos, "logs")
	if err := utilidades.AsegurarDirectorioPrivado(dir); err != nil {
		return nil, fmt.Errorf("crear el directorio de registros: %w", err)
	}
	ruta := filepath.Join(dir, "igor.log")
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, fmt.Errorf("abrir la bitácora: %w", err)
	}
	if err := utilidades.ApretarArchivo(ruta, 0o640); err != nil {
		f.Close()
		return nil, fmt.Errorf("apretar la bitácora: %w", err)
	}
	return &Bitacora{
		archivo: f, salida: io.MultiWriter(os.Stderr, f),
		ruta: ruta, limiteRotacion: techoBitacora,
	}, nil
}

// BitacoraEnMemoria sirve para las pruebas: escribe solo a la salida dada.
func BitacoraEnMemoria(w io.Writer) *Bitacora {
	if w == nil {
		w = io.Discard
	}
	return &Bitacora{salida: w}
}

// rotarSiToca pasa igor.log a igor.log.1 y abre uno nuevo
// cuando el actual alcanzó el techo. Un fallo de rotación
// no pierde el registro: se sigue escribiendo en el viejo.
func (b *Bitacora) rotarSiToca() {
	if b.archivo == nil || b.ruta == "" || b.limiteRotacion <= 0 {
		return
	}
	info, err := b.archivo.Stat()
	if err != nil || info.Size() < b.limiteRotacion {
		return
	}
	b.archivo.Close()
	if err := os.Rename(b.ruta, b.ruta+".1"); err != nil {
		// Sin renombre no hay rotación: reabrir el mismo.
		f, err := os.OpenFile(b.ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
		if err == nil {
			b.archivo = f
			b.salida = io.MultiWriter(os.Stderr, f)
		}
		return
	}
	_ = utilidades.ApretarArchivo(b.ruta+".1", 0o640)
	f, err := os.OpenFile(b.ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		b.archivo = nil
		b.salida = os.Stderr
		return
	}
	b.archivo = f
	b.salida = io.MultiWriter(os.Stderr, f)
}

// escribir sella cada línea con desplazamiento de zona
// (-06:00): sin él, una línea leída en otra máquina no
// dice de qué reloj salió (bajas familia 3).
func (b *Bitacora) escribir(nivel, formato string, args ...any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rotarSiToca()
	mensaje := utilidades.SanearUnaLinea(fmt.Sprintf(formato, args...))
	linea := fmt.Sprintf("%s [%s] %s\n", time.Now().Format("2006-01-02 15:04:05 -07:00"), nivel, mensaje)
	fmt.Fprint(b.salida, linea)
	if b.archivo != nil {
		_ = b.archivo.Sync() // durable: lo que no se escribió, no pasó
	}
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
