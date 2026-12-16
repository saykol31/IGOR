package remote

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Bajas familia 3 (2026-12-15): fechas imposibles en el nombre,
// nombre generado que el validador rechaza, basura tras el cierre
// JSON y campo nuevo del recolector rompiendo al lector.

func TestNombreParteFechaImposible(t *testing.T) {
	for _, nombre := range []string{
		"censo-20261301-100000.json", // mes 13
		"censo-20260230-100000.json", // 30 de febrero
		"censo-20260229-100000.json", // 2026 no es bisiesto
		"censo-20261215-246000.json", // hora 24
		"censo-20261215-106000.json", // minuto 60
		"censo-20261215-100060.json", // segundo 60
		"censo-00000000-000000.json",
	} {
		if NombreCensoValido(nombre) {
			t.Errorf("%q válido, quiero inválido", nombre)
		}
	}
	if !NombreCensoValido("censo-20280229-235959.json") {
		t.Error("29 de febrero bisiesto rechazado")
	}
}

func TestNombreParteGeneradoSiempreValido(t *testing.T) {
	for fecha, quiero := range map[string]string{
		"2026-12-15T10:14:15Z":          "censo-20261215-101415.json",
		"2026-12-15T10:14:15-06:00":     "censo-20261215-101415.json",
		"2026-12-15T10:14:15.123-06:00": "censo-20261215-101415.json",
	} {
		if got := NombreCenso(fecha); got != quiero || !NombreCensoValido(got) {
			t.Errorf("NombreCenso(%q) = %q, quiero %q válido", fecha, got, quiero)
		}
	}
	// Fecha que no es RFC3339: ningún nombre (vacío, falla visible
	// al escribir) antes que un nombre que listarPartes jamás ve.
	for _, fecha := range []string{"", "2026-12-15", "ayer", "2026-13-15T10:14:15Z"} {
		if got := NombreCenso(fecha); got != "" {
			t.Errorf("NombreCenso(%q) = %q, quiero vacío", fecha, got)
		}
	}
}

func TestLeerParteBasuraYCampoNuevo(t *testing.T) {
	dir := t.TempDir()
	b := &Brazo{Local: true, DirInstantaneas: dir}
	ctx := context.Background()
	base := `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion","interfaz":"enp8s0","red":"192.168.1.0/24","propia":"192.168.1.72"}`
	for nombre, cuerpo := range map[string]string{
		"censo-20261215-101415.json": base + " ]",
		"censo-20261215-101416.json": base + " }",
		"censo-20261215-101417.json": base + " {}",
	} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte(cuerpo), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := b.LeerCenso(ctx, nombre); err == nil {
			t.Errorf("%s con basura tras el cierre aceptado", nombre)
		}
	}
	// Campo aditivo de un recolector más nuevo: se ignora, no rompe.
	nuevo := `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion","interfaz":"enp8s0","red":"192.168.1.0/24","propia":"192.168.1.72","campo_del_futuro":{"x":1}}`
	if err := os.WriteFile(filepath.Join(dir, "censo-20261215-101418.json"), []byte(nuevo), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, err := b.LeerCenso(ctx, "censo-20261215-101418.json"); err != nil || v.Maquina != "legion" {
		t.Errorf("campo nuevo del recolector rompió la lectura: %+v %v", v, err)
	}
}

func TestLeerParteVersion(t *testing.T) {
	dir := t.TempDir()
	b := &Brazo{Local: true, DirInstantaneas: dir}
	ctx := context.Background()
	uno := `{"version":1,"fecha":"2026-12-15T10:14:15Z","maquina":"legion","interfaz":"enp8s0","red":"192.168.1.0/24","propia":"192.168.1.72"}`
	if err := os.WriteFile(filepath.Join(dir, "censo-20261215-101415.json"), []byte(uno), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, err := b.LeerCenso(ctx, "censo-20261215-101415.json"); err != nil || v.Version != 1 {
		t.Errorf("versión 1: %+v %v", v, err)
	}
	// Versión mayor que la soportada: rechazo aunque los campos
	// desconocidos se ignoren — puede cambiar el significado.
	dos := `{"version":2,"fecha":"2026-12-15T10:14:15Z","maquina":"legion","interfaz":"enp8s0","red":"192.168.1.0/24","propia":"192.168.1.72"}`
	if err := os.WriteFile(filepath.Join(dir, "censo-20261215-101416.json"), []byte(dos), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := b.LeerCenso(ctx, "censo-20261215-101416.json"); err == nil {
		t.Error("versión 2 aceptada por un lector que soporta la 1")
	}
}
