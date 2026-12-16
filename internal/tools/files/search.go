// Búsqueda de archivos y duplicados: primero el informe, nunca el borrado directo.
package files

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"
	"syscall"
)

// maxEscaneo acota cualquier paseo por el árbol: un sentido con
// techo, como todo en esta casa.
const maxEscaneo = 20000

// Techos de resultado (repasada 2026-12-15): el límite que pide
// el llamador no manda sobre el tamaño del informe. Al tocar el
// techo se declara truncado; nunca se devuelve el árbol entero.
const (
	maxResultadosBusqueda = 1000
	maxGruposDuplicados   = 200
)

// pasear recorre el árbol del acceso desde su Rel, por el
// asa: el sistema no sigue enlaces fuera de la raíz abierta
// (U). Los caminos que entrega el paseo son relativos a la
// raíz, con «/». Un error en la raíz misma es error (alta
// 27: pasear lo inexistente no es «0 archivos»); un rincón
// ilegible se cuenta y el paseo sigue, pero el conteo vuelve
// para declararse, no se traga.
func (a *Acceso) pasear(fn func(caminoFS string, d fs.DirEntry) error) (int, error) {
	ilegibles := 0
	err := fs.WalkDir(a.Root.FS(), a.Rel, func(camino string, d fs.DirEntry, err error) error {
		if err != nil {
			if camino == a.Rel {
				return err
			}
			ilegibles++
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		return fn(camino, d)
	})
	return ilegibles, err
}

// ResultadoBusqueda es lo hallado con su honestidad: si el
// paseo se detuvo en el límite o en el techo, Truncado lo
// declara; los rincones ilegibles se cuentan.
type ResultadoBusqueda struct {
	Rutas     []string `json:"rutas"`
	Truncado  bool     `json:"truncado,omitempty"`
	Ilegibles int      `json:"ilegibles,omitempty"`
}

// Buscar encuentra archivos cuyo nombre contiene el patrón
// (sin distinguir mayúsculas), hasta el límite dado. Las
// rutas devueltas son las reales, bajo la base del acceso.
// El patrón vacío es error: casaría con todo. Un enlace cuyo
// destino no existe o escapa de la raíz no sale como hallazgo
// y se cuenta ilegible; el enlace a un directorio no sale
// como archivo. Llegar justo al límite no trunca: truncado es
// que quede otro hallazgo sin mirar (o el techo de escaneo).
func (a *Acceso) Buscar(patron string, limite int) (ResultadoBusqueda, error) {
	if patron == "" {
		return ResultadoBusqueda{}, fmt.Errorf("patrón de búsqueda vacío")
	}
	if limite <= 0 {
		limite = 200
	}
	if limite > maxResultadosBusqueda {
		limite = maxResultadosBusqueda
	}
	patron = strings.ToLower(patron)
	res := ResultadoBusqueda{Rutas: []string{}}
	vistos := 0
	ilegibles, err := a.pasear(func(camino string, d fs.DirEntry) error {
		vistos++
		if vistos > maxEscaneo {
			res.Truncado = true
			return fs.SkipAll
		}
		if d.IsDir() || !strings.Contains(strings.ToLower(d.Name()), patron) {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			info, err := a.Root.Stat(camino)
			if err != nil {
				// Enlace roto o que escapa de la raíz:
				// no es un hallazgo, y se cuenta.
				res.Ilegibles++
				return nil
			}
			if info.IsDir() {
				return nil
			}
		}
		if len(res.Rutas) >= limite {
			// Hay un hallazgo más allá del límite: eso
			// sí es truncar, y se declara (alta 27).
			res.Truncado = true
			return fs.SkipAll
		}
		res.Rutas = append(res.Rutas, a.Mostrar(camino))
		return nil
	})
	res.Ilegibles += ilegibles
	if err != nil {
		return ResultadoBusqueda{}, err
	}
	return res, nil
}

// GrupoDuplicados es un conjunto de rutas con el mismo
// contenido en inodos distintos. Recuperable es hasta lo que
// liberarían los inodos de más según lo ASIGNADO en disco,
// no el tamaño lógico: un sparse no libera sus huecos, y
// los hardlinks al mismo inodo no liberan nada al borrar una
// ruta (alta 28). Es un «hasta»: con extents compartidos
// (reflink) lo liberado puede ser menos, porque los bloques
// compartidos siguen referenciados por la copia que quede.
type GrupoDuplicados struct {
	Tamano      uint64   `json:"tamano"`
	Hash        string   `json:"hash"`
	Rutas       []string `json:"rutas"`
	Inodos      int      `json:"inodos"`
	Recuperable uint64   `json:"recuperable"`
}

// ResultadoDuplicados trae los grupos con su honestidad:
// truncado, ilegibles, omitidos no-regulares, vacíos
// omitidos y cambiados durante el escaneo, declarados.
type ResultadoDuplicados struct {
	Grupos         []GrupoDuplicados `json:"grupos"`
	Truncado       bool              `json:"truncado,omitempty"`
	Ilegibles      int               `json:"ilegibles,omitempty"`
	Omitidos       int               `json:"omitidos_no_regulares,omitempty"`
	VaciosOmitidos int               `json:"vacios_omitidos,omitempty"`
	Cambiados      int               `json:"cambiados,omitempty"`
}

type candidatoDuplicado struct {
	camino string
	info   fs.FileInfo
}

// claveInodo identifica el archivo real tras la ruta:
// dispositivo e inodo. Sin esa ficha, la ruta misma hace de
// clave única.
func claveInodo(camino string, info fs.FileInfo) string {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return fmt.Sprintf("%d:%d", st.Dev, st.Ino)
	}
	return "ruta:" + camino
}

