package jobs

import (
	"context"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
)

// mundoCierres: como el mundo del ciclo, con una herramienta
// que escribe además de la que lee.
func mundoCierres(t *testing.T, c brain.Cerebro) (*Cola, *memory.Almacen, *Trabajador) {
	t.Helper()
	cola, almacen := colaDePrueba(t)
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.escribir",
		PermisoH: tools.PermisoEscritura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "escrito"}, nil
		},
	})
	puerta := security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones())
	ejecutor := planner.NuevoEjecutor(registro, puerta, almacen, bitacoraNula{})
	arena := brain.Presupuesto{
		VentanaTotal: 1000000, Reserva: 256,
		Regiones: map[string]int{
			brain.RegionIdentidad: 10000, brain.RegionTarea: 900000,
			brain.RegionMemoria: 10000, brain.RegionObservacion: 10000,
			brain.RegionConversacion: 10000, brain.RegionContingencia: 192,
			brain.RegionReserva: 256,
		},
	}
	trabajador := NuevoTrabajador(cola, ejecutor, nil)
	trabajador.FijarCiclo(planner.NuevoPlanificador(c, registro, arena, "identidad de prueba"))
	return cola, almacen, trabajador
}

func encolarPlan(t *testing.T, cola *Cola, plan planner.TareaPlan, pet contrato.Peticion) {
	t.Helper()
	_, err := cola.EncolarTrabajo(context.Background(), Trabajo{
		Plan: plan, Ciclo: true, Vuelta: 1, Peticion: pet,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func tareasEn(t *testing.T, a *memory.Almacen, estado string) []memory.Tarea {
	t.Helper()
	ts, err := a.TareasPorEstado(context.Background(), estado, 20)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

// B04-4: un plan frenado por la puerta no se replanifica:
// el ciclo no continúa desde una vuelta no verificada, y
// el cerebro ni siquiera es consultado.
func TestCicloNoReplanificaTrasLaPuerta(t *testing.T) {
	c := &cerebroGuion{}
	cola, almacen, trabajador := mundoCierres(t, c)
	plan := planner.TareaPlan{
		Titulo: "escribir algo", Objetivo: "escribir en la casa",
		Pasos: []planner.Paso{{
			Herramienta: "prueba.escribir", VerificarCon: "prueba.leer",
			VerificarEspera: "leído",
		}},
	}
	// Sin aprobación en la petición: la puerta frena la
	// escritura.
	encolarPlan(t, cola, plan, contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "prueba"})
	drenar(t, trabajador)
	if c.llamadas != 0 {
		t.Fatalf("tras la puerta, el planificador no debió ser consultado: %d llamadas", c.llamadas)
	}
	if n := len(tareasEn(t, almacen, memory.TareaEnEspera)); n != 1 {
		t.Fatalf("el trabajo debió quedar en espera de autorización: %d", n)
	}
}

// B04-2: si la replanificación falla, el trabajo no cierra
// como verificado: el plan se verificó, el objetivo queda
// sin determinar, y el cierre es «no verificable».
func TestCicloReplanFallidaCierraNoVerificable(t *testing.T) {
	c := &cerebroGuion{} // sin respuestas: Replanificar falla
	cola, almacen, trabajador := mundoCierres(t, c)
	plan := planner.TareaPlan{
		Titulo: "primera mirada", Objetivo: "mirar la casa",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer", Descripcion: "leer"}},
	}
	encolarPlan(t, cola, plan, contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "prueba", ConAprobacion: true})
	drenar(t, trabajador)
	if n := len(tareasEn(t, almacen, memory.TareaVerificada)); n != 0 {
		t.Fatalf("ningún trabajo debió cerrar verificado: %d", n)
	}
	nv := tareasEn(t, almacen, memory.TareaNoVerificable)
	if len(nv) != 1 {
		t.Fatalf("el trabajo debió cerrar no verificable: %d", len(nv))
	}
	if !strings.Contains(nv[0].Detalle, "sin determinar") {
		t.Errorf("el detalle no dice que el objetivo queda sin determinar: %s", nv[0].Detalle)
	}
}

// B04-1: un replán vacío y sin declaración no cierra el
// objetivo: ni «objetivo cerrado» ni trabajo verificado.
func TestCicloVacioSinFinalNoCierra(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "nada", "pasos": []}`,
	}}
	cola, almacen, trabajador := mundoCierres(t, c)
	plan := planner.TareaPlan{
		Titulo: "primera mirada", Objetivo: "mirar la casa",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer", Descripcion: "leer"}},
	}
	encolarPlan(t, cola, plan, contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "prueba", ConAprobacion: true})
	drenar(t, trabajador)
	if n := len(tareasEn(t, almacen, memory.TareaVerificada)); n != 0 {
		t.Fatalf("el vacío sin declaración no debió verificar nada: %d", n)
	}
	if n := len(tareasEn(t, almacen, memory.TareaNoVerificable)); n != 1 {
		t.Fatalf("el trabajo debió cerrar no verificable: %d", n)
	}
}
