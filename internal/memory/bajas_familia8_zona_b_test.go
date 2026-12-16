package memory

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// Familia 8 zona B: FijarDiario escribe la carpeta con llave
// y anotarEnDiario la lee con la misma.
func TestFijarDiarioContraAnotarFamilia8(t *testing.T) {
	a := &Almacen{}
	// Un archivo donde iría la carpeta: anotar lee la ruta,
	// AsegurarDirectorioPrivado falla y no escribe nada.
	noEsDir := filepath.Join(t.TempDir(), "no-es-dir")
	if err := os.WriteFile(noEsDir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				a.FijarDiario(noEsDir)
				a.FijarDiario("")
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				a.anotarEnDiario("tema", "hecho", "prueba")
			}
		}()
	}
	wg.Wait()
}
