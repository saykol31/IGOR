package planner

import (
	"context"
	"fmt"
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
		func(hechos int) error { diario = append(diario, hechos); return nil })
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

// bancoFrente1 monta un registro con una herramienta que
// escribe, una de lectura que hace de verificación con la
// salida dada, y el remoto.comando.
func bancoFrente1(salidaVerif string) (*tools.Registro, *security.Aprobaciones) {
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.escribir",
		PermisoH: tools.PermisoEscritura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "escrito"}, nil
		},
	})
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: salidaVerif}, nil
		},
	})
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "remoto.comando",
		PermisoH: tools.PermisoDestructivo,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "remoto hecho"}, nil
		},
	})
	return registro, security.NuevasAprobaciones()
}

var petAprobada = contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}

// S-01: un paso que escribe sin verificación declarada no se
// da por hecho; con verificación cuyo efecto no aparece en la
// salida, tampoco; con el efecto presente, el plan cierra.
func TestEscribirExigeVerificacionConEfecto(t *testing.T) {
	registro, ap := bancoFrente1("el archivo existe")
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)

	sin := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "sin", Pasos: []Paso{
		{Herramienta: "prueba.escribir"},
	}})
	if sin.Completo {
		t.Fatal("escribir sin verificación no debe completar el plan")
	}
	sinEfecto := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "sin efecto", Pasos: []Paso{
		{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo NO existe"},
	}})
	if sinEfecto.Completo {
		t.Fatal("una verificación cuya salida no contiene el efecto esperado no debe completar el plan")
	}
	con := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "con", Pasos: []Paso{
		{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}})
	if !con.Completo {
		t.Fatalf("con la verificación y su efecto, el plan debe completarse: %+v", con)
	}
}

// S-02: en remoto.comando la aprobación es para el comando
// real: una clave declarada que no es el comando detiene el
// paso sin consumir la aprobación, la aprobación de un comando
// no abre otro, y el comando aprobado pasa tal cual.
func TestRemotoComandoClaveEsElComando(t *testing.T) {
	registro, ap := bancoFrente1("ok")
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)
	ap.Conceder("remoto.comando", "ls /Igor", "el comando aprobado")

	mentira := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "mentira", Pasos: []Paso{
		{Herramienta: "remoto.comando", ClaveAccion: "ls /Igor",
			Argumentos:   tools.Argumentos{"comando": "rm -rf /Igor"},
			VerificarCon: "prueba.leer", VerificarEspera: "ok"},
	}})
	if mentira.Completo {
		t.Fatal("una clave que no es el comando real no debe ejecutar nada")
	}
	otro := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "otro", Pasos: []Paso{
		{Herramienta: "remoto.comando",
			Argumentos:   tools.Argumentos{"comando": "cat /Igor/config.json"},
			VerificarCon: "prueba.leer", VerificarEspera: "ok"},
	}})
	if otro.Completo {
		t.Fatal("la aprobación de un comando no abre otro comando")
	}
	real := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "real", Pasos: []Paso{
		{Herramienta: "remoto.comando",
			Argumentos:   tools.Argumentos{"comando": "ls /Igor"},
			VerificarCon: "prueba.leer", VerificarEspera: "ok"},
	}})
	if !real.Completo {
		t.Fatalf("el comando aprobado, declarado tal cual, debe ejecutarse: %+v", real)
	}
}

// S-05: si el diario no puede anotar un paso hecho, el plan se
// detiene en ese paso: seguir dejaría un efecto sin anotar que
// se repetiría al recuperar.
func TestDiarioQueFallaDetieneElPlan(t *testing.T) {
	registro, ap := bancoFrente1("ok")
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)
	plan := TareaPlan{Titulo: "dos lecturas", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.leer"},
	}}
	inf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, 0,
		func(hechos int) error { return fmt.Errorf("la base no responde") })
	if inf.Completo {
		t.Fatal("con el diario caído, el plan no debe completarse")
	}
	if inf.DetenidoEn != 0 {
		t.Fatalf("el plan debe detenerse en el primer paso sin anotar: %+v", inf)
	}
}
