package planner

import (
	"context"
	"fmt"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/security"
	"igor/internal/tools"
)

// diarioFalso es el DiarioPasos de las pruebas: un mapa en
// memoria con los registros previos que el caso pida.
type diarioFalso struct {
	previos       map[int]memory.PasoRegistrado
	inicios       map[int]string
	previosInicio map[int]string
	cierres       map[int]bool
	errInicio     error
}

func nuevoDiarioFalso() *diarioFalso {
	return &diarioFalso{
		previos:       map[int]memory.PasoRegistrado{},
		inicios:       map[int]string{},
		previosInicio: map[int]string{},
		cierres:       map[int]bool{},
	}
}

func (d *diarioFalso) Registrados(context.Context) (map[int]memory.PasoRegistrado, error) {
	return d.previos, nil
}

func (d *diarioFalso) AnotarInicio(_ context.Context, indice int, huella string, previo string) error {
	if d.errInicio != nil {
		return d.errInicio
	}
	d.inicios[indice] = huella
	d.previosInicio[indice] = previo
	return nil
}

func (d *diarioFalso) AnotarCierre(_ context.Context, indice int, verificado bool) error {
	d.cierres[indice] = verificado
	return nil
}

// S-05: con diario, el paso registrado como hecho no se repite
// y cada paso nuevo anota su inicio y su cierre.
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
	diario := nuevoDiarioFalso()
	diario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: HuellaPaso(plan.Pasos[0]), Estado: memory.PasoHecho, Verificado: true}
	inf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, diario)
	if !inf.Completo {
		t.Fatalf("el plan debe completarse: %+v", inf)
	}
	if llamadas != 1 {
		t.Fatalf("el paso del diario no se repite: la herramienta corrió %d veces", llamadas)
	}
	if diario.inicios[1] == "" || !diario.cierres[1] {
		t.Fatalf("el paso nuevo anota inicio y cierre verificado: %v %v", diario.inicios, diario.cierres)
	}
}

// bancoReconciliacion monta una herramienta que escribe con
// contador de ejecuciones y su verificación con la salida
// dada, para los casos de reconciliación.
func bancoReconciliacion(salidaVerif string, ejecuciones *int) *tools.Registro {
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.escribir",
		PermisoH: tools.PermisoEscritura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			*ejecuciones++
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
	return registro
}

func pasoReconciliable() Paso {
	return Paso{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}
}

// S-05: un paso que quedó iniciado en un corte y cuyo efecto
// YA ocurrió se reconcilia por su verificación: se cierra sin
// repetirse.
func TestReconciliaEfectoYaAplicado(t *testing.T) {
	ejecuciones := 0
	registro := bancoReconciliacion("el archivo existe", &ejecuciones)
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	paso := pasoReconciliable()
	diario := nuevoDiarioFalso()
	diario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: HuellaPaso(paso), Estado: memory.PasoIniciado}
	inf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
	if !inf.Completo {
		t.Fatalf("el plan reconciliado debe completarse: %+v", inf)
	}
	if ejecuciones != 0 {
		t.Fatalf("el efecto ya aplicado no se repite: la herramienta corrió %d veces", ejecuciones)
	}
	if !diario.cierres[0] {
		t.Fatalf("el paso reconciliado anota su cierre: %v", diario.cierres)
	}
}

// S-05: si la verificación dice que el efecto NO ocurrió, el
// paso iniciado se ejecuta por fin — una vez. La verificación
// lee el mundo: antes de escribir no hay efecto; después, sí.
func TestReconciliaEfectoAusenteEjecuta(t *testing.T) {
	ejecuciones := 0
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.escribir",
		PermisoH: tools.PermisoEscritura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			ejecuciones++
			return tools.Resultado{Texto: "escrito"}, nil
		},
	})
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			if ejecuciones > 0 {
				return tools.Resultado{Texto: "el archivo existe"}, nil
			}
			return tools.Resultado{Texto: "todavía no hay nada"}, nil
		},
	})
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	paso := pasoReconciliable()
	diario := nuevoDiarioFalso()
	diario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: HuellaPaso(paso), Estado: memory.PasoIniciado}
	inf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
	if !inf.Completo {
		t.Fatalf("con el efecto ausente el plan se ejecuta y se completa: %+v", inf)
	}
	if ejecuciones != 1 {
		t.Fatalf("el paso se ejecuta exactamente una vez: %d", ejecuciones)
	}
}

// S-05: una huella distinta en el mismo índice es otro plan:
// nada se ejecuta y el plan se detiene.
func TestReconciliaHuellaDistintaDetiene(t *testing.T) {
	ejecuciones := 0
	registro := bancoReconciliacion("el archivo existe", &ejecuciones)
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	paso := pasoReconciliable()
	diario := nuevoDiarioFalso()
	diario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: "otra-huella", Estado: memory.PasoIniciado}
	inf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
	if inf.Completo {
		t.Fatal("con la huella distinta el plan no debe completarse")
	}
	if ejecuciones != 0 {
		t.Fatalf("nada se ejecuta: %d", ejecuciones)
	}
}

// S-05: sin registro de inicio no hay ejecución: si el diario
// no puede anotar el inicio, el paso no toca el mundo.
func TestSinInicioRegistradoNoSeEjecuta(t *testing.T) {
	ejecuciones := 0
	registro := bancoReconciliacion("el archivo existe", &ejecuciones)
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	diario := nuevoDiarioFalso()
	diario.errInicio = fmt.Errorf("disco lleno")
	inf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Sin diario", Pasos: []Paso{pasoReconciliable()}}, diario)
	if inf.Completo {
		t.Fatal("sin diario el plan no debe completarse")
	}
	if ejecuciones != 0 {
		t.Fatalf("el paso no se ejecuta sin su registro de inicio: %d", ejecuciones)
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
		{Herramienta: "prueba.leer"},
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
		{Herramienta: "prueba.leer"},
		{Herramienta: "remoto.comando",
			Argumentos:   tools.Argumentos{"comando": "ls /Igor"},
			VerificarCon: "prueba.leer", VerificarEspera: "ok"},
	}})
	if !real.Completo {
		t.Fatalf("el comando aprobado, declarado tal cual, debe ejecutarse: %+v", real)
	}
}

// S-05: si el diario no puede anotar, el plan se detiene:
// con el diario por paso, el fallo al anotar el INICIO
// detiene el plan antes de que el paso toque el mundo — un
// efecto sin registro no sería reconciliable.
func TestDiarioQueFallaDetieneElPlan(t *testing.T) {
	registro, ap := bancoFrente1("ok")
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)
	plan := TareaPlan{Titulo: "dos lecturas", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.leer"},
	}}
	diario := nuevoDiarioFalso()
	diario.errInicio = fmt.Errorf("la base no responde")
	inf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, diario)
	if inf.Completo {
		t.Fatal("con el diario caído, el plan no debe completarse")
	}
	if inf.DetenidoEn != 0 {
		t.Fatalf("el plan debe detenerse en el primer paso sin anotar: %+v", inf)
	}
}
