// Tiempo encendido y carga media.
package system

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"igor/internal/tools"
)

// Encendido devuelve los segundos desde el arranque y la carga
// media. Lo ilegible es error: antes un uptime o una carga que
// no parseaban salían como cero medido (bajas familia 6).
func Encendido() (segundos float64, carga [3]float64, err error) {
	crudo, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, carga, err
	}
	if segundos, err = parsearUptime(string(crudo)); err != nil {
		return 0, carga, err
	}
	crudoCarga, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0, carga, err
	}
	carga, err = parsearLoadavg(string(crudoCarga))
	return segundos, carga, err
}

func numeroNoNegativo(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("número ilegible: %q", s)
	}
	return v, nil
}

func parsearUptime(crudo string) (float64, error) {
	campos := strings.Fields(crudo)
	if len(campos) == 0 {
		return 0, fmt.Errorf("/proc/uptime vacío")
	}
	segundos, err := numeroNoNegativo(campos[0])
	if err != nil {
		return 0, fmt.Errorf("/proc/uptime ilegible: %w", err)
	}
	return segundos, nil
}

func parsearLoadavg(crudo string) ([3]float64, error) {
	var carga [3]float64
	campos := strings.Fields(crudo)
	if len(campos) < 3 {
		return carga, fmt.Errorf("/proc/loadavg incompleto: %q", strings.TrimSpace(crudo))
	}
	for i := 0; i < 3; i++ {
		v, err := numeroNoNegativo(campos[i])
		if err != nil {
			return carga, fmt.Errorf("/proc/loadavg ilegible: %w", err)
		}
		carga[i] = v
	}
	return carga, nil
}

// formatearEncendido dice el tiempo encendido sin truncarlo a
// días y horas: 59 minutos no son «0 días y 0 horas» (bajas
// familia 6).
func formatearEncendido(seg float64) string {
	total := int(seg)
	dias, horas := total/86400, (total%86400)/3600
	minutos, segundos := (total%3600)/60, total%60
	plural := func(n int, singular, plural string) string {
		if n == 1 {
			return fmt.Sprintf("%d %s", n, singular)
		}
		return fmt.Sprintf("%d %s", n, plural)
	}
	var partes []string
	if dias > 0 {
		partes = append(partes, plural(dias, "día", "días"))
	}
	if horas > 0 {
		partes = append(partes, plural(horas, "hora", "horas"))
	}
	if minutos > 0 {
		partes = append(partes, plural(minutos, "minuto", "minutos"))
	}
	if len(partes) == 0 {
		partes = append(partes, plural(segundos, "segundo", "segundos"))
	}
	if len(partes) == 1 {
		return partes[0]
	}
	return strings.Join(partes[:len(partes)-1], ", ") + " y " + partes[len(partes)-1]
}

func herramientaUptime(_ context.Context, _ tools.Argumentos) (tools.Resultado, error) {
	seg, carga, err := Encendido()
	if err != nil {
		return tools.Resultado{}, err
	}
	return tools.Resultado{
		Texto: fmt.Sprintf("Encendida desde hace %s; carga %.2f %.2f %.2f",
			formatearEncendido(seg), carga[0], carga[1], carga[2]),
		Datos: map[string]any{"segundos": seg, "carga": carga},
	}, nil
}

// Temperaturas lee las zonas térmicas del kernel (milésimas de
// grado) sin truncarlas a entero. Si la máquina no expone
// zonas, devuelve el mapa vacío sin error: un sentido que
// falta se declara, no se inventa. Las zonas presentes pero
// ilegibles se nombran en la segunda lista, no desaparecen en
// silencio; dos zonas del mismo tipo no se pisan (bajas
// familia 6).
func Temperaturas() (map[string]float64, []string, error) {
	return temperaturasEn("/sys/class/thermal")
}

func temperaturasEn(dir string) (map[string]float64, []string, error) {
	salida := map[string]float64{}
	var ilegibles []string
	zonas, _ := filepath.Glob(filepath.Join(dir, "thermal_zone*"))
	sort.Strings(zonas)
	for _, z := range zonas {
		tipo, err1 := os.ReadFile(filepath.Join(z, "type"))
		temp, err2 := os.ReadFile(filepath.Join(z, "temp"))
		v, err3 := strconv.Atoi(strings.TrimSpace(string(temp)))
		nombre := strings.TrimSpace(string(tipo))
		if err1 != nil || err2 != nil || err3 != nil || nombre == "" {
			ilegibles = append(ilegibles, filepath.Base(z))
			continue
		}
		if _, existe := salida[nombre]; existe {
			nombre = fmt.Sprintf("%s (%s)", nombre, filepath.Base(z))
		}
		salida[nombre] = float64(v) / 1000
	}
	return salida, ilegibles, nil
}

// formatearTemperaturas ordena por nombre: el orden de mapa
// hacía que el mismo informe saliera distinto cada vez.
func formatearTemperaturas(temps map[string]float64) string {
	nombres := make([]string, 0, len(temps))
	for nombre := range temps {
		nombres = append(nombres, nombre)
	}
	sort.Strings(nombres)
	partes := make([]string, 0, len(nombres))
	for _, nombre := range nombres {
		partes = append(partes, fmt.Sprintf("%s: %.1f °C", nombre, temps[nombre]))
	}
	return strings.Join(partes, "; ")
}

func herramientaTemperatura(_ context.Context, _ tools.Argumentos) (tools.Resultado, error) {
	temps, ilegibles, err := Temperaturas()
	if err != nil {
		return tools.Resultado{}, err
	}
	texto := formatearTemperaturas(temps)
	if texto == "" {
		texto = "Sin zonas térmicas legibles en esta máquina."
	}
	if len(ilegibles) > 0 {
		texto += "; sin lectura en: " + strings.Join(ilegibles, ", ")
	}
	return tools.Resultado{Texto: texto, Datos: temps}, nil
}