// Duplicados agrupa archivos idénticos: primero por tamaño
// (barato) y solo los de igual tamaño se confirman con
// SHA-256. Solo archivos regulares (alta 28): enlaces,
// FIFO, dispositivos y sockets se omiten contados — abrir
// un FIFO colgaba el informe —, y el grupo exige inodos
// distintos. Los de cero bytes se omiten contados (nada
// recuperable), y el que cambió entre el paseo y el hash no
// se agrupa: su grupo mentiría sobre tamaño y contenido.
func (a *Acceso) Duplicados() (ResultadoDuplicados, error) {
	porTamano := map[int64][]candidatoDuplicado{}
	vistos := 0
	res := ResultadoDuplicados{Grupos: []GrupoDuplicados{}}
	ilegibles, err := a.pasear(func(camino string, d fs.DirEntry) error {
		vistos++
		if vistos > maxEscaneo {
			res.Truncado = true
			return fs.SkipAll
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			res.Ilegibles++
			return nil
		}
		if !info.Mode().IsRegular() {
			res.Omitidos++
			return nil
		}
		if info.Size() == 0 {
			res.VaciosOmitidos++
			return nil
		}
		porTamano[info.Size()] = append(porTamano[info.Size()], candidatoDuplicado{camino, info})
		return nil
	})
	res.Ilegibles += ilegibles
	if err != nil {
		return ResultadoDuplicados{}, err
	}
	for tamano, candidatos := range porTamano {
		if len(candidatos) < 2 {
			continue
		}
		type grupoHash struct {
			rutas  []string
			inodos map[string]uint64 // clave de inodo -> bytes asignados
		}
		porHash := map[string]*grupoHash{}
		for _, cand := range candidatos {
			h, info, err := a.hashArchivo(cand.camino, cand.info)
			if err != nil {
				if errors.Is(err, errArchivoCambiado) || errors.Is(err, fs.ErrNotExist) {
					res.Cambiados++
				} else {
					res.Ilegibles++
				}
				continue
			}
			g := porHash[h]
			if g == nil {
				g = &grupoHash{inodos: map[string]uint64{}}
				porHash[h] = g
			}
			g.rutas = append(g.rutas, a.Mostrar(cand.camino))
			g.inodos[claveInodo(cand.camino, info)] = asignadoDe(info, tamano)
		}
		for h, g := range porHash {
			if len(g.inodos) < 2 {
				continue
			}
			sort.Strings(g.rutas)
			if len(g.rutas) > maxResultadosBusqueda {
				g.rutas = g.rutas[:maxResultadosBusqueda]
				res.Truncado = true
			}
			// Hasta lo asignado a los inodos de más,
			// quedándose con el que menos ocupa: un
			// sparse aporta cero, no su tamaño lógico.
			var suma, minimo uint64
			primero := true
			for _, asignado := range g.inodos {
				suma += asignado
				if primero || asignado < minimo {
					minimo = asignado
					primero = false
				}
			}
			res.Grupos = append(res.Grupos, GrupoDuplicados{
				Tamano:      uint64(tamano),
				Hash:        h,
				Rutas:       g.rutas,
				Inodos:      len(g.inodos),
				Recuperable: suma - minimo,
			})
		}
	}
	// El recorte es por recuperable, no por orden de hash:
	// si hay que dejar grupos fuera, que sean los que menos
	// liberan. Desempate determinista por tamaño y hash.
	sort.Slice(res.Grupos, func(i, j int) bool {
		if res.Grupos[i].Recuperable != res.Grupos[j].Recuperable {
			return res.Grupos[i].Recuperable > res.Grupos[j].Recuperable
		}
		if res.Grupos[i].Tamano != res.Grupos[j].Tamano {
			return res.Grupos[i].Tamano > res.Grupos[j].Tamano
		}
		return res.Grupos[i].Hash < res.Grupos[j].Hash
	})
	if len(res.Grupos) > maxGruposDuplicados {
		res.Grupos = res.Grupos[:maxGruposDuplicados]
		res.Truncado = true
	}
	return res, nil
}

