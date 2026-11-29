// La observabilidad: Igor vigila la casa y también a sí mismo.
package monitor

import (
	"context"
	"time"
)

// Registro es lo que el monitor necesita de la bitácora de Igor
// (la interfaz vive donde se consume: así el monitor no depende
// del núcleo y el núcleo puede colgar el monitor sin ciclos).
type Registro interface {
	Error(formato string, args ...any)
}

// Monitor es el vigilante de fondo: cada cierto tiempo toma el
// pulso de la casa y avisa si algo se tuerce. No decide ni
// ejecuta: observa y avisa (el paso Observar del ciclo, en
// continuo).
type Monitor struct {
	bitacora Registro
	chequeo  ChequeoSalud
	avisador Avisador
	periodo  time.Duration
}

// NuevoMonitor crea el vigilante. El periodo por defecto es de
// cinco minutos: vigilar no es atosigar.
func NuevoMonitor(b Registro, chequeo ChequeoSalud, avisador Avisador, periodo time.Duration) *Monitor {
	if periodo <= 0 {
		periodo = 5 * time.Minute
	}
	return &Monitor{bitacora: b, chequeo: chequeo, avisador: avisador, periodo: periodo}
}

// FijarAvisador conecta el canal de avisos (el flujo 2) una vez
// creado el difusor: el monitor nace con el arranque y el difusor
// llega con la capa de comunicación.
func (m *Monitor) FijarAvisador(a Avisador) { m.avisador = a }

// Vigilar corre el bucle hasta que el contexto se cancela.
func (m *Monitor) Vigilar(ctx context.Context) {
	reloj := time.NewTicker(m.periodo)
	defer reloj.Stop()
	m.unaPasada(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-reloj.C:
			m.unaPasada(ctx)
		}
	}
}

// unaPasada toma el pulso y avisa de los servicios caídos.
func (m *Monitor) unaPasada(ctx context.Context) {
	if m.chequeo == nil {
		return
	}
	salud := m.chequeo(ctx)
	if !salud.MemoriaOK && m.bitacora != nil {
		m.bitacora.Error("monitor: la memoria no responde")
	}
	for _, s := range salud.Servicios {
		if s.Estado == "caido" && m.avisador != nil {
			m.avisador.Avisar(Alerta{Nivel: NivelVigilar,
				Titulo:  "Servicio caído: " + s.Nombre,
				Detalle: s.Detalle})
		}
	}
}
