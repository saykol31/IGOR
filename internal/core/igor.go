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
	return s
}
