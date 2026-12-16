package planner

import (
	"context"
	"testing"

	"igor/internal/memory"
	"igor/internal/security"
)

// Alta 25: el efecto ya estaba ANTES del paso (el previo del
// diario ya era el valor esperado): un reinicio que nunca corrió
// no se salda como aplicado. Queda no verificable, sin ejecutar
// y sin cerrar.
func TestReconciliaEfectoPreexistenteNoSalda(t *testing.T) {
	ejecuciones := 0
	registro := bancoReconciliacion("el archivo existe", &ejecuciones)
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	paso := pasoReconciliable()
	diario := nuevoDiarioFalso()
	diario.previos[0] = memory.PasoRegistrado{
		Indice: 0, Huella: HuellaPaso(paso), Estado: memory.PasoIniciado,
		Previo: "el archivo existe",
	}
	inf := ej.EjecutarConDiario(context.Background(), petAprobada,
		TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
	if inf.Completo {
		t.Fatalf("efecto preexistente no debe completar: %+v", inf)
	}
	if inf.Detencion != DetencionVerificacion {
		t.Fatalf("debió quedar no verificable: %+v", inf)
	}
	if ejecuciones != 0 {
		t.Fatalf("no debió ejecutar a ciegas: %d", ejecuciones)
	}
	if diario.cierres[0] {
		t.Fatal("no debió anotar cierre")
	}
}

// Alta 25: sin previo registrado tampoco hay transición que
// pruebe que el efecto ocurrió en la ventana del paso.
func TestReconciliaSinPrevioNoSalda(t *testing.T) {
	ejecuciones := 0
	registro := bancoReconciliacion("el archivo existe", &ejecuciones)
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	paso := pasoReconciliable()
	diario := nuevoDiarioFalso()
	diario.previos[0] = memory.PasoRegistrado{
		Indice: 0, Huella: HuellaPaso(paso), Estado: memory.PasoIniciado,
	}
	inf := ej.EjecutarConDiario(context.Background(), petAprobada,
		TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
	if inf.Completo || ejecuciones != 0 || diario.cierres[0] {
		t.Fatalf("sin previo no se salda: completo=%v ejecuciones=%d cierres=%v",
			inf.Completo, ejecuciones, diario.cierres)
	}
}
