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
	return parsearStat(string(crudo))
}

// parsearStat interpreta la línea «cpu» de /proc/stat: user,
// nice, system, idle, iowait, irq, softirq, steal, guest,
// guest_nice. guest y guest_nice ya están contados dentro de
// user y nice; sumarlos otra vez doblaba ese tiempo en el
// total y rebajaba el uso (bajas familia 6).
func parsearStat(crudo string) (ocioso, total uint64, err error) {
	for _, linea := range strings.Split(crudo, "\n") {
		if !strings.HasPrefix(linea, "cpu ") {
			continue
		}
		campos := strings.Fields(linea)[1:]
		if len(campos) < 5 {
			return 0, 0, fmt.Errorf("línea de cpu incompleta en /proc/stat: %q", linea)
		}
		for i, c := range campos {
			v, e := strconv.ParseUint(c, 10, 64)
			if e != nil {
				return 0, 0, e
			}
			if i < 8 { // hasta steal; guest/guest_nice ya van dentro
				total += v
			}
			if i == 3 || i == 4 { // idle + iowait
				ocioso += v
			}
		}
		return ocioso, total, nil
	}
	return 0, 0, fmt.Errorf("sin línea de cpu en /proc/stat")
}

// calcularUsoCPU saca el porcentaje entre dos lecturas. Una
// ventana sin ticks no es 0% medido: es no medido, y se
// declara error en vez de inventar el cero (bajas familia 6).
func calcularUsoCPU(o1, t1, o2, t2 uint64) (float64, error) {
	if t2 <= t1 {
		return 0, fmt.Errorf("sin ticks de CPU en la ventana de medida")
	}
	if o2 < o1 || o2-o1 > t2-t1 {
		return 0, fmt.Errorf("contadores de CPU inconsistentes entre lecturas")
	}
	return 100 * (1 - float64(o2-o1)/float64(t2-t1)), nil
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
	return calcularUsoCPU(o1, t1, o2, t2)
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
