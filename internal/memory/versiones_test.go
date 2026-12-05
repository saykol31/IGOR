package memory

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Y: corregir un hecho sube su versión, archiva la
// saliente y repone el índice; y una base rota no se
// abre — la integridad se comprueba antes de despertar.
func TestVersionesDeHecho(t *testing.T) {
	a, err := Abrir(filepath.Join(t.TempDir(), "mem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Cerrar()
	ctx := context.Background()
	if err := a.Aprender(ctx, "casa", "La Legion tiene la IP 192.168.1.70", "HOUSE.md"); err != nil {
		t.Fatal(err)
	}
	hechos, err := a.HechosPorTema(ctx, "casa")
	if err != nil || len(hechos) != 1 || hechos[0].Version != 1 {
		t.Fatalf("el hecho nace en versión 1: %+v, %v", hechos, err)
	}
	id := hechos[0].ID
	if err := a.CorregirHecho(ctx, id, "La Legion tiene la IP 192.168.1.72", "campo"); err != nil {
		t.Fatal(err)
	}
	hechos, _ = a.HechosPorTema(ctx, "casa")
	if len(hechos) != 1 || hechos[0].Version != 2 ||
		!strings.Contains(hechos[0].Hecho, "192.168.1.72") {
		t.Fatalf("el hecho corregido es la versión 2 con el texto nuevo: %+v", hechos)
	}
	hist, err := a.HistorialDeHecho(ctx, id)
	if err != nil || len(hist) != 1 || hist[0].Version != 1 ||
		!strings.Contains(hist[0].Hecho, "192.168.1.70") {
		t.Fatalf("la historia guarda la versión saliente: %+v, %v", hist, err)
	}
	// El índice encuentra lo nuevo y ya no lo corregido.
	res, err := a.Buscar(ctx, "192.168.1.72", 5)
	if err != nil || len(res) == 0 {
		t.Fatalf("el índice debía encontrar el texto nuevo: %v, %v", res, err)
	}
	res, err = a.Buscar(ctx, "192.168.1.70", 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if strings.Contains(r.Texto, "192.168.1.70") {
			t.Fatalf("el índice aún sirve el texto corregido: %+v", r)
		}
	}
	if err := a.CorregirHecho(ctx, 9999, "nada", "nadie"); err == nil {
		t.Fatal("corregir un hecho que no existe debe fallar")
	}
}

// Y: una base con páginas rotas no se abre.
func TestIntegridadAlAbrir(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "mem.db")
	a, err := Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i := 0; i < 40; i++ {
		if err := a.Aprender(ctx, "relleno", "hecho de relleno número "+string(rune('a'+i%26))+string(rune('0'+i/26))+" con texto suficiente para llenar páginas", "test"); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Cerrar(); err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	// Se rompe una página del medio: basura sobre datos.
	for i := 4096; i < 4096+512 && i < len(datos); i++ {
		datos[i] = 0xAB
	}
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Abrir(ruta); err == nil {
		t.Fatal("una memoria rota no debe abrirse: la integridad manda")
	}
}
