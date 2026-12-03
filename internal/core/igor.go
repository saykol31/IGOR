// El ciclo del agente: observar, interpretar, planificar, actuar, verificar.
package core

import (
	"context"
	"sync"

	"igor/internal/brain"
	"igor/internal/jobs"
	"igor/internal/memory"
	"igor/internal/monitor"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
	"igor/internal/tools/remote"
)

// Igor es el hipotálamo: identidad, memoria, seguridad y servicios.
// No es el modelo — es el sistema que organiza la inteligencia del
// modelo y la convierte en trabajo coordinado. Todas las piezas
// cuelgan de aquí y se apagan en orden.
type Igor struct {
	Cfg     *Config
	Log     *Bitacora
	Memoria *memory.Almacen
	// Dataset es el archivo de ejemplos buenos (la pieza
	// del dataset): la leña del adaptador del futuro.
	Dataset *memory.Dataset
	// URLJellyfin es la dirección del Jellyfin de la casa para
	// el pulso de salud (R-6).
	URLJellyfin string

	Cerebro       brain.Cerebro // el cauce serial sobre Qwen
	ClienteQwen   *brain.ClienteQwen
	Arrendamiento *Arrendamiento

	Registro     *tools.Registro
	Brazo        *remote.Brazo
	Puerta       *security.Puerta
	Aprobaciones *security.Aprobaciones
	Planificador *planner.Planificador
	Ejecutor     *planner.Ejecutor
	Cola         *jobs.Cola
	Coordinador  *Coordinador
	Monitor      *monitor.Monitor

	cancelar context.CancelFunc
	wg       sync.WaitGroup
}

// Salud toma el pulso de la casa desde las piezas de Igor.
func (i *Igor) Salud(ctx context.Context) monitor.SaludCasa {
	s := monitor.SaludCasa{}
	s.MemoriaOK = i.Memoria.Salud(ctx) == nil
	if i.ClienteQwen != nil {
		extremo, despierto := i.ClienteQwen.Salud(ctx)
		if despierto {
			s.Cerebro = extremo
		}
	}
	// Los servicios que el monitor vigila (R-6): Jellyfin por su
	// HTTP y los de la Legion por el brazo — Docker, Samba y el
	// contenedor de poste. Sin brazo, solo va Jellyfin.
	s.Servicios = append(s.Servicios, monitor.ChequeoJellyfin(ctx, i.URLJellyfin))
	if i.Brazo != nil {
		s.Servicios = append(s.Servicios, i.Brazo.ServiciosRemotos(ctx)...)
	}
	return s
}
