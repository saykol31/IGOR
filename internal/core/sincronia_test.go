package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/memory"
)

// La sincronización de arranque (fallo del 2026-12-04):
// HOUSE.md y DECISIONS.md entran como hechos, EXPERIENCES.md
// como documento contextual, y TASKS.md no entra por ningún
// canal — es histórico humano-solo.
func TestSincroniaMemoriaMarkdown(t *testing.T) {
	dir := t.TempDir()
	dirMem := filepath.Join(dir, "memory")
	if err := os.MkdirAll(dirMem, 0o755); err != nil {
		t.Fatal(err)
	}
	escribir := func(nombre, contenido string) {
		if err := os.WriteFile(filepath.Join(dirMem, nombre), []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escribir("MEMORY.md", "# Memoria\n\n- la casa tiene un tejado verde\n")
	escribir("HOUSE.md", "# La casa\n\n- el servidor zafiro guarda las fotos\n")
	escribir("DECISIONS.md", "# Decisiones\n\n- el puerto cerrado queda cerrado\n")
	escribir("EXPERIENCES.md", "# Experiencias\n\nEl día del faro encendido cruzamos la bahía al amanecer.\n")
	escribir("TASKS.md", "# Tareas\n\n- reparar la cerca del norte\n")

	mem, err := memory.Abrir(filepath.Join(dir, "igor.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	log, err := AbrirBitacora(dir)
	if err != nil {
		t.Fatal(err)
	}

	sincronizarMemoriaMarkdown(context.Background(), mem, dirMem, log)

	buscar := func(q string) []memory.ResultadoBusqueda {
		res, err := mem.Buscar(context.Background(), q, 10)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	for _, q := range []string{"zafiro", "puerto cerrado"} {
		ok := false
		for _, r := range buscar(q) {
			if r.Clase == "hecho" {
				ok = true
			}
		}
		if !ok {
			t.Errorf("«%s» no entró como hecho", q)
		}
	}
	okDoc, okHecho := false, false
	for _, r := range buscar("faro encendido") {
		if r.Clase == "documento" && strings.Contains(r.Texto, "faro") {
			okDoc = true
		}
		if r.Clase == "hecho" {
			okHecho = true
		}
	}
	if !okDoc || okHecho {
		t.Errorf("EXPERIENCES: documento=%v hecho=%v; debe ser documento contextual, no hecho", okDoc, okHecho)
	}
	for _, r := range buscar("reparar") {
		t.Errorf("TASKS.md se coló como %s: %s", r.Clase, r.Texto)
	}
}
