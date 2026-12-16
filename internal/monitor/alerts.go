// Las alertas: del evento detectado al aviso en el teléfono.
package monitor

import (
	"strconv"
	"strings"

	"igor/internal/contrato"
)

// Nivel de una alerta: lo que decide si despierta a alguien.
type Nivel int

const (
	NivelInfo Nivel = iota
	NivelVigilar
	NivelActuar
)

// Alerta es un aviso con su nivel y su causa.
type Alerta struct {
	Nivel   Nivel  `json:"nivel"`
	Titulo  string `json:"titulo"`
	Detalle string `json:"detalle"`
}

// Avisador es el canal por el que una alerta sale de Igor
// (el flujo 2: Igor llama). La API lo implementa con sus eventos.
type Avisador interface {
	Avisar(a Alerta)
}

// EvaluarInstantanea aplica los umbrales duros del §14 a una
// instantánea y a la anterior, y produce las alertas. Igor reporta
// primero la diferencia contra la corrida anterior: un disco no
// «tiene 820 GiB libres», ha perdido 40 desde la última vez.
func EvaluarInstantanea(actual, anterior *contrato.Instantanea) []Alerta {
	if actual == nil {
		return nil
	}
	var alertas []Alerta
	prevPorRuta := map[string]contrato.Volumen{}
	prevSMART := map[string]contrato.DatosSMART{}
	if anterior != nil {
		for _, v := range anterior.Volumenes {
			prevPorRuta[v.Ruta] = v
		}
		for _, s := range anterior.SMART {
			prevSMART[s.Dispositivo] = s
		}
	}
	for _, v := range actual.Volumenes {
		switch {
		case v.UsadoPct > 90:
			alertas = append(alertas, Alerta{Nivel: NivelActuar,
				Titulo:  "Volumen casi lleno: " + v.Ruta,
				Detalle: detalleEspacio(v, prevPorRuta[v.Ruta])})
		case v.UsadoPct >= 85:
			alertas = append(alertas, Alerta{Nivel: NivelVigilar,
				Titulo:  "Volumen a vigilar: " + v.Ruta,
				Detalle: detalleEspacio(v, prevPorRuta[v.Ruta])})
		}
	}
	for _, s := range actual.SMART {
		if s.ErrorDisponible != "" {
			// El hueco calla las métricas no leídas, pero no
			// suprime un FAILED ya conocido (familia 6).
			if s.Salud == "FAILED" {
				alertas = append(alertas, Alerta{Nivel: NivelActuar,
					Titulo:  "SMART FAILED en " + s.Dispositivo,
					Detalle: "El propio disco se declara enfermo: reemplazarlo es la decisión."})
			}
			continue
		}
		if s.Salud == "FAILED" {
			alertas = append(alertas, Alerta{Nivel: NivelActuar,
				Titulo:  "SMART FAILED en " + s.Dispositivo,
				Detalle: "El propio disco se declara enfermo: reemplazarlo es la decisión."})
		}
		if medido(s.SectoresPendientes) > 0 {
			nivel := NivelVigilar
			detalle := "Han aparecido sectores pendientes."
			if prev, ok := prevSMART[s.Dispositivo]; ok && medido(s.SectoresPendientes) > medido(prev.SectoresPendientes) {
				nivel = NivelActuar
				detalle = "Los sectores pendientes SUBEN entre corridas: el disco se reemplaza."
			}
			alertas = append(alertas, Alerta{Nivel: nivel,
				Titulo:  "Sectores pendientes en " + s.Dispositivo,
				Detalle: detalle})
		}
		if medido(s.SectoresReasignados) > 0 {
			// Como los pendientes: reasignados ya en la
			// primera corrida también alertan; entre
			// corridas, solo si suben (familia 6).
			if prev, ok := prevSMART[s.Dispositivo]; !ok {
				alertas = append(alertas, Alerta{Nivel: NivelVigilar,
					Titulo:  "Sectores reasignados en " + s.Dispositivo,
					Detalle: "El disco ya reasignó sectores: consta desde la primera corrida."})
			} else if medido(s.SectoresReasignados) > medido(prev.SectoresReasignados) {
				alertas = append(alertas, Alerta{Nivel: NivelVigilar,
					Titulo:  "Sectores reasignados al alza en " + s.Dispositivo,
					Detalle: "Los reasignados subieron entre corridas."})
			}
		}
		if medido(s.TemperaturaC) > 50 {
			alertas = append(alertas, Alerta{Nivel: NivelVigilar,
				Titulo:  "Disco caliente: " + s.Dispositivo,
				Detalle: "Temperatura sostenida por encima de 50 °C es un problema."})
		}
		if s.RepuestosPct != nil && *s.RepuestosPct <= 10 {
			// available_spare bajo: el NVMe se queda sin
			// bloques de repuesto (umbral de fábrica típico
			// 10%). Sin medir no se inventa (familia 6).
			alertas = append(alertas, Alerta{Nivel: NivelVigilar,
				Titulo:  "Repuestos NVMe bajos en " + s.Dispositivo,
				Detalle: "Queda un " + strconv.Itoa(*s.RepuestosPct) + "% de bloques de repuesto: vigilar y planear reemplazo."})
		}
	}
	for _, s := range actual.Servicios {
		if s.Estado == "caido" || s.Estado == "degradado" {
			titulo := "Servicio caído: "
			if s.Estado == "degradado" {
				titulo = "Servicio degradado: "
			}
			alertas = append(alertas, Alerta{Nivel: NivelVigilar,
				Titulo:  titulo + s.Nombre,
				Detalle: s.Detalle})
		}
	}
	return alertas
}

// medido lee un puntero de métrica: nil (no medido) cuenta
// como 0 solo para comparar umbrales, nunca se imprime.
func medido(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func detalleEspacio(v contrato.Volumen, prev contrato.Volumen) string {
	var sb strings.Builder
	sb.WriteString("Uso al ")
	sb.WriteString(strconv.Itoa(v.UsadoPct))
	sb.WriteString("%.")
	if prev.TotalBytes > 0 {
		dif := int64(v.LibreBytes) - int64(prev.LibreBytes)
		if dif < 0 {
			sb.WriteString(" Ha perdido ")
			sb.WriteString(gib(uint64(-dif)))
			sb.WriteString(" desde la corrida anterior.")
		} else if dif > 0 {
			sb.WriteString(" Ha ganado ")
			sb.WriteString(gib(uint64(dif)))
			sb.WriteString(" desde la corrida anterior.")
		}
	}
	return sb.String()
}

// gib dice el tamaño en la unidad que no lo redondea a cero:
// «ha perdido 0,0 GiB» no dice nada; 40 MiB sí (familia 6).
func gib(b uint64) string {
	const (
		kib  = 1024
		mib  = 1024 * kib
		gibB = 1024 * mib
	)
	switch {
	case b >= gibB/10:
		return ftoa(float64(b)/gibB) + " GiB"
	case b >= mib:
		return strconv.FormatUint((b+mib/2)/mib, 10) + " MiB"
	case b >= kib:
		return strconv.FormatUint((b+kib/2)/kib, 10) + " KiB"
	default:
		return strconv.FormatUint(b, 10) + " B"
	}
}

// ftoa formatea con un decimal y coma, redondeando (1,99 es
// «2,0», no «1,9» truncado).
func ftoa(f float64) string {
	if f < 0 {
		return "-" + ftoa(-f)
	}
	decimas := int64(f*10 + 0.5)
	return strconv.FormatInt(decimas/10, 10) + "," + strconv.FormatInt(decimas%10, 10)
}
