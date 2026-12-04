package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/memory"
	"igor/internal/tools"
	"igor/internal/tools/files"
	"igor/internal/tools/remote"
	"igor/internal/tools/services"
	"igor/internal/tools/storage"
	"igor/internal/tools/system"
)

// Las cinco pruebas de la ley del libro (rebanada 4, fallo
// del 2026-12-04): ningún script sin su página, y todo
// cambio de código lleva su cambio de página en el mismo
// commit. El manifiesto (knowledge/manifiesto.json) es la
// lista de capacidades contra la que el código se examina.

type entradaManifiesto struct {
	Nombre   string   `json:"nombre"`
	Tipo     string   `json:"tipo"`
	Pagina   string   `json:"pagina"`
	Archivos []string `json:"archivos"`
	Simbolos []string `json:"simbolos"`
	Termino  string   `json:"termino"`
	Huella   string   `json:"huella"`
}

type manifiestoLibro struct {
	Version  int                 `json:"version"`
	Entradas []entradaManifiesto `json:"entradas"`
}

func raizDelRepo(t *testing.T) string {
	t.Helper()
	raiz, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return raiz
}

func cargarManifiesto(t *testing.T) manifiestoLibro {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(raizDelRepo(t), "knowledge", "manifiesto.json"))
	if err != nil {
		t.Fatalf("sin manifiesto del libro: %v", err)
	}
	var m manifiestoLibro
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("manifiesto ilegible: %v", err)
	}
	if len(m.Entradas) == 0 {
		t.Fatal("manifiesto vacío")
	}
	return m
}

// huellaDelCodigo: sha256 de los archivos, en orden, con el
// texto normalizado (CRLF→LF) para que la huella sea la
// misma en cualquier clon.
func huellaDelCodigo(t *testing.T, raiz string, archivos []string) string {
	t.Helper()
	h := sha256.New()
	for _, a := range archivos {
		b, err := os.ReadFile(filepath.Join(raiz, a))
		if err != nil {
			t.Fatalf("archivo del manifiesto ilegible: %s: %v", a, err)
		}
		h.Write([]byte(strings.ReplaceAll(string(b), "\r\n", "\n")))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func registroComoElArranque() *tools.Registro {
	registro := tools.NuevoRegistro()
	system.Registrar(registro)
	storage.Registrar(registro)
	services.Registrar(registro, "http://127.0.0.1:8096")
	files.Registrar(registro, files.Raices{os.TempDir()})
	(&remote.Brazo{}).Registrar(registro)
	return registro
}

// 1. El manifiesto es íntegro: cada entrada tiene su página
// (que existe y no está vacía) y sus archivos existen.
func TestLibroManifiesto(t *testing.T) {
	raiz := raizDelRepo(t)
	m := cargarManifiesto(t)
	for _, e := range m.Entradas {
		b, err := os.ReadFile(filepath.Join(raiz, "knowledge", e.Pagina))
		if err != nil {
			t.Errorf("%s: su página %s no existe: %v", e.Nombre, e.Pagina, err)
			continue
		}
		if len(strings.TrimSpace(string(b))) == 0 {
			t.Errorf("%s: su página %s está vacía", e.Nombre, e.Pagina)
		}
		for _, a := range e.Archivos {
			if _, err := os.Stat(filepath.Join(raiz, a)); err != nil {
				t.Errorf("%s: su archivo %s no existe", e.Nombre, a)
			}
		}
	}
}

// 2. Página faltante: toda herramienta del registro vivo
// tiene su entrada en el manifiesto.
func TestLibroPaginaFaltante(t *testing.T) {
	m := cargarManifiesto(t)
	conocidas := map[string]bool{}
	for _, e := range m.Entradas {
		if e.Tipo == "herramienta" {
			conocidas[e.Nombre] = true
		}
	}
	for _, h := range registroComoElArranque().Lista() {
		if !conocidas[h.Nombre()] {
			t.Errorf("la herramienta %s no tiene página en el libro: falta su entrada en el manifiesto", h.Nombre())
		}
	}
}

// 3. Capacidad huérfana: ninguna página sin capacidad viva
// detrás, ninguna herramienta del manifiesto fuera del
// registro, y los símbolos de cada entrada siguen en su
// código (la capacidad no se borró dejando la página).
func TestLibroCapacidadHuerfana(t *testing.T) {
	raiz := raizDelRepo(t)
	m := cargarManifiesto(t)
	conPagina := map[string]bool{}
	for _, e := range m.Entradas {
		conPagina[e.Pagina] = true
	}
	entradas, err := os.ReadDir(filepath.Join(raiz, "knowledge"))
	if err != nil {
		t.Fatal(err)
	}
	for _, en := range entradas {
		nombre := en.Name()
		if en.IsDir() || !strings.HasSuffix(nombre, ".md") || nombre == "README.md" {
			continue
		}
		if !conPagina[nombre] {
			t.Errorf("la página %s no está en el manifiesto: capacidad sin registrar o página huérfana", nombre)
		}
	}
	vivas := map[string]bool{}
	for _, h := range registroComoElArranque().Lista() {
		vivas[h.Nombre()] = true
	}
	for _, e := range m.Entradas {
		if e.Tipo == "herramienta" && !vivas[e.Nombre] {
			t.Errorf("el manifiesto declara %s, pero el registro no la tiene: página huérfana", e.Nombre)
		}
		union := ""
		for _, a := range e.Archivos {
			b, err := os.ReadFile(filepath.Join(raiz, a))
			if err != nil {
				continue // ya lo señala la prueba del manifiesto
			}
			union += string(b)
		}
		for _, s := range e.Simbolos {
			if !strings.Contains(union, s) {
				t.Errorf("%s: el símbolo «%s» ya no está en su código: la capacidad cambió o se borró sin tocar su página", e.Nombre, s)
			}
		}
	}
}

// 4. Código modificado sin actualización de documentación:
// la huella del manifiesto debe ser la del código actual.
func TestLibroHuellaDelCodigo(t *testing.T) {
	raiz := raizDelRepo(t)
	m := cargarManifiesto(t)
	for _, e := range m.Entradas {
		actual := huellaDelCodigo(t, raiz, e.Archivos)
		if actual != e.Huella {
			t.Errorf("%s: su código cambió sin actualizar su página y su huella en el mismo commit (huella nueva: %s)", e.Nombre, actual)
		}
	}
}

// 5. El libro carga en el arranque: la ingesta indexa cada
// página del manifiesto y su término la recupera como
// documento.
func TestLibroCargaEnArranque(t *testing.T) {
	raiz := raizDelRepo(t)
	m := cargarManifiesto(t)
	dir := t.TempDir()
	mem, err := memory.Abrir(filepath.Join(dir, "igor.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	log, err := AbrirBitacora(dir)
	if err != nil {
		t.Fatal(err)
	}
	ingerirConocimiento(context.Background(), mem, filepath.Join(raiz, "knowledge"), log)
	for _, e := range m.Entradas {
		res, err := mem.Buscar(context.Background(), e.Termino, 50)
		if err != nil {
			t.Fatal(err)
		}
		ok := false
		for _, r := range res {
			if r.Clase == "documento" && r.Ref == e.Pagina {
				ok = true
			}
		}
		if !ok {
			t.Errorf("la página %s de %s no se recupera tras la ingesta (término «%s»)", e.Pagina, e.Nombre, e.Termino)
		}
	}
}
