// Búsqueda de archivos y duplicados: primero el informe, nunca el borrado directo.
package files

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// maxEscaneo acota cualquier paseo por el árbol: un sentido con
// techo, como todo en esta casa.
const maxEscaneo = 20000

// Buscar encuentra archivos cuyo nombre contiene el patrón
// (sin distinguir mayúsculas), hasta el límite dado.
func Buscar(raiz, patron string, limite int) ([]string, error) {
	if limite <= 0 {
		limite = 200
	}
	patron = strings.ToLower(patron)
	var hallados []string
	vistos := 0
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // un rincón ilegible no tumba la búsqueda
		}
		vistos++
		if vistos > maxEscaneo {
			return filepath.SkipAll
		}
		if !d.IsDir() && strings.Contains(strings.ToLower(d.Name()), patron) {
			hallados = append(hallados, ruta)
			if len(hallados) >= limite {
				return filepath.SkipAll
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
func Duplicados(raiz string) ([]GrupoDuplicados, error) {
	porTamano := map[int64][]string{}
	vistos := 0
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		vistos++
		if vistos > maxEscaneo {
			return filepath.SkipAll
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() == 0 {
			return nil
		}
		porTamano[info.Size()] = append(porTamano[info.Size()], ruta)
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
		for _, ruta := range rutas {
			h, err := hashArchivo(ruta)
			if err != nil {
				continue
			}
			porHash[h] = append(porHash[h], ruta)
		}
		for h, rs := range porHash {
			if len(rs) >= 2 {
				grupos = append(grupos, GrupoDuplicados{Tamano: uint64(tamano), Hash: h, Rutas: rs})
			}
		}
	}
	return grupos, nil
}

// hashArchivo calcula el SHA-256 de un archivo.
func hashArchivo(ruta string) (string, error) {
	f, err := os.Open(ruta)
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
