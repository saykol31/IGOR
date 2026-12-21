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
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// filaConsumo es un día del CSV ya leído.
type filaConsumo struct {
	fecha    time.Time
	revision time.Time // REVISION_DATE: la corrección más nueva manda
	kwh      float64
	texto    string // el kWh tal cual viene en el CSV
}

// ResumenConsumo construye el parte vigente del
// consumo desde los bytes del CSV. El acumulado suma
// las filas de la ventana del ciclo que contiene al
// último día registrado — qué ventana es lo decide
// ventanaDelCiclo, no una regla sola: la casa ha
// vivido dos cortes y el parte conoce los dos.
func ResumenConsumo(datos []byte, ahora time.Time, cfg Config) (string, error) {
	porFecha := map[string]filaConsumo{}
	var filas []filaConsumo
	descartadas := 0 // ilegibles o fuera de rango: se cuentan, no se esconden
	for _, linea := range strings.Split(string(datos), "\n") {
		linea = strings.Trim(strings.TrimSpace(linea), "'")
		if linea == "" {
			continue
		}
		if strings.HasPrefix(linea, "ESIID,") {
			continue // encabezado del CSV: no es fila ni descarte
		}
		campos := strings.Split(linea, ",")
		// Seis campos, o siete con la coma decimal: más
		// campos es otra fila, no un kWh truncado a entero.
		if len(campos) != 6 && len(campos) != 7 {
			descartadas++
			continue
		}
		fecha, err := time.Parse("01/02/2006", strings.TrimSpace(campos[1]))
		if err != nil {
			descartadas++
			continue
		}
		textoKwh := strings.TrimSpace(campos[5])
		if len(campos) == 7 {
			// Coma decimal: 12,5 parte la fila en siete.
			textoKwh = textoKwh + "." + strings.TrimSpace(campos[6])
		}
		kwh, err := KwhDecimalLlano(textoKwh)
		hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, time.UTC)
		if err != nil || math.IsNaN(kwh) || math.IsInf(kwh, 0) || kwh < 0 ||
			kwh > TechoKwhDia || fecha.After(hoy) {
			descartadas++
			continue
		}
		// Duplicado de fecha: manda la revisión más nueva
		// (REVISION_DATE), no la última fila del archivo ni
		// la suma. Revisión ilegible es revisión cero: nunca
		// pisa una fechada; empate, la última fila.
		revision, _ := time.Parse("01/02/2006 15:04:05", strings.TrimSpace(campos[2]))
		clave := fecha.Format("2006-01-02")
		if anterior, ok := porFecha[clave]; ok && revision.Before(anterior.revision) {
			continue
		}
		porFecha[clave] = filaConsumo{fecha: fecha, revision: revision, kwh: kwh,
			texto: strings.Replace(textoKwh, ".", ",", 1)}
	}
	for _, f := range porFecha {
		filas = append(filas, f)
	}
	if len(filas) == 0 {
		return "", fmt.Errorf("contador: el CSV no trae filas legibles")
	}
	sort.Slice(filas, func(i, j int) bool { return filas[i].fecha.Before(filas[j].fecha) })
	ultima := filas[len(filas)-1]

	inicio, fin, ventana, err := ventanaDelCiclo(ultima.fecha, cfg)
	if err != nil {
		return "", err
	}
	acumulado := 0.0
	dias := 0
	var ayer *filaConsumo
	fechaAyer := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	for i := range filas {
		if !filas[i].fecha.Before(inicio) && !filas[i].fecha.After(fin) {
			acumulado += filas[i].kwh
			dias++
		}
		if filas[i].fecha.Equal(fechaAyer) {
			f := filas[i]
			ayer = &f
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "- Último día registrado: el %s, con %s kWh.\n", fechaES(ultima.fecha), ultima.texto)
	if ayer != nil {
		fmt.Fprintf(&b, "- Ayer (%s): %s kWh.\n", fechaES(ayer.fecha), ayer.texto)
	} else {
		fmt.Fprintf(&b, "- Ayer (%s) aún no tiene registro.\n", fechaES(fechaAyer))
	}
	// La secuencia del ciclo (campo 2026-12-20): sin
	// esta línea, «cuántos días llevamos» caía al motor
	// e inventaba el número. Día calendario y días
	// registrados son dos cuentas y se dicen las dos.
	if ventana != ventanaAnterior {
		hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, time.UTC)
		total := int(fin.Sub(inicio).Hours()/24) + 1
		diaCal := int(hoy.Sub(inicio).Hours()/24) + 1
		if diaCal < 0 {
			diaCal = 0
		}
		if diaCal > total {
			diaCal = total
		}
		restanCal := int(fin.Sub(hoy).Hours() / 24)
		if restanCal < 0 {
			restanCal = 0
		}
		fmt.Fprintf(&b, "- Ciclo de corriente: empezó el %s, termina el %s; hoy es el día %d de %d; hay %d días registrados y quedan %d días después de hoy.\n",
			fechaES(inicio), fechaES(fin), diaCal, total, dias, restanCal)
	}
	switch ventana {
	case ventanaVigente:
		fmt.Fprintf(&b, "- En lo que va del ciclo (del %s al %s): %s kWh en %d días.",
			fechaES(inicio), fechaES(fin), numeroES(acumulado), dias)
		if dias > 0 {
			// El promedio lo divide la médula (campo
			// 2026-12-20: sin esta línea el motor inventó
			// 17,9; el real era acumulado/días).
			media := acumulado / float64(dias)
			fmt.Fprintf(&b, "\n- Promedio diario del ciclo: %s kWh/día (%s ÷ %d días).",
				numeroES(media), numeroES(acumulado), dias)
			// La proyección por ritmo (fallo 2026-12-20):
			// media por días de la ventana, con el ajuste
			// diario contra los umbrales 1.050/1.100.
			totalDias := int(fin.Sub(inicio).Hours()/24) + 1
			restantes := totalDias - dias
			if restantes < 0 {
				restantes = 0
			}
			proyeccion := media * float64(totalDias)
			fmt.Fprintf(&b, "\n- Proyección al cierre del ciclo: %s kWh (%s kWh/día × %d días de ventana; quedan %d días restantes).",
				numeroES(proyeccion), numeroES(media), totalDias, restantes)
			direccion, cantidad, ritmo := ajusteDeProyeccion(proyeccion, media, restantes)
			switch {
			case direccion == "":
				b.WriteString("\n- Ajuste de proyección: sin ajuste por ahora (entre 1050 y 1100 kWh).")
			case restantes == 0:
				fmt.Fprintf(&b, "\n- Ajuste de proyección: habría que %s, pero no quedan días del ciclo para repartirlo.", direccion)
			case direccion == "bajar":
				fmt.Fprintf(&b, "\n- Ajuste de proyección: bajar %s kWh/día en los %d días restantes para cerrar en 1100 kWh (ritmo máximo %s kWh/día).",
					numeroES(cantidad), restantes, numeroES(ritmo))
			default:
				fmt.Fprintf(&b, "\n- Ajuste de proyección: subir %s kWh/día en los %d días restantes para cerrar en 1050 kWh (ritmo mínimo %s kWh/día).",
					numeroES(cantidad), restantes, numeroES(ritmo))
			}
		}
	case ventanaVencida:
		fmt.Fprintf(&b, "- La ventana configurada del ciclo venció el %s y el último día registrado es posterior: no sumo un ciclo nuevo por regla; hace falta el fallo de la ventana siguiente.",
			fechaES(fin))
	default:
		b.WriteString("- El último día registrado cae antes de toda ventana conocida: no declaro acumulado de un ciclo que no lo contiene.")
	}
	// Las filas descartadas son andamiaje interno: se
	// cuentan para no sumarlas, no se dicen (fallo
	// 2026-12-20). La única del campo era el encabezado.
	_ = descartadas
	return b.String(), nil
}

