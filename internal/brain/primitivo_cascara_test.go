// ============================================================
// CARACTERIZACIÓN DE LA CÁSCARA DEL PRIMITIVO ×3 — 2026-12-15
//
// Amarra la conducta común de MLP, atención y transformer
// antes de compartirla: umbral por defecto, Aprender vacío,
// sin entrenar todo es anomalía y perdida sin preparar.
// La matemática de cada peldaño no se mueve; su examen es
// el de siempre (tabla, variantes, duda, determinismo).
// ============================================================

package brain

import (
	"math"
	"testing"
)

func TestCascaraUmbralPorDefecto(t *testing.T) {
	for _, u := range []float32{0, -1} {
		if got := NuevoClasificadorMLP(u).Umbral(); got != 0.5 {
			t.Errorf("MLP umbral %v -> %v, esperaba 0.5", u, got)
		}
		if got := NuevoClasificadorAtencion(u).Umbral(); got != 0.5 {
			t.Errorf("atención umbral %v -> %v, esperaba 0.5", u, got)
		}
		if got := NuevoClasificadorTransformer(u).Umbral(); got != 0.5 {
			t.Errorf("transformer umbral %v -> %v, esperaba 0.5", u, got)
		}
	}
	if got := NuevoClasificadorMLP(0.7).Umbral(); got != 0.7 {
		t.Errorf("MLP umbral 0.7 -> %v", got)
	}
	if got := NuevoClasificadorAtencion(0.7).Umbral(); got != 0.7 {
		t.Errorf("atención umbral 0.7 -> %v", got)
	}
	if got := NuevoClasificadorTransformer(0.7).Umbral(); got != 0.7 {
		t.Errorf("transformer umbral 0.7 -> %v", got)
	}
}

func TestCascaraSinEntrenarTodoAnomalia(t *testing.T) {
	ev := Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"}
	veredictos := map[string]Veredicto{
		"mlp":         NuevoClasificadorMLP(0.5).Clasificar(ev),
		"atencion":    NuevoClasificadorAtencion(0.5).Clasificar(ev),
		"transformer": NuevoClasificadorTransformer(0.5).Clasificar(ev),
	}
	for nombre, v := range veredictos {
		f := laTabla[ClaseAnomalia]
		if v.Clase != ClaseAnomalia || v.Avisa != f.Avisa || v.Motor != f.Motor || v.Confianza != 0 {
			t.Errorf("%s sin entrenar: %+v, esperaba anomalía confianza 0", nombre, v)
		}
	}
}

func TestCascaraAprenderVacioNoEntrena(t *testing.T) {
	ev := Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"}
	mlp := NuevoClasificadorMLP(0.5)
	mlp.Aprender(nil)
	aten := NuevoClasificadorAtencion(0.5)
	aten.Aprender(nil)
	trans := NuevoClasificadorTransformer(0.5)
	trans.Aprender(nil)
	for nombre, v := range map[string]Veredicto{
		"mlp": mlp.Clasificar(ev), "atencion": aten.Clasificar(ev), "transformer": trans.Clasificar(ev),
	} {
		if v.Clase != ClaseAnomalia || v.Confianza != 0 {
			t.Errorf("%s tras Aprender vacío: %+v", nombre, v)
		}
	}
}

func TestCascaraPerdidaSinPrepararEsInfinito(t *testing.T) {
	ejemplos := corpusSemilla()[:2]
	if p := NuevoClasificadorMLP(0.5).perdida(ejemplos); !math.IsInf(p, 1) {
		t.Errorf("MLP perdida sin preparar = %v", p)
	}
	if p := NuevoClasificadorAtencion(0.5).perdida(ejemplos); !math.IsInf(p, 1) {
		t.Errorf("atención perdida sin preparar = %v", p)
	}
	if p := NuevoClasificadorTransformer(0.5).perdida(ejemplos); !math.IsInf(p, 1) {
		t.Errorf("transformer perdida sin preparar = %v", p)
	}
}

// La perdida con cero ejemplos es infinito declarado en
// los tres peldaños (bajas familia 4: antes atención y
// transformer dividían entre cero y rendían NaN).
func TestCascaraPerdidaVaciaConductaExacta(t *testing.T) {
	ejemplos := corpusSemilla()
	mlp := NuevoClasificadorMLP(0.5)
	mlp.preparar(ejemplos)
	if p := mlp.perdida(nil); !math.IsInf(p, 1) {
		t.Errorf("MLP perdida vacía = %v, esperaba +Inf", p)
	}
	aten := NuevoClasificadorAtencion(0.5)
	aten.preparar(ejemplos)
	if p := aten.perdida(nil); !math.IsInf(p, 1) {
		t.Errorf("atención perdida vacía = %v, esperaba +Inf", p)
	}
	trans := NuevoClasificadorTransformer(0.5)
	trans.preparar(ejemplos)
	if p := trans.perdida(nil); !math.IsInf(p, 1) {
		t.Errorf("transformer perdida vacía = %v, esperaba +Inf", p)
	}
}
