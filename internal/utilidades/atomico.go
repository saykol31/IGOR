// Persistencia atómica y durable (rebanada 7 de medias,
// 2026-12-15): un corte de luz no deja archivos a medias ni
// líneas pegadas. Temporal en el mismo directorio, fsync del
// archivo, renombre y fsync del directorio: o está el viejo
// entero o el nuevo entero.
package utilidades

import (
	"os"
	"path/filepath"
	"sync"
)

// EscribirAtomico sustituye ruta por datos sin ventana de
// archivo rasgado. El directorio debe existir: no se crea a
// ciegas, quien llama decide dónde vive su parte.
func EscribirAtomico(ruta string, datos []byte, perm os.FileMode) error {
	return escribirAtomico(ruta, datos, perm, nil)
}

// EscribirAtomicoConGrupo es EscribirAtomico dejando el
// archivo con el grupo dado: el recolector corre como
// root en la Legion y su parte 640 nace para que el
// brazo (cuenta igor, grupo del directorio de salida)
// lo lea — con grupo root el brazo quedaba fuera y
// /salud declaraba todo desconocido (campo 2026-12-15).
// Si el grupo no se puede asignar se falla antes del
// renombre y el original queda intacto.
func EscribirAtomicoConGrupo(ruta string, datos []byte, perm os.FileMode, gid int) error {
	return escribirAtomico(ruta, datos, perm, &gid)
}

func escribirAtomico(ruta string, datos []byte, perm os.FileMode, gid *int) error {
	dir := filepath.Dir(ruta)
	// Si el archivo ya existe, su permiso estrecho manda:
	// sustituir no ensancha (un 600 no sale 640 porque quien
	// llama pidió 640) y su dueño/ACL se preservan. Un
	// enlace simbólico se sustituye a sí mismo, sin seguirlo.
	permFinal := perm
	preservar := false
	if info, err := os.Lstat(ruta); err == nil && info.Mode().IsRegular() {
		permFinal = perm & info.Mode().Perm()
		preservar = true
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	nombreTmp := tmp.Name()
	defer os.Remove(nombreTmp)
	if _, err := tmp.Write(datos); err != nil {
		tmp.Close()
		return err
	}
	if preservar {
		if err := preservarDuenoYAtributos(ruta, tmp); err != nil {
			tmp.Close()
			return err
		}
	}
	if gid != nil {
		if err := tmp.Chown(-1, *gid); err != nil {
			tmp.Close()
			return err
		}
	}
	if err := tmp.Chmod(permFinal); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(nombreTmp, ruta); err != nil {
		return err
	}
	return sincronizarDirectorio(dir)
}

// muAgregarDurable serializa a los escritores de líneas
// dentro del proceso; el flock del archivo hace lo mismo
// entre procesos (familia 8). Sin cerrojo, dos escritores
// veían la misma cola rasgada y sus separadores, líneas y
// saltos se pegaban entre sí.
var muAgregarDurable sync.Mutex

// AgregarDurable añade una línea a un archivo de líneas
// (JSONL, diario) con fsync. Si la última línea quedó
// rasgada por un corte (sin \n), la nueva nace en línea
// propia en vez de pegarse a la rasgada y perderse con ella.
func AgregarDurable(ruta string, linea []byte, perm os.FileMode) error {
	muAgregarDurable.Lock()
	defer muAgregarDurable.Unlock()
	f, err := os.OpenFile(ruta, os.O_APPEND|os.O_CREATE|os.O_RDWR, perm)
	if err != nil {
		return err
	}
	defer f.Close()
	desbloquear, err := bloquearArchivo(f)
	if err != nil {
		return err
	}
	defer desbloquear()
	// La entrada de directorio se sincroniza ANTES de
	// escribir la línea: si el archivo nació en esta llamada
	// queda durable, y si el fsync falla el error llega sin
	// efecto aplicado — el reintento no duplica la línea
	// (familia 8; antes el error venía con la línea puesta).
	if err := sincronizarDirectorio(filepath.Dir(ruta)); err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	// Un archivo preexistente flojo se aprieta al techo de
	// quien llama: agregar no deja el dataset en 666 porque
	// nació así.
	if destino := info.Mode().Perm() & perm; destino != info.Mode().Perm() {
		if err := f.Chmod(destino); err != nil {
			return err
		}
	}
	// Separador, línea y salto viajan en una sola escritura.
	var datos []byte
	if info.Size() > 0 {
		ultimo := make([]byte, 1)
		if _, err := f.ReadAt(ultimo, info.Size()-1); err != nil {
			return err
		}
		if ultimo[0] != '\n' {
			datos = append(datos, '\n')
		}
	}
	datos = append(datos, linea...)
	if len(linea) == 0 || linea[len(linea)-1] != '\n' {
		datos = append(datos, '\n')
	}
	for len(datos) > 0 {
		n, err := f.Write(datos)
		if err != nil {
			return err
		}
		datos = datos[n:]
	}
	return f.Sync()
}

// sincronizarDirectorio es la costura del fsync de
// directorio: las pruebas cuentan las sincronizaciones.
var sincronizarDirectorio = sincronizarDir

func sincronizarDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
