package jobs

import (
	"context"
	"testing"
)

// J: la vuelta que el ciclo encola no hereda la
// aprobación de la petición que abrió el ciclo: cada
// plan nuevo para en la puerta como cualquier trabajo
// sin aprobación.
func TestCicloNoHeredaLaAprobacion(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "segunda mirada", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer otra vez"}]}`,
	}}
	cola, _, trabajador := mundoDelCiclo(t, c)
	encolarVueltaUno(t, cola) // nace con ConAprobacion: true
	ctx := context.Background()
	if _, err := trabajador.atenderUno(ctx); err != nil {
		t.Fatal(err)
	}
	siguiente, hay, err := cola.Reclamar(ctx)
	if err != nil || !hay {
		t.Fatalf("la vuelta 2 debió quedar encolada: hay=%v err=%v", hay, err)
	}
	if siguiente.Peticion.ConAprobacion {
		t.Fatal("la vuelta 2 heredó la aprobación de la petición que abrió el ciclo")
	}
}
