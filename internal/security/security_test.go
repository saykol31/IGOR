package security

import (
	"context"
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

func herramientaDePrueba(nivel tools.Permiso) tools.Herramienta {
	return tools.HerramientaFunc{
		NombreH:  "prueba.herramienta",
		PermisoH: nivel,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "hecho"}, nil
		},
	}
}

func TestLecturaLibre(t *testing.T) {
	p := NuevaPuerta(PoliticaDeLaCasa(), NuevasAprobaciones())
	v := p.Autorizar(contrato.Peticion{Quien: contrato.QuienSistema}, herramientaDePrueba(tools.PermisoLectura), "")
	if !v.Permitido {
		t.Fatal("la lectura debe ser libre")
	}
}

func TestEscrituraExigeAprobacion(t *testing.T) {
	p := NuevaPuerta(PoliticaDeLaCasa(), NuevasAprobaciones())
	sin := p.Autorizar(contrato.Peticion{Quien: contrato.QuienEsequiel}, herramientaDePrueba(tools.PermisoEscritura), "")
	if sin.Permitido {
		t.Fatal("escribir sin aprobación no debe pasar")
	}
	con := p.Autorizar(contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}, herramientaDePrueba(tools.PermisoEscritura), "")
	if !con.Permitido {
		t.Fatal("escribir con aprobación de Esequiel debe pasar")
	}
}

func TestDestructivoExigeAprobacionExpresa(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	h := herramientaDePrueba(tools.PermisoDestructivo)
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	if v := p.Autorizar(pet, h, "cmd-1"); v.Permitido {
		t.Fatal("lo destructivo sin aprobación expresa no debe pasar")
	}
	ap.Conceder("prueba.herramienta", "cmd-1", "la acción concreta")
	if v := p.Autorizar(pet, h, "cmd-1"); !v.Permitido {
		t.Fatal("con aprobación expresa para esa acción debe pasar")
	}
	if v := p.Autorizar(pet, h, "cmd-2"); v.Permitido {
		t.Fatal("la aprobación es para una acción, no para la familia")
	}
}

// R-2: autorizar una acción destructiva consume su aprobación;
// la misma aprobación no autoriza una segunda ejecución.
func TestDestructivoConsumeLaAprobacion(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	h := herramientaDePrueba(tools.PermisoDestructivo)
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	ap.Conceder("prueba.herramienta", "cmd-1", "una sola vez")
	if v := p.Autorizar(pet, h, "cmd-1"); !v.Permitido {
		t.Fatal("la primera ejecución con aprobación expresa debe pasar")
	}
	if v := p.Autorizar(pet, h, "cmd-1"); v.Permitido {
		t.Fatal("la aprobación ya se consumió: la segunda ejecución no debe pasar")
	}
}

// R-2: la clave de acción es exacta — una llamada sin clave no
// casa nunca con una aprobación concedida con clave.
func TestClaveEstrictaSinClaveNoCasa(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	h := herramientaDePrueba(tools.PermisoDestructivo)
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	ap.Conceder("prueba.herramienta", "cmd-1", "con clave")
	if v := p.Autorizar(pet, h, ""); v.Permitido {
		t.Fatal("sin clave no se casa con una aprobación con clave")
	}
}
