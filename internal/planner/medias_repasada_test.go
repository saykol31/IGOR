package planner

import (
	"context"
	"errors"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
)

// Medias repasada: en un plan reanudado, la lectura ya
// hecha ES la observación; el supervisor no detiene el
// efecto por «sin OBSERVAR».
func TestSupervisorCuentaLecturaPreviaComoObservacion(t *testing.T) {
	b := nuevoBancoSupervisor()
	plan := TareaPlan{Titulo: "reanudado", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}}
	previos := map[int]memory.PasoRegistrado{
		0: {Indice: 0, Huella: HuellaPaso(plan.Pasos[0]), Estado: memory.PasoHecho, Verificado: true},
	}
	inf, detenido := b.ejecutor().EvaluarPlan(petAprobada, plan, previos)
	if detenido {
		t.Fatalf("la lectura previa debió contar como observación: %+v", inf)
	}
}

// Medias repasada: un efecto ya hecho en el diario entra
// en el mapa de duplicados; repetirlo se caza antes.
func TestSupervisorCazaEfectoRepetidoDelDiario(t *testing.T) {
	b := nuevoBancoSupervisor()
	escribir := Paso{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}
	plan := TareaPlan{Titulo: "repite", Pasos: []Paso{
		escribir,
		{Herramienta: "prueba.leer"},
		escribir,
	}}
	previos := map[int]memory.PasoRegistrado{
		0: {Indice: 0, Huella: HuellaPaso(escribir), Estado: memory.PasoHecho, Verificado: true},
	}
	inf, detenido := b.ejecutor().EvaluarPlan(petAprobada, plan, previos)
	if !detenido {
		t.Fatalf("repetir el efecto del diario debió detenerse: %+v", inf)
	}
}

// Medias repasada: la aprobación expresa no se consume si
// el paso nunca corre (el diario no pudo anotar su inicio).
func TestAprobacionNoSeConsumeSiElPasoNoCorre(t *testing.T) {
	b := nuevoBancoSupervisor()
	escribir := Paso{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}
	clave, _ := claveReal(escribir)
	b.ap.ConcederPara("prueba.escribir", clave, "escribir una vez", contrato.QuienEsequiel)
	plan := TareaPlan{Titulo: "con aprobación", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		escribir,
	}}
	diario := nuevoDiarioFalso()
	diario.errInicioEn = map[int]error{1: errors.New("disco lleno")}
	inf := b.ejecutor().EjecutarConDiario(context.Background(),
		contrato.Peticion{Quien: contrato.QuienEsequiel}, plan, diario)
	if inf.Completo {
		t.Fatalf("sin diario no debió completar: %+v", inf)
	}
	if b.escritas != 0 {
		t.Fatalf("el efecto no debió correr: %d", b.escritas)
	}
	if n := b.ap.ContarVigentes("prueba.escribir", clave, contrato.QuienEsequiel); n != 1 {
		t.Fatalf("la aprobación debió seguir viva: quedan %d", n)
	}
}

// Medias repasada: un plan vacío con «final» no se marca
// completo por declaración del modelo.
func TestPlanVacioConFinalNoCompleta(t *testing.T) {
	b := nuevoBancoSupervisor()
	inf := b.ejecutor().Ejecutar(context.Background(), petAprobada,
		TareaPlan{Titulo: "vacío", Final: "ya está hecho, créeme"})
	if inf.Completo {
		t.Fatalf("plan vacío no debió completar: %+v", inf)
	}
}
