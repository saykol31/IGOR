// Uso de CPU.
package system

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"igor/internal/tools"
)

// leerStat lee los contadores totales de /proc/stat.
func leerStat() (ocioso, total uint64, err error) {
	crudo, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0, err
	}
	for _, linea := range strings.Split(string(crudo), "\n") {
		if !strings.HasPrefix(linea, "cpu ") {
			continue
		}
		campos := strings.Fields(linea)[1:]
		for i, c := range campos {
			v, e := strconv.ParseUint(c, 10, 64)
			if e != nil {
				return 0, 0, e
			}
			total += v
			if i == 3 || i == 4 { // idle + iowait
				ocioso += v
			}
		}
		return ocioso, total, nil
	}
	return 0, 0, fmt.Errorf("sin línea de cpu en /proc/stat")
}

// UsoCPU mide el porcentaje de CPU ocupada en una ventana corta.
func UsoCPU(ctx context.Context) (float64, error) {
	o1, t1, err := leerStat()
	if err != nil {
		return 0, err
	}
	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	o2, t2, err := leerStat()
	if err != nil {
		return 0, err
	}
	dt := float64(t2 - t1)
	if dt == 0 {
		return 0, nil
	}
	return 100 * (1 - float64(o2-o1)/dt), nil
}

func herramientaCPU(ctx context.Context, _ tools.Argumentos) (tools.Resultado, error) {
	pct, err := UsoCPU(ctx)
	if err != nil {
		return tools.Resultado{}, err
	}
	return tools.Resultado{
		Texto: fmt.Sprintf("CPU al %.1f%%", pct),
		Datos: map[string]any{"uso_pct": pct},
	}, nil
}
