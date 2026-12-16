package core

import (
	"context"
	"testing"
)

// Caracterización rebanada vigías (2026-12-15): conducta
// exacta de cargar/guardar estado antes del helper
// genérico. Ausente, corrupto y mapas nulos degradan a
// mapas vacíos no nulos; el JSON guardado y su clave no
// cambian.
func TestEstadosVigiaCaracterizacion(t *testing.T) {
	ctx := context.Background()
	c := coordinadorCobertura(t)

	// Ausente: mapas vacíos no nulos en los tres.
	if e := c.cargarEstadoVigiaCorreo(ctx); e.Propuestas == nil || len(e.Propuestas) != 0 {
		t.Fatalf("correo ausente: %+v", e)
	}
	if e := c.cargarEstadoVigiaPartes(ctx); e.Propuestas == nil || len(e.Propuestas) != 0 {
		t.Fatalf("partes ausente: %+v", e)
	}
	if e := c.cargarEstadoRed(ctx); e.Aprendidas == nil || e.Pendientes == nil || e.Alertados == nil || e.UltimoCenso != "" {
		t.Fatalf("red ausente: %+v", e)
	}

	// Guardar: JSON exacto bajo la clave exacta.
	c.guardarEstadoVigiaCorreo(ctx, estadoVigiaCorreo{Propuestas: map[string]propuestaRemitente{
		"spam.example.com": {UltimoAviso: "2026-12-15T00:00:00Z", Avisos: 2},
	}})
	if texto, _ := c.memoria.Estado(ctx, "vigia-correo"); texto != `{"propuestas":{"spam.example.com":{"ultimo_aviso":"2026-12-15T00:00:00Z","avisos":2}}}` {
		t.Fatalf("JSON correo: %s", texto)
	}
	c.guardarEstadoVigiaPartes(ctx, estadoVigiaPartes{Propuestas: map[string]propuestaParte{
		"consumo": {FechaParte: "2026-12-14T00:00:00Z", UltimoAviso: "2026-12-15T00:00:00Z", Avisos: 1},
	}})
	if texto, _ := c.memoria.Estado(ctx, "vigia-partes"); texto != `{"propuestas":{"consumo":{"fecha_parte":"2026-12-14T00:00:00Z","ultimo_aviso":"2026-12-15T00:00:00Z","avisos":1}}}` {
		t.Fatalf("JSON partes: %s", texto)
	}
	c.guardarEstadoRed(ctx, estadoRed{
		UltimoCenso: "2026-12-15T00:00:00Z",
		Aprendidas:  map[string]string{"aa:bb": "iPad"},
		Pendientes:  map[string]sospechosoRed{},
		Alertados:   map[string]string{},
	})
	if texto, _ := c.memoria.Estado(ctx, "red"); texto != `{"ultimo_censo":"2026-12-15T00:00:00Z","aprendidas":{"aa:bb":"iPad"},"pendientes":{},"alertados":{}}` {
		t.Fatalf("JSON red: %s", texto)
	}

	// Corrupto: degrada a vacío sin romper.
	for _, clave := range []string{"vigia-correo", "vigia-partes", "red"} {
		if err := c.memoria.FijarEstado(ctx, clave, "{roto"); err != nil {
			t.Fatal(err)
		}
	}
	if e := c.cargarEstadoVigiaCorreo(ctx); e.Propuestas == nil || len(e.Propuestas) != 0 {
		t.Fatalf("correo corrupto: %+v", e)
	}
	if e := c.cargarEstadoVigiaPartes(ctx); e.Propuestas == nil || len(e.Propuestas) != 0 {
		t.Fatalf("partes corrupto: %+v", e)
	}
	if e := c.cargarEstadoRed(ctx); e.Aprendidas == nil || e.Pendientes == nil || e.Alertados == nil {
		t.Fatalf("red corrupto: %+v", e)
	}

	// Mapas nulos en JSON válido: se reponen vacíos.
	_ = c.memoria.FijarEstado(ctx, "vigia-correo", `{"propuestas":null}`)
	_ = c.memoria.FijarEstado(ctx, "vigia-partes", `{"propuestas":null}`)
	_ = c.memoria.FijarEstado(ctx, "red", `{"ultimo_censo":"x","aprendidas":null,"pendientes":null,"alertados":null}`)
	if e := c.cargarEstadoVigiaCorreo(ctx); e.Propuestas == nil {
		t.Fatal("correo nulo")
	}
	if e := c.cargarEstadoVigiaPartes(ctx); e.Propuestas == nil {
		t.Fatal("partes nulo")
	}
	if e := c.cargarEstadoRed(ctx); e.Aprendidas == nil || e.Pendientes == nil || e.Alertados == nil || e.UltimoCenso != "x" {
		t.Fatalf("red nulo: %+v", e)
	}
}
