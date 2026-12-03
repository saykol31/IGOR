// La observabilidad: Igor vigila la casa y también a sí mismo.
package monitor

import (
	"context"
	"sync"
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
	// avisador se fija y se lee bajo mu (C-07): el difusor se
	// conecta después del arranque, con la vigilia ya corriendo.
	avisador Avisador
	mu       sync.RWMutex
	periodo  time.Duration
	// La memoria de las alertas (C-04): fallos consecutivos por
	// servicio y cuándo se avisó de él por última vez. Viven en
	// la goroutine de la vigilia: solo unaPasada los toca.
	fallos    map[string]int
	avisadoEn map[string]time.Time
}

// fallosParaAvisar es cuántos chequeos seguidos deben fallar
// antes de avisar de un servicio caído (C-04), y
// enfriamientoAviso cuánto espera la misma caída antes de
// volver a avisar: una caída de una hora no son doce alertas.
const (
	fallosParaAvisar  = 2
	enfriamientoAviso = time.Hour
)

// NuevoMonitor crea el vigilante. El periodo por defecto es de
// cinco minutos: vigilar no es atosigar.
func NuevoMonitor(b Registro, chequeo ChequeoSalud, avisador Avisador, periodo time.Duration) *Monitor {
	if periodo <= 0 {
		periodo = 5 * time.Minute
	}
	return &Monitor{bitacora: b, chequeo: chequeo, avisador: avisador, periodo: periodo,
		fallos: map[string]int{}, avisadoEn: map[string]time.Time{}}
}

// FijarAvisador conecta el canal de avisos (el flujo 2) una vez
// creado el difusor: el monitor nace con el arranque y el difusor
// llega con la capa de comunicación. La fijación va bajo llave
// (C-07): la vigilia puede estar avisando en el mismo instante.
func (m *Monitor) FijarAvisador(a Avisador) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.avisador = a
}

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
	m.mu.RLock()
	avisador := m.avisador
	m.mu.RUnlock()
	// Una alerta no nace de un solo chequeo (C-04): hacen
	// falta dos fallos seguidos del mismo servicio — un
	// tropiezo no es una caída, y la falsa «Servicio caído»
	// de Jellyfin del 2026-12-01 nació de uno solo — y,
	// avisada una vez, la misma caída no se repite hasta
	// pasado el enfriamiento. La recuperación limpia la
	// cuenta: la próxima caída vuelve a contar desde cero.
	ahora := time.Now()
	for _, s := range salud.Servicios {
		if s.Estado != "caido" {
			delete(m.fallos, s.Nombre)
			delete(m.avisadoEn, s.Nombre)
			continue
		}
		m.fallos[s.Nombre]++
		if m.fallos[s.Nombre] < fallosParaAvisar {
			continue
		}
		if ultimo, ok := m.avisadoEn[s.Nombre]; ok && ahora.Sub(ultimo) < enfriamientoAviso {
			continue
		}
		m.avisadoEn[s.Nombre] = ahora
		if avisador != nil {
			avisador.Avisar(Alerta{Nivel: NivelVigilar,
				Titulo:  "Servicio caído: " + s.Nombre,
				Detalle: s.Detalle})
		}
	}
}
