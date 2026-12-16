package remote

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/contrato"
)

// El sellado del grupo docker (2026-12-05): el pulso de
// los servicios ya no se toma por SSH con la sonda en
// la cuenta del brazo — se lee de la instantánea
// vigente que el recolector de la Legion deja cada
// minuto. Sin instantánea, o con una atrasada, el
// pulso se declara desconocido con el motivo.

func escribirServiciosVigente(t *testing.T, dir string, fecha time.Time, salida string) {
	t.Helper()
	inst := contrato.InstantaneaServicios{
		Fecha:   fecha.Format(time.RFC3339),
		Maquina: "omv",
		Salida:  salida,
	}
	crudo, err := json.Marshal(inst)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, NombreServiciosVigente), crudo, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestServiciosRemotosDesdeLaInstantanea(t *testing.T) {
	dir := t.TempDir()
	escribirServiciosVigente(t, dir, time.Now(),
		"UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nENGINE|29.10.1|10|10|0\n")
	b := &Brazo{Local: true, DirInstantaneas: dir}
	lista := b.ServiciosRemotos(context.Background())
	if len(lista) == 0 {
		t.Fatal("el pulso desde la instantánea no puede venir vacío")
	}
	for _, s := range lista {
		if s.Nombre == "docker" {
			if s.Estado != "activo" || !strings.Contains(s.Detalle, "motor 29.10.1") {
				t.Fatalf("docker desde la instantánea: %+v", s)
			}
			return
		}
	}
	t.Fatal("docker no está en el pulso")
}

func TestServiciosRemotosInstantaneaAtrasada(t *testing.T) {
	dir := t.TempDir()
	escribirServiciosVigente(t, dir, time.Now().Add(-time.Hour),
		"UNIDAD|docker|active\nUNIDAD|smbd|active\nENGINE|29.10.1|10|10|0\n")
	b := &Brazo{Local: true, DirInstantaneas: dir}
	lista := b.ServiciosRemotos(context.Background())
	for _, s := range lista {
		if s.Estado != "desconocido" || !strings.Contains(s.Detalle, "la sonda del recolector") {
			t.Fatalf("una instantánea atrasada se declara, no se sirve: %+v", s)
		}
	}
}

func TestServiciosRemotosSinInstantanea(t *testing.T) {
	b := &Brazo{Local: true, DirInstantaneas: t.TempDir()}
	lista := b.ServiciosRemotos(context.Background())
	if len(lista) != 10 {
		t.Fatalf("diez servicios declarados: %d", len(lista))
	}
	for _, s := range lista {
		if s.Estado != "desconocido" || !strings.Contains(s.Detalle, "sin instantánea de servicios") {
			t.Fatalf("sin instantánea, desconocido con el motivo: %+v", s)
		}
	}
}
