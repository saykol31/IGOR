package planner

import (
	"context"
	"testing"

	"igor/internal/contrato"
	"igor/internal/security"
	"igor/internal/tools"
)

// R-5: con diario, los pasos ya hechos no se repiten y cada paso
// terminado se anota en el acto.
func TestEjecutarConDiarioNoRepite(t *testing.T) {
	llamadas := 0
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			llamadas++
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), nil), nil, nil)
	plan := TareaPlan{Titulo: "Dos lecturas", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.leer"},
	}}
	var diario []int
	inf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, 1,
		func(hechos int) { diario = append(diario, hechos) })
	if !inf.Completo {
		t.Fatalf("el plan debe completarse: %+v", inf)
	}
	if llamadas != 1 {
		t.Fatalf("el paso del diario no se repite: la herramienta corrió %d veces", llamadas)
	}
	if len(diario) != 1 || diario[0] != 2 {
		t.Fatalf("el diario anota el paso 2 al terminar: %v", diario)
	}
}
