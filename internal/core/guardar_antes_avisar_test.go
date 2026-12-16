package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"igor/internal/contrato"
	"igor/internal/monitor"
)

// Rebanada 3 medias (2026-12-15): guardar-antes-de-avisar.
// Si el aviso cae, el estado no debe quedar marcado como
// avisado: la ronda siguiente reintenta. Avisar primero y
// guardar después cambia el riesgo a duplicado tras corte,
// nunca a aviso perdido en silencio.

type avisadorQueCae struct{}

func (avisadorQueCae) Avisar(monitor.Alerta) { panic("difusor caído") }

// dirConLibretas: libretas legibles y vacías; sin libreta
// el vigía ya no juzga (medias repasada 2026-12-15).
func dirConLibretas(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, nombre := range []string{"HOUSE.md", "REMITENTES.md"} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte("# libreta\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func rondaQueCae(t *testing.T, ronda func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("la ronda debía caer con el difusor")
		}
	}()
	ronda()
}

func TestVigiaCorreoAvisoCaidoNoMarcaPropuesta(t *testing.T) {
	ctx := context.Background()
	brazo := &brazoMentira{remitentes: map[string]int{"spam.example.com": 9}}
	c, _ := coordinadorConMentira(t, brazo)
	brazo.censos = append(brazo.censos, "censo-2")
	c.avisador = avisadorQueCae{}
	rondaQueCae(t, func() { c.rondaCorreo(ctx, dirConLibretas(t)) })
	if est := c.cargarEstadoVigiaCorreo(ctx); len(est.Propuestas) != 0 {
		t.Fatalf("aviso caído quedó marcado como avisado: %+v", est.Propuestas)
	}
}

func TestVigiaRedAvisoCaidoNoMarcaAlertado(t *testing.T) {
	ctx := context.Background()
	desconocido := contrato.CensoRed{Fecha: "2026-12-15T10:00:00-06:00", Dispositivos: []contrato.DispositivoRed{
		{IP: "192.168.1.99", MAC: "11:22:33:44:55:66", Nombre: "unknownX"},
	}}
	brazo := &brazoMentira{
		censos:   []string{"censo-1"},
		censoPor: map[string]contrato.CensoRed{"censo-1": desconocido, "censo-2": desconocido},
	}
	c, _ := coordinadorConMentira(t, brazo)
	// Primera vista: pendiente, sin alerta.
	c.rondaRed(ctx, dirConLibretas(t))
	brazo.censos = append(brazo.censos, "censo-2")
	c.avisador = avisadorQueCae{}
	// Segunda vista: alerta; si el difusor cae, no queda
	// alertado ni el censo juzgado: se reintenta.
	rondaQueCae(t, func() { c.rondaRed(ctx, dirConLibretas(t)) })
	est := c.cargarEstadoRed(ctx)
	if len(est.Alertados) != 0 {
		t.Fatalf("aviso caído quedó alertado: %+v", est.Alertados)
	}
	if est.UltimoCenso == "censo-2" {
		t.Fatalf("censo quedó juzgado sin avisar: %s", est.UltimoCenso)
	}
}

func TestProcesarCensosNoReavisa(t *testing.T) {
	ctx := context.Background()
	brazo := &brazoMentira{
		censos: []string{"censo-1"},
		censoPor: map[string]contrato.CensoRed{"censo-1": {
			Fecha: "2026-12-15T10:00:00-06:00", Red: "casa", Total: 3,
		}},
	}
	c, avisador := coordinadorConMentira(t, brazo)
	if n, err := c.ProcesarCensos(ctx); err != nil || n != 1 {
		t.Fatalf("primera pasada: n=%d err=%v", n, err)
	}
	if n, err := c.ProcesarCensos(ctx); err != nil || n != 0 {
		t.Fatalf("segunda pasada debía callar: n=%d err=%v", n, err)
	}
	if len(avisador.titulos()) != 1 {
		t.Fatalf("avisos duplicados: %v", avisador.titulos())
	}
}
