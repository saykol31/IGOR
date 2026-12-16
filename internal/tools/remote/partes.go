// Andamiaje común de los partes del recolector (rebanada 1
// helpers, 2026-12-15): nombre, lista blanca, listado y
// lectura — una sola copia; cada tipo queda como envoltorio.
// El nombre entra en un comando remoto: la lista blanca es
// la única puerta (R-3).
package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// nombreParte construye el nombre desde la fecha RFC3339 del
// parte, en su hora de pared. Fecha que no parsea: nombre
// vacío, que falla visible al escribir — antes salía un
// nombre que el propio validador rechazaba y listarPartes
// jamás veía el parte (bajas familia 3, 2026-12-15).
func nombreParte(prefijo, fecha string) string {
	t, err := time.Parse(time.RFC3339, fecha)
	if err != nil {
		return ""
	}
	return prefijo + t.Format("20060102-150405") + ".json"
}

func nombreParteValido(prefijo, nombre string) bool {
	const sufijo = ".json"
	if !strings.HasPrefix(nombre, prefijo) || !strings.HasSuffix(nombre, sufijo) {
		return false
	}
	cuerpo := strings.TrimSuffix(strings.TrimPrefix(nombre, prefijo), sufijo)
	if len(cuerpo) != 15 || cuerpo[8] != '-' {
		return false
	}
	for i := 0; i < len(cuerpo); i++ {
		if i == 8 {
			continue
		}
		if cuerpo[i] < '0' || cuerpo[i] > '9' {
			return false
		}
	}
	// Fecha posible, no solo dígitos: mes 13, 30 de febrero u
	// hora 24 no nombran ningún parte (bajas familia 3). El
	// reformateo caza lo que Parse normalizaría (segundo 60).
	t, err := time.Parse("20060102-150405", cuerpo)
	return err == nil && t.Format("20060102-150405") == cuerpo
}

func (b *Brazo) listarPartes(ctx context.Context, valido func(string) bool) ([]string, error) {
	var nombres []string
	if b.Local {
		entradas, err := os.ReadDir(b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, e := range entradas {
			if valido(e.Name()) {
				nombres = append(nombres, e.Name())
			}
		}
	} else {
		salida, err := b.EjecutarSSH(ctx, "ls -1 "+comillar(b.DirInstantaneas))
		if err != nil {
			return nil, err
		}
		for _, linea := range strings.Split(salida, "\n") {
			linea = strings.TrimSpace(linea)
			if valido(linea) {
				nombres = append(nombres, linea)
			}
		}
	}
	sort.Strings(nombres)
	return nombres, nil
}

// leerParte lee y decodifica un parte por nombre ya validado
// (o fijo, como el vigente): disco si local, SSH si remoto.
func leerParte[T any](b *Brazo, ctx context.Context, nombre, ilegible string) (T, error) {
	var cero T
	var crudo []byte
	var err error
	if filepath.Base(nombre) != nombre {
		return cero, fmt.Errorf("nombre de parte inválido: %s", nombre)
	}
	if b.Local {
		// Cercado con os.Root: no sigue un symlink que
		// salga del directorio de partes.
		var raiz *os.Root
		raiz, err = os.OpenRoot(b.DirInstantaneas)
		if err == nil {
			var f *os.File
			f, err = raiz.Open(nombre)
			if err == nil {
				crudo, err = io.ReadAll(io.LimitReader(f, (16<<20)+1))
				_ = f.Close()
			}
			_ = raiz.Close()
		}
	} else {
		var salida string
		salida, err = b.EjecutarSSH(ctx, comandoLeerParte(b.DirInstantaneas, nombre))
		crudo = []byte(salida)
	}
	if err != nil {
		return cero, err
	}
	if len(crudo) > 16<<20 {
		return cero, fmt.Errorf("%s demasiado largo", ilegible)
	}
	var parte T
	dec := json.NewDecoder(bytes.NewReader(crudo))
	// Sin DisallowUnknownFields a propósito (bajas familia 3,
	// 2026-12-15): el recolector puede ir por delante de Igor
	// y un campo aditivo nuevo no debe romper la lectura. Lo
	// estricto queda en Validar —versión mayor que la
	// soportada, tipos, cuentas, rangos y cotas— y en la
	// basura tras el cierre, abajo. Ver contrato.VersionContrato.
	if err := dec.Decode(&parte); err != nil {
		return cero, fmt.Errorf("%s ilegible: %w", ilegible, err)
	}
	// dec.More() no ve un «]» o «}» suelto tras el parte.
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		return cero, fmt.Errorf("%s ilegible: JSON extra tras el parte", ilegible)
	}
	if v, ok := any(parte).(interface{ Validar() error }); ok {
		if err := v.Validar(); err != nil {
			return cero, fmt.Errorf("%s inválido: %w", ilegible, err)
		}
	}
	return parte, nil
}

// comandoLeerParte cerca la lectura remota igual que
// os.Root la local: resuelto el symlink con realpath,
// el parte debe quedar dentro del directorio de
// partes; fuera, error sin leer nada.
func comandoLeerParte(dir, nombre string) string {
	return "d=$(realpath -- " + comillar(dir) + ") && " +
		"f=$(realpath -- " + comillar(dir+"/"+nombre) + ") && " +
		`p=$d/; [ "$d" = / ] && p=/; ` +
		`case "$f" in "$p"*) cat -- "$f" ;; ` +
		`*) echo "parte fuera del directorio de partes" >&2; exit 1 ;; esac`
}

// leerParteNombrado valida el nombre contra su lista blanca
// antes de leer: ningún texto libre llega al intérprete.
func leerParteNombrado[T any](b *Brazo, ctx context.Context, nombre string, valido func(string) bool, tipo, ilegible string) (T, error) {
	var cero T
	if !valido(nombre) {
		return cero, fmt.Errorf("nombre de %s no válido: %s", tipo, nombre)
	}
	return leerParte[T](b, ctx, nombre, ilegible)
}
