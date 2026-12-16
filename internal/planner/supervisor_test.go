package planner

import (
	"context"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/security"
	"igor/internal/tools"
)

// bancoSupervisor: lectura, escritura y destrucción con
// contadores, para probar que la evaluación detiene ANTES
// de que cualquier herramienta corra.
type bancoSupervisor struct {
	registro                     *tools.Registro
	ap                           *security.Aprobaciones
	leidas, escritas, destruidas int
}

func nuevoBancoSupervisor() *bancoSupervisor {
	b := &bancoSupervisor{registro: tools.NuevoRegistro(), ap: security.NuevasAprobaciones()}
	b.registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			b.leidas++
			return tools.Resultado{Texto: "el archivo existe"}, nil
		},
	})
	b.registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.escribir",
		PermisoH: tools.PermisoEscritura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			b.escritas++
			return tools.Resultado{Texto: "escrito"}, nil
		},
	})
	b.registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.destruir",
		PermisoH: tools.PermisoDestructivo,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			b.destruidas++
			return tools.Resultado{Texto: "destruido"}, nil
		},
	})
	return b
}

func (b *bancoSupervisor) ejecutor() *Ejecutor {
	return NuevoEjecutor(b.registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), b.ap), nil, nil)
}

var petSinAprobacion = contrato.Peticion{Quien: contrato.QuienEsequiel}

// O: un plan denegado en su segundo paso no ejecuta ni el
// primero — la evaluación es previa y completa.
func TestEvaluacionDetieneAntesDelPrimerPaso(t *testing.T) {
	b := nuevoBancoSupervisor()
	plan := TareaPlan{Titulo: "denegado al final", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}}
	inf := b.ejecutor().Ejecutar(context.Background(), petSinAprobacion, plan)
	if inf.Completo || inf.Detencion != DetencionPuerta || inf.DetenidoEn != 1 {
		t.Fatalf("la evaluación debía detener en la puerta, paso 2: %+v", inf)
	}
	if b.leidas != 0 || b.escritas != 0 {
		t.Fatalf("ningún paso debía correr: leídas=%d escritas=%d", b.leidas, b.escritas)
	}
}

// O: un paso con efecto sin verificación declarada se caza
// en la evaluación, no tras el efecto.
func TestEvaluacionExigeVerificacionAntesDelEfecto(t *testing.T) {
	b := nuevoBancoSupervisor()
	plan := TareaPlan{Titulo: "sin verificación", Pasos: []Paso{
		{Herramienta: "prueba.escribir"},
	}}
	inf := b.ejecutor().Ejecutar(context.Background(), petAprobada, plan)
	if inf.Completo || inf.Detencion != DetencionVerificacion {
		t.Fatalf("sin verificación, el plan no arranca: %+v", inf)
	}
	if b.escritas != 0 {
		t.Fatalf("el efecto no debía ocurrir: escritas=%d", b.escritas)
	}
}

// O: la evaluación consulta la puerta en seco — la
// aprobación destructiva se gasta una sola vez, al
// ejecutar, y la segunda corrida del mismo plan ya se
// detiene en la evaluación.
func TestEvaluacionNoConsumeLaAprobacion(t *testing.T) {
	b := nuevoBancoSupervisor()
	plan := TareaPlan{Titulo: "destruir una vez", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.destruir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}}
	clave, _ := claveReal(plan.Pasos[1])
	b.ap.Conceder("prueba.destruir", clave, "prueba del supervisor")
	ej := b.ejecutor()
	inf := ej.Ejecutar(context.Background(), petSinAprobacion, plan)
	if !inf.Completo {
		t.Fatalf("con la aprobación vigente, el plan debía completarse: %+v", inf)
	}
	if b.destruidas != 1 {
		t.Fatalf("el efecto debía ocurrir una vez: %d", b.destruidas)
	}
	otra := ej.Ejecutar(context.Background(), petSinAprobacion, plan)
	if otra.Completo || otra.Detencion != DetencionPuerta {
		t.Fatalf("consumida la aprobación, la evaluación debía detener: %+v", otra)
	}
	if b.destruidas != 1 {
		t.Fatalf("el efecto no debía repetirse: %d", b.destruidas)
	}
}

// O: el mismo efecto dos veces en un plan se caza en la
// evaluación.
func TestEvaluacionEfectoRepetidoEnElPlan(t *testing.T) {
	b := nuevoBancoSupervisor()
	paso := Paso{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}
	plan := TareaPlan{Titulo: "doble efecto", Pasos: []Paso{{Herramienta: "prueba.leer"}, paso, paso}}
	inf := b.ejecutor().Ejecutar(context.Background(), petAprobada, plan)
	if inf.Completo || inf.DetenidoEn != 2 {
		t.Fatalf("el efecto repetido debía detener el plan en la evaluación: %+v", inf)
	}
	if b.escritas != 0 {
		t.Fatalf("ningún efecto debía ocurrir: %d", b.escritas)
	}
}

// Q: un plan con efectos y sin observación previa se
// detiene en la evaluación; el mismo plan abriendo con
// una lectura se completa. OBSERVAR es fase, no consejo.
func TestObservarEsFasePreviaAlEfecto(t *testing.T) {
	b := nuevoBancoSupervisor()
	efecto := Paso{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}
	sin := b.ejecutor().Ejecutar(context.Background(), petAprobada,
		TareaPlan{Titulo: "a ciegas", Pasos: []Paso{efecto}})
	if sin.Completo || sin.Detencion != DetencionVerificacion {
		t.Fatalf("sin OBSERVAR, el plan no arranca: %+v", sin)
	}
	if b.escritas != 0 {
		t.Fatalf("el efecto no debía ocurrir: %d", b.escritas)
	}
	con := b.ejecutor().Ejecutar(context.Background(), petAprobada,
		TareaPlan{Titulo: "mirando primero", Pasos: []Paso{{Herramienta: "prueba.leer"}, efecto}})
	if !con.Completo {
		t.Fatalf("con su observación, el plan debía completarse: %+v", con)
	}
	if b.escritas != 1 {
		t.Fatalf("el efecto debía ocurrir una vez: %d", b.escritas)
	}
}

// S: remoto.comando ya no existe — un plan que lo propone
// se detiene en la evaluación como herramienta desconocida,
// sin ejecutar nada. Los comandos arbitrarios se retiraron;
// quedan las operaciones con nombre.
func TestComandoArbitrarioYaNoExiste(t *testing.T) {
	b := nuevoBancoSupervisor()
	plan := TareaPlan{Titulo: "a la antigua", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "remoto.comando", Argumentos: tools.Argumentos{"comando": "ls /Igor"},
			VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}}
	inf := b.ejecutor().Ejecutar(context.Background(), petAprobada, plan)
	if inf.Completo || inf.DetenidoEn != 1 || !strings.Contains(inf.Motivo, "no está en el registro") {
		t.Fatalf("el comando arbitrario debía morir en la evaluación: %+v", inf)
	}
	if b.leidas != 0 {
		t.Fatalf("ningún paso debía correr: %d", b.leidas)
	}
}
