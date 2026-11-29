// Las alertas: del evento detectado al aviso en el teléfono.
package monitor

import (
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
			continue // el hueco ya quedó en la instantánea; no es una alerta
		}
		if s.Salud == "FAILED" {
			alertas = append(alertas, Alerta{Nivel: NivelActuar,
				Titulo:  "SMART FAILED en " + s.Dispositivo,
				Detalle: "El propio disco se declara enfermo: reemplazarlo es la decisión."})
		}
		if s.SectoresPendientes > 0 {
			nivel := NivelVigilar
			detalle := "Han aparecido sectores pendientes."
			if prev, ok := prevSMART[s.Dispositivo]; ok && s.SectoresPendientes > prev.SectoresPendientes {
				nivel = NivelActuar
				detalle = "Los sectores pendientes SUBEN entre corridas: el disco se reemplaza."
			}
			alertas = append(alertas, Alerta{Nivel: nivel,
				Titulo:  "Sectores pendientes en " + s.Dispositivo,
				Detalle: detalle})
		}
		if prev, ok := prevSMART[s.Dispositivo]; ok && s.SectoresReasignados > prev.SectoresReasignados {
			alertas = append(alertas, Alerta{Nivel: NivelVigilar,
				Titulo:  "Sectores reasignados al alza en " + s.Dispositivo,
				Detalle: "Los reasignados subieron entre corridas."})
		}
		if s.TemperaturaC > 50 {
			alertas = append(alertas, Alerta{Nivel: NivelVigilar,
				Titulo:  "Disco caliente: " + s.Dispositivo,
				Detalle: "Temperatura sostenida por encima de 50 °C es un problema."})
		}
	}
	for _, s := range actual.Servicios {
		if s.Estado == "caido" {
			alertas = append(alertas, Alerta{Nivel: NivelVigilar,
				Titulo:  "Servicio caído: " + s.Nombre,
				Detalle: s.Detalle})
		}
	}
	return alertas
}

func detalleEspacio(v contrato.Volumen, prev contrato.Volumen) string {
	var sb strings.Builder
	sb.WriteString("Uso al ")
	sb.WriteString(itoa(v.UsadoPct))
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

func gib(b uint64) string {
	return ftoa(float64(b)/(1024*1024*1024)) + " GiB"
}

func ftoa(f float64) string {
	entera := int64(f)
	decimal := int64((f - float64(entera)) * 10)
	if decimal < 0 {
		decimal = -decimal
	}
	return itoa64(entera) + "," + itoa64(decimal)
}

func itoa(n int) string { return itoa64(int64(n)) }

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	if neg {
		return "-" + string(d)
	}
	return string(d)
}
