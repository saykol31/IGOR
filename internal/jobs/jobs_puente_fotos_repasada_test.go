package jobs

import (
	"context"
	"strings"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
)

// Alta 19: la intención -1 quedó anotada, la vuelta sí nació y el
// corte llegó antes de anotar su id. Al continuar, la cola misma
// debe reconocer esa vuelta: no nace una copia.
func TestMayorMenosUnoNoDuplicaVueltaYaEncolada(t *testing.T) {
	escrituras := 0
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "segunda mirada", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer"}]}`,
	}}
	cola, almacen, trabajador := mundoMayor(t, c, &escrituras)
	ctx := context.Background()
	plan := planner.TareaPlan{
		Titulo: "primera mirada", Objetivo: "mirar la casa",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer", Descripcion: "leer"}},
	}
	trabajo := Trabajo{
		Plan: plan, Ciclo: true, Vuelta: 1,
		Peticion: contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "prueba", ConAprobacion: true},
	}
	idRaiz, err := cola.EncolarTrabajo(ctx, trabajo)
	if err != nil {
		t.Fatal(err)
	}
	trabajo.Plan.ID = idRaiz
	// La vuelta 2 nació en el intento anterior...
	idVuelta, err := cola.EncolarTrabajo(ctx, Trabajo{
		Plan: planner.TareaPlan{Titulo: "segunda mirada", Objetivo: "mirar la casa",
			Pasos: []planner.Paso{{Herramienta: "prueba.leer", Descripcion: "leer"}}},
		Peticion: trabajo.Peticion, Ciclo: true, Vuelta: 2, CicloRaiz: idRaiz,
	})
	if err != nil {
		t.Fatal(err)
	}
	// ...pero el mayor solo guardó la intención.
	if err := cola.AnotarMayorDelCiclo(ctx, idRaiz, mayorCiclo{
		Pasos: map[string]int{}, Vueltas: map[int]int64{2: -1},
	}); err != nil {
		t.Fatal(err)
	}
	inf := planner.Informe{Completo: true, Pasos: []planner.ResultadoPaso{
		{Paso: plan.Pasos[0], Verificado: true},
	}}
	resultado, destino := trabajador.seguirCiclo(ctx, idRaiz, trabajo, inf)
	if destino != "" || !strings.Contains(resultado, "no se duplica") {
		t.Fatalf("la vuelta ya encolada debió reconocerse: destino=%q resultado=%s", destino, resultado)
	}
	if n := len(tareasEn(t, almacen, memory.TareaPendiente)); n != 2 {
		t.Fatalf("debían existir solo raíz y una vuelta 2: %d pendientes", n)
	}
	mayor, err := cola.MayorDelCiclo(ctx, idRaiz)
	if err != nil {
		t.Fatal(err)
	}
	if mayor.Vueltas[2] != idVuelta {
		t.Fatalf("el mayor debió reconciliar el id real %d: %v", idVuelta, mayor.Vueltas)
	}
}

// Alta 20: con más de 50 verificadas viejas, la tarea reciente de
// la vigilia sigue reconociéndose como entregada.
func TestTrabajoDeLaVigiliaTrasCincuentaViejas(t *testing.T) {
	cola, almacen := colaDePrueba(t)
	ctx := context.Background()
	plan := planner.TareaPlan{Titulo: "Revisión de la casa", Objetivo: "mirar",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer"}}}
	for i := 0; i < 55; i++ {
		id, err := cola.EncolarTrabajo(ctx, Trabajo{Plan: plan,
			Peticion: contrato.Peticion{Quien: contrato.QuienSistema, Objetivo: "otra cosa"}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := almacen.CambiarEstadoTarea(ctx, id, memory.TareaPendiente, memory.TareaVerificada, "vieja"); err != nil {
			t.Fatal(err)
		}
	}
	desde := time.Now().Add(-time.Minute)
	// Marcada como corrida de la vigilia (bajas familia 9).
	id, err := cola.EncolarTrabajoVigilia(ctx, Trabajo{Plan: plan,
		Peticion: contrato.Peticion{Quien: contrato.QuienSistema, Objetivo: "Vigilia revision-corta"}}, "revision-corta")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := almacen.CambiarEstadoTarea(ctx, id, memory.TareaPendiente, memory.TareaVerificada, "reciente"); err != nil {
		t.Fatal(err)
	}
	existe, err := cola.TrabajoDeLaVigiliaDesde(ctx, "revision-corta", desde)
	if err != nil {
		t.Fatal(err)
	}
	if !existe {
		t.Fatal("la corrida reciente debió reconocerse tras 55 verificadas viejas")
	}
}
