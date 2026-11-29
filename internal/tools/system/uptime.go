// Tiempo encendido y carga media.
package system

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"igor/internal/tools"
)

// Encendido devuelve los segundos desde el arranque y la carga media.
func Encendido() (segundos float64, carga [3]float64, err error) {
	crudo, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, carga, err
	}
	campos := strings.Fields(string(crudo))
	if len(campos) > 0 {
		segundos, _ = strconv.ParseFloat(campos[0], 64)
	}
	crudoCarga, err := os.ReadFile("/proc/loadavg")
	if err == nil {
		campos = strings.Fields(string(crudoCarga))
		for i := 0; i < 3 && i < len(campos); i++ {
			carga[i], _ = strconv.ParseFloat(campos[i], 64)
		}
	}
	return segundos, carga, nil
}

func herramientaUptime(_ context.Context, _ tools.Argumentos) (tools.Resultado, error) {
	seg, carga, err := Encendido()
	if err != nil {
		return tools.Resultado{}, err
	}
	dias := int(seg) / 86400
	horas := (int(seg) % 86400) / 3600
	return tools.Resultado{
		Texto: fmt.Sprintf("Encendida desde hace %d días y %d horas; carga %.2f %.2f %.2f",
			dias, horas, carga[0], carga[1], carga[2]),
		Datos: map[string]any{"segundos": seg, "carga": carga},
	}, nil
}

// Temperaturas lee las zonas térmicas del kernel (milésimas de grado).
// Si la máquina no expone zonas, devuelve la lista vacía sin error:
// un sentido que falta se declara, no se inventa.
func Temperaturas() (map[string]int, error) {
	salida := map[string]int{}
	zonas, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	for _, z := range zonas {
		tipo, err1 := os.ReadFile(filepath.Join(z, "type"))
		temp, err2 := os.ReadFile(filepath.Join(z, "temp"))
		if err1 != nil || err2 != nil {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(string(temp)))
		if err != nil {
			continue
		}
		salida[strings.TrimSpace(string(tipo))] = v / 1000
	}
	return salida, nil
}

func herramientaTemperatura(_ context.Context, _ tools.Argumentos) (tools.Resultado, error) {
	temps, err := Temperaturas()
	if err != nil {
		return tools.Resultado{}, err
	}
	if len(temps) == 0 {
		return tools.Resultado{Texto: "Sin zonas térmicas legibles en esta máquina.", Datos: temps}, nil
	}
	var partes []string
	for nombre, t := range temps {
		partes = append(partes, fmt.Sprintf("%s: %d °C", nombre, t))
	}
	return tools.Resultado{Texto: strings.Join(partes, "; "), Datos: temps}, nil
}
