package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Bajas familia 7 (zona C): caminarBiblioteca entraba en
// directorios .immich (return nil no salta el descenso en
// WalkDir), listaba symlinks que apuntan fuera de la
// biblioteca y listaba FIFO, que luego hashear abría
// bloqueando la corrida. Solo archivos regulares reales
// de la biblioteca son inventario.
func TestBajasFamilia7CaminarSoloRegularesSinImmich(t *testing.T) {
	dir := t.TempDir()
	fuera := t.TempDir()
	escribir := func(ruta, contenido string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escribir(filepath.Join(dir, "foto.jpg"), "foto")
	escribir(filepath.Join(dir, "sub", "real.jpg"), "real")
	escribir(filepath.Join(dir, ".immich"), "marcador")
	escribir(filepath.Join(dir, "sub", ".immich", "oculta.jpg"), "oculta")
	escribir(filepath.Join(fuera, "secreto.jpg"), "secreto")
	if err := os.Symlink(filepath.Join(fuera, "secreto.jpg"), filepath.Join(dir, "enlace.jpg")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fuera, filepath.Join(dir, "enlace-dir")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "tubo.jpg"), 0o644); err != nil {
		t.Fatal(err)
	}

	archivos, notas, err := caminarBiblioteca(dir)
	if err != nil {
		t.Fatal(err)
	}
	var rutas []string
	for _, a := range archivos {
		rutas = append(rutas, a.Ruta)
	}
	quiero := "foto.jpg,sub/real.jpg"
	if strings.Join(rutas, ",") != quiero {
		t.Fatalf("inventario de disco = %v, quiero solo [%s]", rutas, quiero)
	}
	// Lo saltado por no regular se declara en notas, no se
	// esconde: enlace, enlace-dir y tubo nombrados.
	joined := strings.Join(notas, "\n")
	for _, nombre := range []string{"enlace.jpg", "enlace-dir", "tubo.jpg"} {
		if !strings.Contains(joined, nombre) {
			t.Fatalf("notas %q no declaran el salto de %s", joined, nombre)
		}
	}
	if strings.Contains(joined, "oculta") {
		t.Fatalf("lo de dentro de .immich no es inventario ni nota: %q", joined)
	}
}

// hashear no debe seguir un symlink fuera de la biblioteca:
// lo no regular es error declarado, como en
// hashearEnBiblioteca (ingreso.go).
func TestBajasFamilia7HashearRechazaSymlink(t *testing.T) {
	dir := t.TempDir()
	fuera := filepath.Join(t.TempDir(), "secreto.jpg")
	if err := os.WriteFile(fuera, []byte("secreto"), 0o644); err != nil {
		t.Fatal(err)
	}
	enlace := filepath.Join(dir, "enlace.jpg")
	if err := os.Symlink(fuera, enlace); err != nil {
		t.Fatal(err)
	}
	if h, err := hashear(enlace); err == nil {
		t.Fatalf("hashear siguió el symlink fuera: hash %s sin error", h)
	}
}

// hashear no debe bloquearse abriendo un FIFO; el archivo
// regular de siempre sigue hasheando.
func TestBajasFamilia7HashearFIFORechazadoSinBloquear(t *testing.T) {
	dir := t.TempDir()
	tubo := filepath.Join(dir, "tubo.jpg")
	if err := syscall.Mkfifo(tubo, 0o644); err != nil {
		t.Fatal(err)
	}
	hecho := make(chan error, 1)
	go func() {
		_, err := hashear(tubo)
		hecho <- err
	}()
	select {
	case err := <-hecho:
		if err == nil {
			t.Fatal("hashear un FIFO debe dar error declarado")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("hashear se bloqueó abriendo el FIFO")
	}

	regular := filepath.Join(dir, "foto.jpg")
	if err := os.WriteFile(regular, []byte("foto"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, err := hashear(regular)
	if err != nil || len(h) != 40 {
		t.Fatalf("hashear regular: hash=%q err=%v", h, err)
	}
}

// Ampliación zona C (hallazgo zona B): -limite negativo caía
// en silencio a «todas» (limite>0 recorta; 0=todas es lo
// documentado). Negativo se rechaza con error declarado
// antes de mirar nada.
func TestBajasFamilia7LimiteNegativoRechazado(t *testing.T) {
	err := correrIngreso(t.TempDir(), t.TempDir(), "http://127.0.0.1:1",
		filepath.Join(t.TempDir(), "llave"), -1)
	if err == nil || !strings.Contains(err.Error(), "limite") {
		t.Fatalf("limite negativo: err=%v, quiero error que nombre el limite", err)
	}
}

// El catálogo psql venía en líneas ruta|hash|...: una ruta
// con salto de línea rompía el parseo en dos líneas falsas.
// La consulta pide un objeto JSON por activo (json_build_object
// escapa saltos, barras y comillas) y el parser lo lee tal cual.
func TestBajasFamilia7CatalogoJSONConSaltoYBarra(t *testing.T) {
	if !strings.Contains(consultaInventario, "json_build_object") {
		t.Fatalf("la consulta debe pedir JSON por activo: %s", consultaInventario)
	}
	salida := []byte("{\"ruta\":\"/data/library/2024/foto|con\\nsalto.jpg\",\"checksum\":\"abc123\",\"caras\":2,\"letras\":10,\"camara\":1}\n" +
		"{\"ruta\":\"/data/library/2024/normal.jpg\",\"checksum\":\"def456\",\"caras\":0,\"letras\":0,\"camara\":0}\n")
	registros, err := parsearRegistros(salida)
	if err != nil {
		t.Fatal(err)
	}
	if len(registros) != 2 {
		t.Fatalf("registros=%d, quiero 2: %+v", len(registros), registros)
	}
	r := registros[0]
	if r.Ruta != "2024/foto|con\nsalto.jpg" || r.Checksum != "abc123" ||
		r.Caras != 2 || r.Letras != 10 || !r.Camara {
		t.Fatalf("registro con salto y barra mal leído: %+v", r)
	}
	if registros[1].Ruta != "2024/normal.jpg" || registros[1].Camara {
		t.Fatalf("registro normal mal leído: %+v", registros[1])
	}

	if _, err := parsearRegistros([]byte("esto no es json\n")); err == nil {
		t.Fatal("línea de catálogo ilegible debe dar error")
	}
	vacios, err := parsearRegistros(nil)
	if err != nil || len(vacios) != 0 {
		t.Fatalf("catálogo vacío: %v registros, err=%v", len(vacios), err)
	}
}

// El recorte por -limite: 0 = todas (documentado), positivo
// recorta, negativo es error declarado y no «todas» en silencio.
func TestBajasFamilia7RecortarUnicas(t *testing.T) {
	unicas := []string{"a.jpg", "b.jpg", "c.jpg"}
	todas, err := recortarUnicas(unicas, 0)
	if err != nil || len(todas) != 3 {
		t.Fatalf("limite 0: %v, err=%v; quiero todas", todas, err)
	}
	dos, err := recortarUnicas(unicas, 2)
	if err != nil || strings.Join(dos, ",") != "a.jpg,b.jpg" {
		t.Fatalf("limite 2: %v, err=%v; quiero las dos primeras", dos, err)
	}
	sobra, err := recortarUnicas(unicas, 5)
	if err != nil || len(sobra) != 3 {
		t.Fatalf("limite mayor que las únicas: %v, err=%v; quiero todas", sobra, err)
	}
	if _, err := recortarUnicas(unicas, -1); err == nil ||
		!strings.Contains(err.Error(), "limite") {
		t.Fatalf("limite negativo: err=%v, quiero error que nombre el limite", err)
	}
}
