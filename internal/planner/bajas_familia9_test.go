package planner

import (
	"testing"

	"igor/internal/tools"
)

// Bajas familia 9: campos con \x00 no colisionan en la
// huella — mover el \x00 de un campo al siguiente es otro
// paso, no el mismo.
func TestHuellaPasoSinColisionPorNulos(t *testing.T) {
	a := Paso{Herramienta: "a\x00b"}
	b := Paso{Herramienta: "a"}
	if huellaDe(a, "c") == huellaDe(b, "b\x00c") {
		t.Fatal("dos pasos distintos con \\x00 en campos distintos comparten huella")
	}
	c := Paso{Herramienta: "herr", VerificarCon: "v\x00x", VerificarEspera: "y"}
	d := Paso{Herramienta: "herr", VerificarCon: "v", VerificarEspera: "x\x00y"}
	if huellaDe(c, "clave") == huellaDe(d, "clave") {
		t.Fatal("verificar_con/espera con \\x00 colisionan")
	}
}

// Bajas familia 9: un argumento que no se puede codificar
// a JSON no se traga — dos pasos con argumentos distintos
// no codificables no comparten huella con todo vacío.
func TestHuellaPasoErrorDeMarshalNoSeTraga(t *testing.T) {
	a := Paso{Herramienta: "herr", Argumentos: tools.Argumentos{"x": make(chan int)}}
	b := Paso{Herramienta: "herr", Argumentos: tools.Argumentos{"y": make(chan int)}}
	if huellaDe(a, "clave") == huellaDe(b, "clave") {
		t.Fatal("argumentos distintos no codificables comparten huella")
	}
	c := Paso{Herramienta: "herr", VerificarArgs: tools.Argumentos{"x": make(chan int)}}
	d := Paso{Herramienta: "herr", VerificarArgs: tools.Argumentos{"y": make(chan int)}}
	if huellaDe(c, "clave") == huellaDe(d, "clave") {
		t.Fatal("verificar_args distintos no codificables comparten huella")
	}
}

// La forma histórica se conserva para pasos normales: las
// huellas ya guardadas en el diario siguen casando.
func TestHuellaPasoNormalConservaFormaHistorica(t *testing.T) {
	paso := Paso{Herramienta: "herr", Argumentos: tools.Argumentos{"a": "1"},
		VerificarCon: "mirar", VerificarArgs: tools.Argumentos{"b": "2"},
		VerificarEspera: "bien"}
	// sha256 de: herr\x00clave\x00mirar\x00bien\x00{"a":"1"}\x00{"b":"2"}
	const historica = "b78b4dc8b1753f72e643b91395ed80642a18ae82cc50b421e0ca41234c163369"
	if h := huellaDe(paso, "clave"); h != historica {
		t.Fatalf("la huella normal cambió de forma: %q, histórica %q", h, historica)
	}
}