// asignadoDe es lo que el inodo ocupa de verdad en disco
// (bloques de 512), sin pasar del tamaño lógico: un sparse
// ocupa menos que su tamaño y un archivo pequeño no libera
// más que su contenido a efectos de este informe. Sin ficha
// de bloques se declara el tamaño lógico.
func asignadoDe(info fs.FileInfo, tamano int64) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Blocks >= 0 {
		asignado := uint64(st.Blocks) * 512
		if asignado > uint64(tamano) {
			return uint64(tamano)
		}
		return asignado
	}
	return uint64(tamano)
}

// errArchivoCambiado marca el archivo que ya no es el que el
// paseo vio: agruparlo mentiría.
var errArchivoCambiado = errors.New("el archivo cambió durante el escaneo")

// hashArchivo calcula el SHA-256 de un archivo abierto por
// el asa: lo que se lee es lo que la raíz abierta permite,
// no lo que una ruta re-comprobada prometa. Se abre sin
// bloquear y se exige regular ya abierto: si entre el paseo
// y la apertura la ruta se volvió un FIFO, no cuelga. Y se
// exige que siga siendo el archivo que el paseo vio — mismo
// inodo, tamaño y modificación, y los bytes leídos son el
// tamaño —: si cambió antes o durante la lectura, el hash
// no vale para el grupo y se declara cambiado.
func (a *Acceso) hashArchivo(camino string, esperado fs.FileInfo) (string, fs.FileInfo, error) {
	f, err := a.Root.OpenFile(camino, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", nil, err
	}
	if !info.Mode().IsRegular() {
		return "", nil, fmt.Errorf("%w: ya no es regular: %s", errArchivoCambiado, camino)
	}
	if info.Size() != esperado.Size() ||
		!info.ModTime().Equal(esperado.ModTime()) ||
		claveInodo(camino, info) != claveInodo(camino, esperado) {
		return "", nil, fmt.Errorf("%w: %s", errArchivoCambiado, camino)
	}
	h := sha256.New()
	leidos, err := io.Copy(h, f)
	if err != nil {
		return "", nil, err
	}
	if leidos != esperado.Size() {
		return "", nil, fmt.Errorf("%w: cambió al leerlo: %s", errArchivoCambiado, camino)
	}
	despues, err := f.Stat()
	if err != nil {
		return "", nil, err
	}
	if despues.Size() != info.Size() ||
		!despues.ModTime().Equal(info.ModTime()) ||
		claveInodo(camino, despues) != claveInodo(camino, info) {
		return "", nil, fmt.Errorf("%w: cambió al leerlo: %s", errArchivoCambiado, camino)
	}
	return hex.EncodeToString(h.Sum(nil)), info, nil
}
