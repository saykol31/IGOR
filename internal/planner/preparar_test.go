package planner

import (
	"context"
	"errors"
	"testing"

	"igor/internal/security"
	"igor/internal/tools"
)

// bancoPreparar: un mundo con un archivo que no existe; la
// escritura lo crea y la lectura lo comprueba. Si la
// lectura falla, el previo no se puede observar.
type bancoPreparar struct {
	registro  *tools.Registro
	existe    bool
	fallaLeer bool
	escritas  int
}

func nuevoBancoPreparar() *bancoPreparar {
	b := &bancoPreparar{registro: tools.NuevoRegistro()}
	b.registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			if b.fallaLeer {
				return tools.Resultado{}, errors.New("no se puede mirar")
			}
			if b.existe {
				return tools.Resultado{Texto: "el archivo existe"}, nil
			}
			return tools.Resultado{Texto: "no existe"}, nil
		},
	})
	b.registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.mirar",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "mirado"}, nil
		},
	})
	b.registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.escribir",
		PermisoH: tools.PermisoEscritura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			b.escritas++
			b.existe = true
			return tools.Resultado{Texto: "escrito"}, nil
		},
	})
	return b
}

func (b *bancoPreparar) ejecutor() *Ejecutor {
	return NuevoEjecutor(b.registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
}

// P: el diario guarda el estado inicial observado antes
// del efecto — «no existe» — y el plan se completa.
func TestPrepararRegistraElEstadoInicial(t *testing.T) {
	b := nuevoBancoPreparar()
	diario := nuevoDiarioFalso()
	plan := TareaPlan{Titulo: "crear", Pasos: []Paso{
		{Herramienta: "prueba.mirar"},
		{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}}
	inf := b.ejecutor().EjecutarConDiario(context.Background(), petAprobada, plan, diario)
	if !inf.Completo {
		t.Fatalf("el plan debía completarse: %+v", inf)
	}
	if previo := diario.previosInicio[1]; previo != "no existe" {
		t.Fatalf("el diario debía guardar el estado inicial «no existe»: %q", previo)
	}
	if b.escritas != 1 {
		t.Fatalf("el efecto debía ocurrir una vez: %d", b.escritas)
	}
}

// P: sin estado inicial observable no hay efecto — el plan
// se detiene como no verificable y la escritura no corre.
func TestPrepararSinObservacionNoHayEfecto(t *testing.T) {
	b := nuevoBancoPreparar()
	b.fallaLeer = true
	diario := nuevoDiarioFalso()
	plan := TareaPlan{Titulo: "crear a ciegas", Pasos: []Paso{
		{Herramienta: "prueba.mirar"},
		{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}}
	inf := b.ejecutor().EjecutarConDiario(context.Background(), petAprobada, plan, diario)
	if inf.Completo || inf.Detencion != DetencionVerificacion {
		t.Fatalf("sin previo observable, el plan no arranca: %+v", inf)
	}
	if b.escritas != 0 {
		t.Fatalf("el efecto no debía ocurrir: %d", b.escritas)
	}
}
