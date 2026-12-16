package contador

import (
	"strings"
	"testing"
	"time"
)

// Medias de la repasada (2026-12-15): revisión y techo en el
// resumen del consumo, y techo en la proyección del informe.
func TestResumenRevisionMandaYTecho(t *testing.T) {
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	crudo := []byte(
		"'x,12/14/2026,12/15/2026 10:00:00,1,2,30.5'\n" +
			"'x,12/14/2026,12/14/2026 09:00:00,1,2,99.9'\n" +
			"'x,12/13/2026,12/14/2026 09:00:00,1,2,99999'\n")
	resumen, err := ResumenConsumo(crudo, ahora, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resumen, "30,5") {
		t.Errorf("la revisión más nueva debe mandar:\n%s", resumen)
	}
	if strings.Contains(resumen, "99999") || strings.Contains(resumen, "99,9") {
		t.Errorf("entró la fila vieja o la absurda:\n%s", resumen)
	}
}

func TestInformeProyeccionConTecho(t *testing.T) {
	inf := Informe{DiasTotales: 30, DiaDelCiclo: 10, Proyeccion: 99999}
	if err := inf.validar(); err == nil {
		t.Fatal("una proyección absurda pasó la validación")
	}
	inf.Proyeccion = 1040
	if err := inf.validar(); err != nil {
		t.Fatalf("proyección en banda rechazada: %v", err)
	}
}
