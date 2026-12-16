package files

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Alta 27: pasear una raíz que no existe es error, no «0 archivos».
func TestBuscarRaizInexistenteEsError(t *testing.T) {
	raiz := t.TempDir()
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	acc.Rel = "no-existe"
	if _, err := acc.Buscar("x", 10); err == nil {
		t.Fatal("buscar en lo inexistente debió ser error, no cero")
	}
}

// Alta 27: detenerse en el límite se declara truncado.
func TestBuscarTruncadoSeDeclara(t *testing.T) {
	raiz := t.TempDir()
	for _, n := range []string{"a-foto.jpg", "b-foto.jpg"} {
		if err := os.WriteFile(filepath.Join(raiz, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Buscar("foto", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rutas) != 1 || !res.Truncado {
		t.Fatalf("búsqueda en el límite debió declararse truncada: %+v", res)
	}
}

// Alta 28: dos hardlinks al mismo inodo no son duplicados
// recuperables: borrar uno no libera el contenido.
func TestDuplicadosHardlinksNoRecuperables(t *testing.T) {
	raiz := t.TempDir()
	uno := filepath.Join(raiz, "uno.bin")
	if err := os.WriteFile(uno, []byte("contenido"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(uno, filepath.Join(raiz, "dos.bin")); err != nil {
		t.Fatal(err)
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Duplicados()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Grupos) != 0 {
		t.Fatalf("hardlinks del mismo inodo no son grupo recuperable: %+v", res.Grupos)
	}
}

// Alta 28: con una copia real además del hardlink, lo
// recuperable es un tamaño, no dos.
func TestDuplicadosRecuperablePorInodo(t *testing.T) {
	raiz := t.TempDir()
	uno := filepath.Join(raiz, "uno.bin")
	if err := os.WriteFile(uno, []byte("contenido"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(uno, filepath.Join(raiz, "enlace-duro.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "copia.bin"), []byte("contenido"), 0o644); err != nil {
		t.Fatal(err)
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Duplicados()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Grupos) != 1 || res.Grupos[0].Inodos != 2 || res.Grupos[0].Recuperable != 9 {
		t.Fatalf("recuperable por inodo: %+v", res.Grupos)
	}
}

// Alta 28: un enlace a un FIFO no cuelga el informe de duplicados.
func TestDuplicadosEnlaceAFifoNoCuelga(t *testing.T) {
	raiz := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(raiz, "fifo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("fifo", filepath.Join(raiz, "enlace")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "regular"), []byte("1234"), 0o644); err != nil {
		t.Fatal(err)
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	hecho := make(chan error, 1)
	go func() {
		_, err := acc.Duplicados()
		hecho <- err
	}()
	select {
	case err := <-hecho:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Duplicados se colgó abriendo el FIFO")
	}
}
