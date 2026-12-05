// Búsqueda de archivos y duplicados: primero el informe, nunca el borrado directo.
package files

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"strings"
)

// maxEscaneo acota cualquier paseo por el árbol: un sentido con
// techo, como todo en esta casa.
const maxEscaneo = 20000

// pasear recorre el árbol del acceso desde su Rel, por el
// asa: el sistema no sigue enlaces fuera de la raíz abierta
// (U). Los caminos que entrega el paseo son relativos a la
// raíz, con «/».
func (a *Acceso) pasear(fn func(caminoFS string, d fs.DirEntry) error) error {
	return fs.WalkDir(a.Root.FS(), a.Rel, func(camino string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // un rincón ilegible no tumba el paseo
		}
		return fn(camino, d)
	})
}

// Buscar encuentra archivos cuyo nombre contiene el patrón
// (sin distinguir mayúsculas), hasta el límite dado. Las
// rutas devueltas son las reales, bajo la base del acceso.
func (a *Acceso) Buscar(patron string, limite int) ([]string, error) {
	if limite <= 0 {
		limite = 200
	}
	patron = strings.ToLower(patron)
	var hallados []string
	vistos := 0
	err := a.pasear(func(camino string, d fs.DirEntry) error {
		vistos++
		if vistos > maxEscaneo {
			return fs.SkipAll
		}
		if !d.IsDir() && strings.Contains(strings.ToLower(d.Name()), patron) {
			hallados = append(hallados, a.Mostrar(camino))
			if len(hallados) >= limite {
				return fs.SkipAll
			}
		}
		return nil
	})
	return hallados, err
}

// GrupoDuplicados es un conjunto de rutas con el mismo contenido.
type GrupoDuplicados struct {
	Tamano uint64   `json:"tamano"`
	Hash   string   `json:"hash"`
	Rutas  []string `json:"rutas"`
}

// Duplicados agrupa archivos idénticos: primero por tamaño (barato)
// y solo los de igual tamaño se confirman con SHA-256.
func (a *Acceso) Duplicados() ([]GrupoDuplicados, error) {
	porTamano := map[int64][]string{}
	vistos := 0
	err := a.pasear(func(camino string, d fs.DirEntry) error {
		vistos++
		if vistos > maxEscaneo {
			return fs.SkipAll
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() == 0 {
			return nil
		}
		porTamano[info.Size()] = append(porTamano[info.Size()], camino)
		return nil
	})
	if err != nil {
		return nil, err
	}
	var grupos []GrupoDuplicados
	for tamano, rutas := range porTamano {
		if len(rutas) < 2 {
			continue
		}
		porHash := map[string][]string{}
		for _, camino := range rutas {
			h, err := a.hashArchivo(camino)
			if err != nil {
				continue
			}
			porHash[h] = append(porHash[h], a.Mostrar(camino))
		}
		for h, rs := range porHash {
			if len(rs) >= 2 {
				grupos = append(grupos, GrupoDuplicados{Tamano: uint64(tamano), Hash: h, Rutas: rs})
			}
		}
	}
	return grupos, nil
}

// hashArchivo calcula el SHA-256 de un archivo abierto por
// el asa: lo que se lee es lo que la raíz abierta permite,
// no lo que una ruta re-comprobada prometa.
func (a *Acceso) hashArchivo(camino string) (string, error) {
	f, err := a.Root.Open(camino)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
