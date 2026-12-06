// El parte del consumo: lo que el CSV de la corriente
// dice, en palabras, sin que nadie lo rumie. El paquete
// contador es quien sabe leer el formato de la cadena
// (filas entre comillas simples: ESI, fecha, hora,
// lectura inicial, lectura final, kWh del día); este
// resumen lo reduce a los tres datos que la casa
// pregunta — el último día, ayer y lo que va del
// ciclo — con la fecha de cada uno a la vista. Los
// números salen del archivo, nunca del modelo.
package contador

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// filaConsumo es un día del CSV ya leído.
type filaConsumo struct {
	fecha time.Time
	kwh   float64
	texto string // el kWh tal cual viene en el CSV
}

// ResumenConsumo construye el parte vigente del
// consumo desde los bytes del CSV. El ciclo de la casa
// abre el día 16 (el contrato de TXU corre de 16 a 15):
// el acumulado suma las filas desde el último día 16
// hasta el último día registrado.
func ResumenConsumo(datos []byte, ahora time.Time) (string, error) {
	var filas []filaConsumo
	for _, linea := range strings.Split(string(datos), "\n") {
		linea = strings.Trim(strings.TrimSpace(linea), "'")
		if linea == "" {
			continue
		}
		campos := strings.Split(linea, ",")
		if len(campos) < 6 {
			continue
		}
		fecha, err := time.Parse("01/02/2006", strings.TrimSpace(campos[1]))
		if err != nil {
			continue
		}
		kwh, err := strconv.ParseFloat(strings.TrimSpace(campos[5]), 64)
		if err != nil {
			continue
		}
		filas = append(filas, filaConsumo{fecha: fecha, kwh: kwh,
			texto: strings.Replace(strings.TrimSpace(campos[5]), ".", ",", 1)})
	}
	if len(filas) == 0 {
		return "", fmt.Errorf("contador: el CSV no trae filas legibles")
	}
	sort.Slice(filas, func(i, j int) bool { return filas[i].fecha.Before(filas[j].fecha) })
	ultima := filas[len(filas)-1]

	inicio := time.Date(ultima.fecha.Year(), ultima.fecha.Month(), 16, 0, 0, 0, 0, time.UTC)
	if ultima.fecha.Day() < 16 {
		inicio = inicio.AddDate(0, -1, 0)
	}
	acumulado := 0.0
	dias := 0
	var ayer *filaConsumo
	fechaAyer := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	for i := range filas {
		if !filas[i].fecha.Before(inicio) {
			acumulado += filas[i].kwh
			dias++
		}
		if filas[i].fecha.Equal(fechaAyer) {
			f := filas[i]
			ayer = &f
		}
	}

	var b strings.Builder
	b.WriteString("Consumo de la corriente, según el CSV que la cadena alimenta en la Legion y el brazo trae al preguntar.\n")
	fmt.Fprintf(&b, "- Último día registrado: el %s, con %s kWh.\n", fechaES(ultima.fecha), ultima.texto)
	if ayer != nil {
		fmt.Fprintf(&b, "- Ayer (%s): %s kWh.\n", fechaES(ayer.fecha), ayer.texto)
	} else {
		fmt.Fprintf(&b, "- Ayer (%s) aún no tiene fila en el CSV.\n", fechaES(fechaAyer))
	}
	fmt.Fprintf(&b, "- En lo que va del ciclo (desde el %s): %s kWh en %d días.",
		fechaES(inicio), numeroES(acumulado), dias)
	return b.String(), nil
}

// fechaES presenta una fecha como se lee en la casa:
// día/mes/año, sin ceros de relleno.
func fechaES(t time.Time) string {
	return fmt.Sprintf("%d/%d/%d", t.Day(), int(t.Month()), t.Year())
}

// numeroES formatea un número con dos decimales y la
// coma de la casa.
func numeroES(v float64) string {
	return strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1)
}
