package planner

import (
	"context"
	"testing"

	"igor/internal/tools"
)

// Repasada alta 5: «lote-1» no autoriza cualquier argumento
// que declare «lote-1»; la aprobación casa con la acción
// exacta (herramienta + etiqueta + argumentos).
func TestAprobacionNoAutorizaOtrosArgumentos(t *testing.T) {
	b := nuevoBancoSupervisor()
	// Aprobación concedida solo con la etiqueta, sin argumentos.
	b.ap.Conceder("prueba.destruir", "lote-1", "etiqueta sola")
	plan := TareaPlan{Titulo: "otros argumentos", Pasos: []Paso{
		{Herramienta: "prueba.leer"},
		{Herramienta: "prueba.destruir", ClaveAccion: "lote-1",
			Argumentos:   tools.Argumentos{"uids": "7"},
			VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
	}}
	inf := b.ejecutor().Ejecutar(context.Background(), petSinAprobacion, plan)
	if inf.Completo || b.destruidas != 0 {
		t.Fatalf("etiqueta sola no debía autorizar argumentos: %+v destruidas=%d", inf, b.destruidas)
	}
	// Concedida para la acción exacta, sí corre una vez.
	paso := plan.Pasos[1]
	clave, errTexto := claveReal(paso)
	if errTexto != "" {
		t.Fatal(errTexto)
	}
	b.ap.Conceder("prueba.destruir", clave, "acción exacta")
	inf = b.ejecutor().Ejecutar(context.Background(), petSinAprobacion, plan)
	if !inf.Completo || b.destruidas != 1 {
		t.Fatalf("acción exacta aprobada debía correr: %+v destruidas=%d", inf, b.destruidas)
	}
}

// Repasada alta 7: el supervisor cuenta aprobaciones; un
// plan que necesita dos y tiene una se detiene antes del
// primer efecto, no a medias.
func TestSupervisorCuentaAprobaciones(t *testing.T) {
	b := nuevoBancoSupervisor()
	paso1 := Paso{Herramienta: "prueba.destruir", ClaveAccion: "lote-1",
		Argumentos:   tools.Argumentos{"uids": "7"},
		VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}
	paso2 := paso1
	paso2.VerificarEspera = "otro valor"
	clave, _ := claveReal(paso1)
	b.ap.Conceder("prueba.destruir", clave, "una sola")
	plan := TareaPlan{Titulo: "dos efectos una aprobación", Pasos: []Paso{
		{Herramienta: "prueba.leer"}, paso1, paso2,
	}}
	inf := b.ejecutor().Ejecutar(context.Background(), petSinAprobacion, plan)
	if inf.Completo || inf.Detencion != DetencionPuerta {
		t.Fatalf("debía detenerse en la puerta en evaluación: %+v", inf)
	}
	if b.destruidas != 0 || b.leidas != 0 {
		t.Fatalf("ningún paso debía correr: leidas=%d destruidas=%d", b.leidas, b.destruidas)
	}
}