// veredictoVentana: si el día cae en una ventana conocida,
// si la configurada ya venció, o si cae antes de todas.
type veredictoVentana int

const (
	ventanaVigente veredictoVentana = iota
	ventanaVencida
	ventanaAnterior
)

// ventanaDelCiclo dice qué ventana de ciclo contiene al
// día dado, con las dos ventanas que la casa conoce
// (fallo del 2026-12-05, tras el cotejo con la app
// oficial de TXU):
//
//   - La ventana CONFIGURADA del contador (su inicio y su
//     fin en el entorno): si el día cae dentro, ella manda.
//   - Antes de ella, el CORTE VIEJO: el último ciclo del
//     plan Clear Deal 12 corrió del 13/11/2026 al
//     15/12/2026 según la app de TXU, y cierra la víspera
//     de que la configurada abra. Su inicio es un hecho de
//     esta casa, no una regla: por eso va escrito aquí y
//     en el libro. Un día anterior a ese corte no cae en
//     ninguna ventana conocida y se declara así.
//   - Tras el fin configurado la ventana VENCIÓ: no nace
//     otro ciclo por regla ni se solapa uno inventado
//     (medias repasada 2026-12-15; la ventana pre-armada no
//     avanza sola, fallo de Esequiel).
//   - Configuración a medias, ilegible o invertida es
//     error, no caída silenciosa a la regla general.
//   - Sin configuración, la regla general del plan nuevo:
//     el ciclo abre el día 16 y cierra el 15.
func ventanaDelCiclo(dia time.Time, cfg Config) (inicio, fin time.Time, veredicto veredictoVentana, err error) {
	if cfg.Inicio == "" && cfg.Fin == "" {
		inicio = time.Date(dia.Year(), dia.Month(), 16, 0, 0, 0, 0, time.UTC)
		if dia.Day() < 16 {
			inicio = inicio.AddDate(0, -1, 0)
		}
		return inicio, inicio.AddDate(0, 1, 0).AddDate(0, 0, -1), ventanaVigente, nil
	}
	ini, errI := time.Parse("2006-01-02", cfg.Inicio)
	ffe, errF := time.Parse("2006-01-02", cfg.Fin)
	if errI != nil || errF != nil || ffe.Before(ini) {
		return time.Time{}, time.Time{}, ventanaAnterior,
			fmt.Errorf("contador: ventana configurada ilegible o invertida (%q a %q)", cfg.Inicio, cfg.Fin)
	}
	switch {
	case !dia.Before(ini) && !dia.After(ffe):
		return ini, ffe, ventanaVigente, nil
	case dia.After(ffe):
		return ini, ffe, ventanaVencida, nil
	default:
		corteViejo := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
		// El corte viejo solo existe pegado a la ventana
		// configurada que lo sucedió (16/12/2026): con un
		// inicio lejano no se fabrica un ciclo de meses.
		if dia.Before(corteViejo) ||
			ini.Sub(corteViejo) > 40*24*time.Hour {
			return corteViejo, ini.AddDate(0, 0, -1), ventanaAnterior, nil
		}
		return corteViejo, ini.AddDate(0, 0, -1), ventanaVigente, nil
	}
}

// KwhDecimalLlano lee el kWh tal como la cadena lo
// escribe: dígitos con un punto decimal opcional y
// dígitos tras él. ParseFloat solo aceptaría también
// 1e2, +12 o 0x1p4, que no son el formato del CSV:
// eso es fila ilegible, no un número. Es la única
// lectura: el parte y la fusión del acumulado
// (internal/core) comen el mismo formato.
func KwhDecimalLlano(texto string) (float64, error) {
	punto := false
	digitos := 0
	trasPunto := 0
	for i := 0; i < len(texto); i++ {
		c := texto[i]
		switch {
		case c >= '0' && c <= '9':
			digitos++
			if punto {
				trasPunto++
			}
		case c == '.' && !punto && digitos > 0:
			punto = true
		default:
			return 0, fmt.Errorf("contador: kWh no es decimal llano: %q", texto)
		}
	}
	if digitos == 0 || (punto && trasPunto == 0) {
		return 0, fmt.Errorf("contador: kWh no es decimal llano: %q", texto)
	}
	return strconv.ParseFloat(texto, 64)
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
