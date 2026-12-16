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
	// El enfriamiento del ruido de la memoria caída, y el reloj
	// (inyectable para las pruebas, como el de la vigía).
	ahora            func() time.Time
	memoriaMal       bool
	memoriaAvisadoEn time.Time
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
		fallos: map[string]int{}, avisadoEn: map[string]time.Time{}, ahora: time.Now}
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
	ahora := time.Now()
	if m.ahora != nil {
		ahora = m.ahora()
	}
	// La memoria caída se dice una vez y luego con el mismo
	// enfriamiento que las alertas: una línea por pasada es
	// ruido que entierra la bitácora (familia 6). La
	// recuperación rearma el aviso.
	if !salud.MemoriaOK {
		if m.bitacora != nil && (!m.memoriaMal ||
			ahora.Sub(m.memoriaAvisadoEn) >= enfriamientoAviso) {
			m.bitacora.Error("monitor: la memoria no responde")
			m.memoriaAvisadoEn = ahora
		}
		m.memoriaMal = true
	} else {
		m.memoriaMal = false
	}
	m.mu.RLock()
	avisador := m.avisador
	m.mu.RUnlock()
	// Una alerta no nace de un solo chequeo (C-04): hacen
	// falta dos fallos seguidos del mismo servicio — un
	// tropiezo no es una caída, y la falsa «Servicio caído»
	// de Jellyfin del 2026-12-01 nació de uno solo — y,
	// avisada una vez, la misma caída no se repite hasta
	// pasado el enfriamiento. Solo «activo» es recuperación y
	// limpia la cuenta: degradado o desconocido ni suman ni
	// limpian (familia 6). Un servicio duplicado en la misma
	// pasada cuenta una vez (manda la primera lectura), y el
	// que desaparece de la pasada no conserva cuenta ni
	// enfriamiento para cuando reaparezca.
	vistos := map[string]bool{}
	for _, s := range salud.Servicios {
		if vistos[s.Nombre] {
			continue
		}
		vistos[s.Nombre] = true
		switch s.Estado {
		case "activo":
			delete(m.fallos, s.Nombre)
			delete(m.avisadoEn, s.Nombre)
		case "caido":
			m.fallos[s.Nombre]++
			if m.fallos[s.Nombre] < fallosParaAvisar {
				continue
			}
			if ultimo, ok := m.avisadoEn[s.Nombre]; ok && ahora.Sub(ultimo) < enfriamientoAviso {
				continue
			}
			if avisador == nil {
				// Sin avisador conectado el aviso no se
				// consume: cuando el difusor llegue, la
				// caída aún se anuncia (medias repasada).
				continue
			}
			m.avisadoEn[s.Nombre] = ahora
			avisador.Avisar(Alerta{Nivel: NivelVigilar,
				Titulo:  "Servicio caído: " + s.Nombre,
				Detalle: s.Detalle})
		}
	}
	for nombre := range m.fallos {
		if !vistos[nombre] {
			delete(m.fallos, nombre)
		}
	}
	for nombre := range m.avisadoEn {
		if !vistos[nombre] {
			delete(m.avisadoEn, nombre)
		}
	}
}
