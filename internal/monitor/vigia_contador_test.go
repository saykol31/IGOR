package monitor

import (
	"context"
	"testing"
	"time"

	"igor/internal/contador"
)

type avisadorFalso struct{ alertas []Alerta }

func (a *avisadorFalso) Avisar(al Alerta) { a.alertas = append(a.alertas, al) }

func vigiaDePrueba(inf contador.Informe, hora time.Time) (*VigiaContador, *avisadorFalso) {
	avisador := &avisadorFalso{}
	v := NuevaVigiaContador(nil, func(context.Context) (contador.Informe, error) {
		return inf, nil
	}, time.Minute)
	v.FijarAvisador(avisador)
	v.ahora = func() time.Time { return hora }
	return v, avisador
}

var tarde = time.Date(2026, 12, 20, 15, 0, 0, 0, time.Local)
var manana = time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)

func TestVigiaAvisaElPase(t *testing.T) {
	v, avisador := vigiaDePrueba(contador.Informe{
		Alerta: "PASE", AlertaMensaje: "Ya no se alcanza.",
		Proyeccion: 1200, DiaDelCiclo: 20, DiasTotales: 29}, tarde)
	v.unaPasada(context.Background())
	if len(avisador.alertas) != 1 {
		t.Fatalf("alertas: %d, quiero 1", len(avisador.alertas))
	}
	if avisador.alertas[0].Nivel != NivelActuar {
		t.Errorf("nivel: %v, quiero actuar", avisador.alertas[0].Nivel)
	}
	// La misma pasada otra vez: el mismo aviso no se repite.
	v.unaPasada(context.Background())
	if len(avisador.alertas) != 1 {
		t.Errorf("alertas tras repetir: %d, quiero 1", len(avisador.alertas))
	}
}

func TestVigiaCallaEnLaManana(t *testing.T) {
	v, avisador := vigiaDePrueba(contador.Informe{Alerta: "PASE"}, manana)
	v.unaPasada(context.Background())
	if len(avisador.alertas) != 0 {
		t.Error("antes de las 14:15 no se mira: el dato sería el de ayer")
	}
}

func TestVigiaCallaEnBanda(t *testing.T) {
	v, avisador := vigiaDePrueba(contador.Informe{Proyeccion: 1020, PBanda: 0.9}, tarde)
	v.unaPasada(context.Background())
	if len(avisador.alertas) != 0 {
		t.Error("en banda: silencio")
	}
}

func TestVigiaReavisaTrasVolverALaBanda(t *testing.T) {
	inf := contador.Informe{Alerta: "EMPUJE", AlertaMensaje: "Falta."}
	v, avisador := vigiaDePrueba(inf, tarde)
	v.unaPasada(context.Background())
	// El ciclo vuelve a la banda: la clave se limpia.
	v.chequeo = func(context.Context) (contador.Informe, error) {
		return contador.Informe{Proyeccion: 1010}, nil
	}
	v.unaPasada(context.Background())
	// Y si el empuje renace, se avisa de nuevo.
	v.chequeo = func(context.Context) (contador.Informe, error) { return inf, nil }
	v.unaPasada(context.Background())
	if len(avisador.alertas) != 2 {
		t.Errorf("alertas: %d, quiero 2 (empuje, silencio, empuje)", len(avisador.alertas))
	}
}
