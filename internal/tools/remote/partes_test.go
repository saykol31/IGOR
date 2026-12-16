package remote

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Caracterización rebanada 1 helpers (2026-12-15): la conducta
// de nombre/validación/lectura de los cinco partes y el vigente,
// amarrada antes del helper genérico.

func TestPartesNombreYValidacion(t *testing.T) {
	casos := []struct {
		nombre  func(string) string
		valido  func(string) bool
		prefijo string
	}{
		{NombreIngreso, NombreIngresoValido, "ingreso-"},
		{NombreInventario, NombreInventarioValido, "inventario-"},
		{NombreMultimedia, NombreMultimediaValido, "multimedia-"},
		{NombreCenso, NombreCensoValido, "censo-"},
		{NombreInstantanea, NombreInstantaneaValido, "instantanea-"},
	}
	for _, c := range casos {
		bueno := c.nombre("2026-12-15T10:14:15Z")
		if bueno != c.prefijo+"20261215-101415.json" || !c.valido(bueno) {
			t.Errorf("%s: %q no válido", c.prefijo, bueno)
		}
		for _, malo := range []string{"", "../" + bueno, "otro-20261215-101415.json",
			c.prefijo + "2026121-101415.json", c.prefijo + "20261215_101415.json",
			c.prefijo + "20261215-10141a.json", c.prefijo + "20261215-101415.txt"} {
			if c.valido(malo) {
				t.Errorf("%s: %q válido, quiero inválido", c.prefijo, malo)
			}
		}
	}
}

func TestPartesLeerLocalYErrores(t *testing.T) {
	dir := t.TempDir()
	b := &Brazo{Local: true, DirInstantaneas: dir}
	ctx := context.Background()
	archivos := map[string]string{
		"ingreso-20261215-101415.json":     `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion","inventario":"inventario-20261215-101415.json"}`,
		"inventario-20261215-101415.json":  `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion"}`,
		"multimedia-20261215-101415.json":  `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion"}`,
		"censo-20261215-101415.json":       `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion","interfaz":"enp8s0","red":"192.168.1.0/24","propia":"192.168.1.72"}`,
		"instantanea-20261215-101415.json": `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion","corrida":"corta"}`,
		NombreServiciosVigente:             `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion"}`,
	}
	for n, c := range archivos {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if v, err := b.LeerIngreso(ctx, "ingreso-20261215-101415.json"); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Errorf("ingreso: %+v %v", v, err)
	}
	if v, err := b.LeerInventario(ctx, "inventario-20261215-101415.json"); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Errorf("inventario: %+v %v", v, err)
	}
	if v, err := b.LeerMultimedia(ctx, "multimedia-20261215-101415.json"); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Errorf("multimedia: %+v %v", v, err)
	}
	if v, err := b.LeerCenso(ctx, "censo-20261215-101415.json"); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Errorf("censo: %+v %v", v, err)
	}
	if v, err := b.LeerInstantanea(ctx, "instantanea-20261215-101415.json"); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Errorf("instantanea: %+v %v", v, err)
	}
	if v, err := b.LeerServiciosVigente(ctx); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Errorf("vigente: %+v %v", v, err)
	}
	// Nombre inválido: error exacto por tipo, sin tocar disco.
	invalidos := []struct {
		leer   func() error
		quiero string
	}{
		{func() error { _, e := b.LeerIngreso(ctx, "../x"); return e }, "nombre de ingreso no válido: ../x"},
		{func() error { _, e := b.LeerInventario(ctx, "../x"); return e }, "nombre de inventario no válido: ../x"},
		{func() error { _, e := b.LeerMultimedia(ctx, "../x"); return e }, "nombre de inventario multimedia no válido: ../x"},
		{func() error { _, e := b.LeerCenso(ctx, "../x"); return e }, "nombre de censo no válido: ../x"},
		{func() error { _, e := b.LeerInstantanea(ctx, "../x"); return e }, "nombre de instantánea no válido: ../x"},
	}
	for _, c := range invalidos {
		if e := c.leer(); e == nil || e.Error() != c.quiero {
			t.Errorf("error %v, quiero %q", e, c.quiero)
		}
	}
	// JSON roto: prefijo ilegible exacto.
	if err := os.WriteFile(filepath.Join(dir, "censo-20261215-101416.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, e := b.LeerCenso(ctx, "censo-20261215-101416.json"); e == nil || !strings.HasPrefix(e.Error(), "censo ilegible: ") {
		t.Errorf("ilegible: %v", e)
	}
	if err := os.WriteFile(filepath.Join(dir, NombreServiciosVigente), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, e := b.LeerServiciosVigente(ctx); e == nil || !strings.HasPrefix(e.Error(), "instantánea de servicios ilegible: ") {
		t.Errorf("vigente ilegible: %v", e)
	}
	// Listar filtra por lista blanca y ordena.
	lista, err := b.ListarCensos(ctx)
	if err != nil || len(lista) != 2 || lista[0] != "censo-20261215-101415.json" {
		t.Errorf("listar censos: %v %v", lista, err)
	}
}
