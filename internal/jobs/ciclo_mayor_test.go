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

// mundoMayor: el mundo de los cierres, con contador de
// escrituras — la acción cuyo efecto no debe repetirse.
func mundoMayor(t *testing.T, c brain.Cerebro, escrituras *int) (*Cola, *memory.Almacen, *Trabajador) {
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
			*escrituras++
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

var pasoEscritura = planner.Paso{
	Herramienta: "prueba.escribir", VerificarCon: "prueba.leer",
	VerificarEspera: "leído",
}

// B04-3: si el planificador vuelve a proponer en la vuelta
// 2 el mismo paso con efecto de la vuelta 1, el ciclo se
// detiene sin repetirlo: la acción corre una sola vez y el
// trabajo cierra no verificable, con el motivo dicho.
func TestCicloNoRepitePasoConEfecto(t *testing.T) {
	escrituras := 0
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "otra vez lo mismo", "pasos": [{"herramienta": "prueba.leer"}, {"herramienta": "prueba.escribir", "verificar_con": "prueba.leer", "verificar_espera": "leído"}]}`,
	}}
	cola, almacen, trabajador := mundoMayor(t, c, &escrituras)
	plan := planner.TareaPlan{
		Titulo: "escribir una vez", Objetivo: "escribir en la casa",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer"}, pasoEscritura},
	}
	encolarPlan(t, cola, plan, contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "prueba", ConAprobacion: true})
	drenar(t, trabajador)
	if escrituras != 1 {
		t.Fatalf("la acción con efecto debió correr una sola vez: %d", escrituras)
	}
	if n := len(tareasEn(t, almacen, memory.TareaPendiente)); n != 0 {
		t.Fatalf("no debió nacer la vuelta repetida: %d pendientes", n)
	}
	nv := tareasEn(t, almacen, memory.TareaNoVerificable)
	if len(nv) != 1 || !strings.Contains(nv[0].Detalle, "repite un paso") {
		t.Fatalf("el ciclo debió cerrarse no verificable por repetición: %v", nv)
	}
}

// B04-3: la ventana de duplicación — si seguirCiclo corre
// dos veces para la misma vuelta (un corte entre encolar
// la siguiente y cerrar esta), la siguiente nace una sola
// vez: el mayor la reconoce.
func TestCicloNoDuplicaLaVuelta(t *testing.T) {
	escrituras := 0
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "segunda mirada", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer"}]}`,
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
	inf := planner.Informe{Completo: true, Pasos: []planner.ResultadoPaso{
		{Paso: plan.Pasos[0], Verificado: true},
	}}
	if _, destino := trabajador.seguirCiclo(ctx, idRaiz, trabajo, inf); destino != "" {
		t.Fatalf("la primera continuación no debió desviar el cierre: %q", destino)
	}
	resultado, _ := trabajador.seguirCiclo(ctx, idRaiz, trabajo, inf)
	if !strings.Contains(resultado, "no se duplica") {
		t.Fatalf("la segunda continuación debió reconocer la vuelta ya encolada: %s", resultado)
	}
	if n := len(tareasEn(t, almacen, memory.TareaPendiente)); n != 2 {
		t.Fatalf("debían existir solo la raíz y una vuelta 2: %d pendientes", n)
	}
}
