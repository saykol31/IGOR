// Uso de memoria RAM.
package system

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"igor/internal/tools"
)

// Memoria resume el estado de la RAM según /proc/meminfo.
type Memoria struct {
	TotalKB      uint64  `json:"total_kb"`
	DisponibleKB uint64  `json:"disponible_kb"`
	UsadaPct     float64 `json:"usada_pct"`
}

// LeerMemoria interpreta /proc/meminfo.
func LeerMemoria() (Memoria, error) {
	crudo, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return Memoria{}, err
	}
	var m Memoria
	for _, linea := range strings.Split(string(crudo), "\n") {
		campos := strings.Fields(linea)
		if len(campos) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(campos[1], 10, 64)
		switch campos[0] {
		case "MemTotal:":
			m.TotalKB = v
		case "MemAvailable:":
			m.DisponibleKB = v
		}
	}
	if m.TotalKB > 0 {
		m.UsadaPct = 100 * (1 - float64(m.DisponibleKB)/float64(m.TotalKB))
	}
	return m, nil
}

func herramientaRAM(_ context.Context, _ tools.Argumentos) (tools.Resultado, error) {
	m, err := LeerMemoria()
	if err != nil {
		return tools.Resultado{}, err
	}
	return tools.Resultado{
		Texto: fmt.Sprintf("RAM al %.1f%% (%.1f de %.1f GiB)",
			m.UsadaPct,
			float64(m.TotalKB-m.DisponibleKB)/1048576,
			float64(m.TotalKB)/1048576),
		Datos: m,
	}, nil
}
