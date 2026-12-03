package tools

import (
	"context"
	"strings"
	"testing"
)

// T-02: la herramienta que declara su esquema no se ejecuta
// con argumentos ausentes o de otro tipo: el registro los
// rechaza antes de despachar, nombrando el argumento.
func TestRegistroValidaElEsquema(t *testing.T) {
	r := NuevoRegistro()
	r.DebeRegistrar(HerramientaFunc{
		NombreH: "prueba.hacer",
		ArgumentosH: []ArgumentoSpec{
			{Nombre: "comando", Tipo: ArgTexto},
			{Nombre: "veces", Tipo: ArgEntero, Opcional: true},
		},
		Funcion: func(_ context.Context, args Argumentos) (Resultado, error) {
			return Resultado{Texto: "hecho: " + args.Texto("comando")}, nil
		},
	})
	ctx := context.Background()
	if _, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{}); err == nil || !strings.Contains(err.Error(), "comando") {
		t.Fatalf("sin el argumento requerido debía fallar nombrándolo: %v", err)
	}
	if _, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{"comando": 42}); err == nil {
		t.Fatal("con el argumento de otro tipo debía fallar")
	}
	if _, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{"comando": "ls", "veces": "tres"}); err == nil {
		t.Fatal("el opcional, si viene, también debe casar con su tipo")
	}
	res, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{"comando": "ls"})
	if err != nil || res.Texto != "hecho: ls" {
		t.Fatalf("con los argumentos en regla debía ejecutarse: %v %q", err, res.Texto)
	}
}
