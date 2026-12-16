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
	return parsearMeminfo(string(crudo))
}

// parsearMeminfo exige MemTotal y MemAvailable legibles: sin
// MemAvailable el disponible quedaba en 0 y la RAM salía al
// 100% inventado (bajas familia 6). Dato ausente se declara
// error, no se disfraza de medida.
func parsearMeminfo(crudo string) (Memoria, error) {
	var m Memoria
	var totalOK, disponibleOK bool
	for _, linea := range strings.Split(crudo, "\n") {
		campos := strings.Fields(linea)
		if len(campos) < 2 || (campos[0] != "MemTotal:" && campos[0] != "MemAvailable:") {
			continue
		}
		v, err := strconv.ParseUint(campos[1], 10, 64)
		if err != nil {
			return Memoria{}, fmt.Errorf("%s ilegible en /proc/meminfo: %w", campos[0], err)
		}
		if campos[0] == "MemTotal:" {
			m.TotalKB, totalOK = v, true
		} else {
			m.DisponibleKB, disponibleOK = v, true
		}
	}
	if !totalOK || m.TotalKB == 0 {
		return Memoria{}, fmt.Errorf("sin MemTotal legible en /proc/meminfo")
	}
	if !disponibleOK {
		return Memoria{}, fmt.Errorf("sin MemAvailable en /proc/meminfo: uso de RAM desconocido")
	}
	if m.DisponibleKB > m.TotalKB {
		return Memoria{}, fmt.Errorf("MemAvailable mayor que MemTotal en /proc/meminfo")
	}
	m.UsadaPct = 100 * (1 - float64(m.DisponibleKB)/float64(m.TotalKB))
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
