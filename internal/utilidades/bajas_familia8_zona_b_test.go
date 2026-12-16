package utilidades

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Familia 8 zona B: escritores concurrentes sobre el mismo
// archivo de líneas no se pegan ni se parten: cada línea
// aterriza entera y una sola vez, también tras una rasgada.
func TestAgregarDurableEscritoresConcurrentesFamilia8(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "lineas.jsonl")
	if err := os.WriteFile(ruta, []byte("rasgada"), 0o644); err != nil {
		t.Fatal(err)
	}
	const escritores, porEscritor = 8, 25
	var wg sync.WaitGroup
	errores := make(chan error, escritores*porEscritor)
	for e := 0; e < escritores; e++ {
		wg.Add(1)
		go func(e int) {
			defer wg.Done()
			for i := 0; i < porEscritor; i++ {
				linea := fmt.Sprintf("escritor-%d-linea-%d", e, i)
				if err := AgregarDurable(ruta, []byte(linea), 0o640); err != nil {
					errores <- err
				}
			}
		}(e)
	}
	wg.Wait()
	close(errores)
	for err := range errores {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSuffix(string(crudo), "\n"), "\n")
	if len(lineas) != 1+escritores*porEscritor {
		t.Fatalf("líneas: %d, esperaba %d; muestra: %q",
			len(lineas), 1+escritores*porEscritor, lineas[:min(5, len(lineas))])
	}
	vistas := map[string]int{}
	for _, l := range lineas {
		if l == "" {
			t.Fatalf("línea vacía entre escritores: %q", crudo)
		}
		vistas[l]++
	}
	if vistas["rasgada"] != 1 {
		t.Fatalf("la rasgada aparece %d veces", vistas["rasgada"])
	}
	for e := 0; e < escritores; e++ {
		for i := 0; i < porEscritor; i++ {
			linea := fmt.Sprintf("escritor-%d-linea-%d", e, i)
			if vistas[linea] != 1 {
				t.Fatalf("%q aparece %d veces", linea, vistas[linea])
			}
		}
	}
}

// Familia 8 zona B: si el fsync del directorio falla, el
// error llega sin la línea aplicada: el reintento no duplica.
func TestAgregarDurableFsyncDirectorioSinEfectoFamilia8(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "lineas.jsonl")
	original := sincronizarDirectorio
	sincronizarDirectorio = func(dir string) error {
		return errors.New("fsync de directorio caído")
	}
	err := AgregarDurable(ruta, []byte("linea-unica"), 0o640)
	sincronizarDirectorio = original
	if err == nil {
		t.Fatal("con el fsync de directorio caído debe dar error")
	}
	if crudo, _ := os.ReadFile(ruta); strings.Contains(string(crudo), "linea-unica") {
		t.Fatalf("error con efecto ya aplicado: %q", crudo)
	}
	if err := AgregarDurable(ruta, []byte("linea-unica"), 0o640); err != nil {
		t.Fatal(err)
	}
	crudo, _ := os.ReadFile(ruta)
	if n := strings.Count(string(crudo), "linea-unica"); n != 1 {
		t.Fatalf("el reintento dejó la línea %d veces: %q", n, crudo)
	}
}
