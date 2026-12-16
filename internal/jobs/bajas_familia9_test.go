package jobs

import (
	"context"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/planner"
)

// Bajas familia 9: un trabajo cualquiera cuyo objetivo diga
// «Vigilia revision-corta» no es la vigilia — el texto del
// objetivo es adivinable y no puede saldar su deuda. La
// corrida de verdad se reconoce por la marca del sobre.
func TestObjetivoDeVigiliaNoReconoceImpostor(t *testing.T) {
	cola, _ := colaDePrueba(t)
	ctx := context.Background()
	plan := planner.TareaPlan{Titulo: "Revisión de la casa", Objetivo: "mirar",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer"}}}
	desde := time.Now().Add(-time.Minute)
	if _, err := cola.EncolarTrabajo(ctx, Trabajo{Plan: plan,
		Peticion: contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "api",
			Objetivo: "Vigilia revision-corta"}}); err != nil {
		t.Fatal(err)
	}
	existe, err := cola.TrabajoDeLaVigiliaDesde(ctx, "revision-corta", desde)
	if err != nil {
		t.Fatal(err)
	}
	if existe {
		t.Fatal("un trabajo con el objetivo adivinado se reconoció como la vigilia")
	}
	// La corrida marcada sí se reconoce, y solo con su nombre.
	if _, err := cola.EncolarTrabajoVigilia(ctx, Trabajo{Plan: plan,
		Peticion: contrato.Peticion{Quien: contrato.QuienSistema, Canal: "interno",
			Objetivo: "Vigilia revision-corta"}}, "revision-corta"); err != nil {
		t.Fatal(err)
	}
	existe, err = cola.TrabajoDeLaVigiliaDesde(ctx, "revision-corta", desde)
	if err != nil || !existe {
		t.Fatalf("la corrida marcada debió reconocerse: existe=%v err=%v", existe, err)
	}
	existe, err = cola.TrabajoDeLaVigiliaDesde(ctx, "revision-larga", desde)
	if err != nil || existe {
		t.Fatalf("la marca de otra vigilia no debe casar: existe=%v err=%v", existe, err)
	}
}
