package monitor

import (
	"context"
	"testing"

	"igor/internal/contrato"
)

type avisadorContador struct{ n int }

func (a *avisadorContador) Avisar(Alerta) { a.n++ }

func chequeoCon(estado string) ChequeoSalud {
	return func(context.Context) SaludCasa {
		return SaludCasa{MemoriaOK: true, Servicios: []contrato.Servicio{
			{Nombre: "jellyfin", Estado: estado, Detalle: "no responde"},
		}}
	}
}

// C-04: un solo chequeo fallido no avisa; el segundo seguido
// sí; el tercero no repite (enfriamiento); la recuperación
// limpia la cuenta y la próxima caída vuelve a avisar a su
// segundo fallo.
func TestAlertaExigeDosFallosYEnfria(t *testing.T) {
	avisador := &avisadorContador{}
	m := NuevoMonitor(nil, chequeoCon("caido"), avisador, 0)
	m.unaPasada(context.Background())
	if avisador.n != 0 {
		t.Fatalf("un solo fallo no debe avisar: %d avisos", avisador.n)
	}
	m.unaPasada(context.Background())
	if avisador.n != 1 {
		t.Fatalf("el segundo fallo seguido debe avisar: %d avisos", avisador.n)
	}
	m.unaPasada(context.Background())
	if avisador.n != 1 {
		t.Fatalf("la misma caída no se repite en el enfriamiento: %d avisos", avisador.n)
	}
	m.chequeo = chequeoCon("activo")
	m.unaPasada(context.Background()) // la recuperación limpia la cuenta
	m.chequeo = chequeoCon("caido")
	m.unaPasada(context.Background())
	if avisador.n != 1 {
		t.Fatalf("tras recuperarse, el primer fallo de la nueva caída no avisa: %d", avisador.n)
	}
	m.unaPasada(context.Background())
	if avisador.n != 2 {
		t.Fatalf("la nueva caída avisa a su segundo fallo: %d avisos", avisador.n)
	}
}
