package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools/remote"
)

// El modo servicios del recolector: corre la sonda en
// la propia máquina y deja su salida como instantánea
// vigente, con su fecha — el archivo que el brazo lee
// desde el sellado del grupo docker (2026-12-05).
func TestCorrerServiciosDejaLaInstantaneaVigente(t *testing.T) {
	original := sondaServicios
	sondaServicios = func(ctx context.Context) (string, error) {
		return "active\nactive\nENGINE|29.10.1|10|10|0\n", nil
	}
	defer func() { sondaServicios = original }()

	dir := t.TempDir()
	if err := correrServicios(dir); err != nil {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(filepath.Join(dir, remote.NombreServiciosVigente))
	if err != nil {
		t.Fatal(err)
	}
	var inst contrato.InstantaneaServicios
	if err := json.Unmarshal(crudo, &inst); err != nil {
		t.Fatal(err)
	}
	if inst.Salida != "active\nactive\nENGINE|29.10.1|10|10|0\n" {
		t.Fatalf("la salida de la sonda, tal cual: %q", inst.Salida)
	}
	if inst.Fecha == "" || inst.Maquina == "" {
		t.Fatalf("la instantánea lleva fecha y máquina: %+v", inst)
	}
}
