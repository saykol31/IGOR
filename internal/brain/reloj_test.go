package brain

import (
	"strings"
	"testing"
	"time"
)

// El sello de ahora: con el reloj fijado, la ventana dice la
// fecha y la hora en español — el modelo ya no puede decir
// que no sabe qué hora es.
func TestEnsamblarEstampaLaHora(t *testing.T) {
	arena := Presupuesto{
		VentanaTotal: 4096,
		Reserva:      256,
		Regiones: map[string]int{
			RegionIdentidad:    384,
			RegionTarea:        192,
			RegionMemoria:      1920,
			RegionObservacion:  768,
			RegionConversacion: 384,
			RegionContingencia: 192,
		},
		Ahora: func() time.Time {
			return time.Date(2026, 12, 4, 14, 34, 0, 0, time.Local)
		},
	}
	sistema, _ := arena.Ensamblar(Partes{Identidad: "Soy Igor.", Tarea: "¿qué hora es?"})
	if !strings.Contains(sistema, "## Ahora\nEs viernes, 4 de diciembre de 2026 — 14:34, hora de la casa.") {
		t.Errorf("la ventana debe estampar la hora de la casa; sistema:\n%s", sistema)
	}
}

// Los nombres del calendario: el domingo y la madrugada se
// nombran bien (las tablas no se corren un índice).
func TestLineaAhoraDomingoMadrugada(t *testing.T) {
	arena := Presupuesto{Ahora: func() time.Time {
		return time.Date(2026, 12, 6, 0, 5, 0, 0, time.Local)
	}}
	if got := arena.lineaAhora(); got != "Es domingo, 6 de diciembre de 2026 — 00:05, hora de la casa." {
		t.Errorf("línea de ahora = %q", got)
	}
}

// Sin reloj inyectado, el sello sale del reloj del sistema:
// no revienta y trae la marca de la casa.
func TestLineaAhoraRelojDelSistema(t *testing.T) {
	arena := Presupuesto{}
	if got := arena.lineaAhora(); !strings.HasSuffix(got, "hora de la casa.") {
		t.Errorf("sin reloj inyectado debe sellar con el del sistema; got %q", got)
	}
}
