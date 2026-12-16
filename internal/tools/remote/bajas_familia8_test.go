package remote

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

// Familia 8: Stdout y Stderr comparten el bufferTope y
// os/exec los copia en goroutines distintas: escribir en
// ambos a la vez no debe correr ni perder líneas.
func TestSalidaConTopeStdoutStderrConcurrentesFamilia8(t *testing.T) {
	cmd := exec.Command("sh", "-c",
		"i=0; while [ $i -lt 3000 ]; do echo salida-$i; echo error-$i >&2; i=$((i+1)); done")
	salida, err := salidaConTope(cmd, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(salida, "salida-"); n != 3000 {
		t.Fatalf("líneas de stdout: %d, esperaba 3000", n)
	}
	if n := strings.Count(salida, "error-"); n != 3000 {
		t.Fatalf("líneas de stderr: %d, esperaba 3000", n)
	}
}

// Familia 8: el bufferTope en sí aguanta escritores
// concurrentes (stdout y stderr) sin correr ni perder.
func TestBufferTopeEscritoresConcurrentesFamilia8(t *testing.T) {
	buf := bufferTope{cancelar: func() {}}
	var wg sync.WaitGroup
	for e := 0; e < 8; e++ {
		wg.Add(1)
		go func(e int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				fmt.Fprintf(&buf, "escritor-%d-linea-%d\n", e, i)
			}
		}(e)
	}
	wg.Wait()
	texto, _ := buf.texto()
	if n := strings.Count(texto, "\n"); n != 4000 {
		t.Fatalf("líneas en el buffer: %d, esperaba 4000", n)
	}
}
