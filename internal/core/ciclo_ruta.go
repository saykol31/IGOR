package core

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"igor/internal/contador"
	"igor/internal/memory"
)

// La mano de nuevo ciclo (fallo de Esequiel 2026-12-20):
// él dicta «comenzó un nuevo ciclo y termina tal fecha»,
// Igor valida y propone, y solo con su aprobación la
// ventana cambia — guardada en estado persistente, con la
// anterior en el registro — y todo se recalcula: parte,
// promedio, proyección y aviso. Sin avance automático:
// la ventana solo cambia cuando él lo falla.

const claveVentanaCiclo = "ventana-ciclo-corriente"
const clavePropuestaNuevoCiclo = "propuesta-nuevo-ciclo"
const caducidadPropuestaNuevoCiclo = 30 * time.Minute

type ventanaCiclo struct {
	Inicio         string `json:"inicio"`
	Fin            string `json:"fin"`
	AnteriorInicio string `json:"anterior_inicio,omitempty"`
	AnteriorFin    string `json:"anterior_fin,omitempty"`
	Fecha          string `json:"fecha"`
	Quien          string `json:"quien"`
}

type propuestaNuevoCiclo struct {
	Inicio string `json:"inicio"`
	Fin    string `json:"fin"`
	Canal  string `json:"canal"`
	Fecha  string `json:"fecha"`
}

// ventanaCicloGuardada lee la ventana fallada por
// Esequiel; sin ella manda la del entorno.
func ventanaCicloGuardada(ctx context.Context, mem *memory.Almacen) (string, string, bool) {
	guardada, err := mem.Estado(ctx, claveVentanaCiclo)
	if err != nil || guardada == "" {
		return "", "", false
	}
	var v ventanaCiclo
	if json.Unmarshal([]byte(guardada), &v) != nil || v.Inicio == "" || v.Fin == "" {
		return "", "", false
	}
	return v.Inicio, v.Fin, true
}

// configContador es la configuración efectiva: entorno
// con la ventana guardada encima, si la hay.
func (c *Coordinador) configContador(ctx context.Context) contador.Config {
	cfg := contador.ConfigDesdeEntorno()
	if ini, fin, ok := ventanaCicloGuardada(ctx, c.memoria); ok {
		cfg.Inicio, cfg.Fin = ini, fin
	}
	return cfg
}

var mesesES = map[string]int{
	"enero": 1, "febrero": 2, "marzo": 3, "abril": 4,
	"mayo": 5, "junio": 6, "julio": 7, "agosto": 8,
	"septiembre": 9, "setiembre": 9, "octubre": 10,
	"noviembre": 11, "diciembre": 12,
}

var (
	reFechaISO   = regexp.MustCompile(`\b(\d{4})-(\d{1,2})-(\d{1,2})\b`)
	reFechaBarra = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{4})\b`)
	reFechaMes   = regexp.MustCompile(`\b(\d{1,2}) de (enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|setiembre|octubre|noviembre|diciembre)(?: de (\d{4}))?\b`)
)

// fechasDictadas recoge las fechas del dictado en orden:
// ISO, d/m/aaaa o «15 de enero de 2027». Sin año, el de
// hoy en la casa.
func fechasDictadas(minusculas string) []time.Time {
	type hallada struct {
		pos   int
		fecha time.Time
	}
	var hs []hallada
	hoy := time.Now().In(zonaCasa())
	agregar := func(pos, a, m, d int) {
		f := time.Date(a, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		if f.Year() == a && int(f.Month()) == m && f.Day() == d {
			hs = append(hs, hallada{pos, f})
		}
	}
	for _, m := range reFechaISO.FindAllStringSubmatchIndex(minusculas, -1) {
		a, _ := strconv.Atoi(minusculas[m[2]:m[3]])
		mes, _ := strconv.Atoi(minusculas[m[4]:m[5]])
		d, _ := strconv.Atoi(minusculas[m[6]:m[7]])
		agregar(m[0], a, mes, d)
	}
	for _, m := range reFechaBarra.FindAllStringSubmatchIndex(minusculas, -1) {
		d, _ := strconv.Atoi(minusculas[m[2]:m[3]])
		mes, _ := strconv.Atoi(minusculas[m[4]:m[5]])
		a, _ := strconv.Atoi(minusculas[m[6]:m[7]])
		agregar(m[0], a, mes, d)
	}
	for _, m := range reFechaMes.FindAllStringSubmatchIndex(minusculas, -1) {
		d, _ := strconv.Atoi(minusculas[m[2]:m[3]])
		mes := mesesES[minusculas[m[4]:m[5]]]
		a := hoy.Year()
		if m[6] >= 0 {
			a, _ = strconv.Atoi(minusculas[m[6]:m[7]])
		}
		agregar(m[0], a, mes, d)
	}
	for i := 0; i < len(hs); i++ {
		for j := i + 1; j < len(hs); j++ {
			if hs[j].pos < hs[i].pos {
				hs[i], hs[j] = hs[j], hs[i]
			}
		}
	}
	var fechas []time.Time
	for _, h := range hs {
		fechas = append(fechas, h.fecha)
	}
	return fechas
}

// parseNuevoCiclo saca inicio y fin del dictado. Dos
// fechas: inicio y fin. Una sola con «termina»: empezó
// hoy. Ventana invertida o absurda no pasa.
func parseNuevoCiclo(minusculas string) (string, string, bool) {
	fechas := fechasDictadas(minusculas)
	var ini, fin time.Time
	switch {
	case len(fechas) >= 2:
		ini, fin = fechas[0], fechas[1]
		if fin.Before(ini) && fin.Year() == ini.Year() &&
			!strings.Contains(minusculas, strconv.Itoa(fin.Year())) {
			fin = fin.AddDate(1, 0, 0)
		}
	case len(fechas) == 1 && strings.Contains(minusculas, "termina"):
		hoy := time.Now().In(zonaCasa())
		ini = time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, time.UTC)
		fin = fechas[0]
	default:
		return "", "", false
	}
	dias := int(fin.Sub(ini).Hours()/24) + 1
	if dias < 7 || dias > 62 {
		return "", "", false
	}
	return ini.Format("2006-01-02"), fin.Format("2006-01-02"), true
}

func pideNuevoCiclo(minusculas string) bool {
	if !strings.Contains(minusculas, "nuevo ciclo") &&
		!strings.Contains(minusculas, "ciclo nuevo") &&
		!strings.Contains(minusculas, "cambia el ciclo") {
		return false
	}
	for _, p := range []string{"comenzó", "comenzo", "empezó", "empezo", "cambia", "termina"} {
		if strings.Contains(minusculas, p) {
			return true
		}
	}
	return false
}

func fechaESdeISO(iso string) string {
	f, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return fmt.Sprintf("%d/%d/%d", f.Day(), int(f.Month()), f.Year())
}

func diasVentana(ini, fin string) int {
	a, errA := time.Parse("2006-01-02", ini)
	b, errB := time.Parse("2006-01-02", fin)
	if errA != nil || errB != nil {
		return 0
	}
	return int(b.Sub(a).Hours()/24) + 1
}

// propuestaCicloEsLaViva: un «sí» genérico es de la
// propuesta más reciente del canal; si otra (nota o
// lote) es más nueva, esta ruta no se lo roba.
func (c *Coordinador) propuestaCicloEsLaViva(ctx context.Context, canal string, fechaCiclo time.Time) bool {
	for _, clave := range []string{clavePropuestaNota, clavePropuestaMarcarCorreo} {
		guardada, err := c.memoria.Estado(ctx, clave)
		if err != nil || guardada == "" {
			continue
		}
		var otra struct {
			Canal string `json:"canal"`
			Fecha string `json:"fecha"`
		}
		if json.Unmarshal([]byte(guardada), &otra) != nil || otra.Canal != canal {
			continue
		}
		if f, err := time.Parse(time.RFC3339, otra.Fecha); err == nil && f.After(fechaCiclo) {
			return false
		}
	}
	return true
}

func (c *Coordinador) rutaNuevoCiclo(ctx context.Context, pet Peticion, minusculas string) (string, bool) {
	limpio := strings.Trim(minusculas, " .!¡¿?")
	apruebo := limpio == "apruebo el ciclo" || limpio == "apruebo" ||
		limpio == "aprobar" || limpio == "aprobado" || limpio == "hazlo" ||
		limpio == "sí" || limpio == "si" || limpio == "bien"
	descarta := limpio == "no cambies el ciclo" || limpio == "descarta el ciclo"
	if apruebo || descarta {
		guardada, err := c.memoria.Estado(ctx, clavePropuestaNuevoCiclo)
		if err != nil || guardada == "" {
			return "", false
		}
		var prop propuestaNuevoCiclo
		if json.Unmarshal([]byte(guardada), &prop) != nil || prop.Inicio == "" {
			_ = c.memoria.FijarEstado(ctx, clavePropuestaNuevoCiclo, "")
			return "La propuesta de nuevo ciclo estaba ilegible; la descarto y no cambio nada.", true
		}
		if prop.Canal != pet.Canal {
			return "Esa propuesta de nuevo ciclo se aprueba en el canal donde se preparó. No cambio nada desde aquí.", true
		}
		fecha, err := time.Parse(time.RFC3339, prop.Fecha)
		if err != nil || time.Since(fecha) > caducidadPropuestaNuevoCiclo {
			_ = c.memoria.FijarEstado(ctx, clavePropuestaNuevoCiclo, "")
			return "La propuesta de nuevo ciclo caducó; no cambio nada. Repítemelo si sigue valiendo.", true
		}
		if limpio != "apruebo el ciclo" && !descarta &&
			!c.propuestaCicloEsLaViva(ctx, pet.Canal, fecha) {
			return "", false
		}
		if descarta {
			_ = c.memoria.FijarEstado(ctx, clavePropuestaNuevoCiclo, "")
			return "Descartado: el ciclo sigue como estaba.", true
		}
		if pet.Quien != QuienEsequiel {
			return "El nuevo ciclo solo lo aprueba Esequiel. No cambio nada.", true
		}
		anterior := c.configContador(ctx)
		ventana := ventanaCiclo{
			Inicio: prop.Inicio, Fin: prop.Fin,
			AnteriorInicio: anterior.Inicio, AnteriorFin: anterior.Fin,
			Fecha: time.Now().UTC().Format(time.RFC3339), Quien: pet.Quien,
		}
		datos, _ := json.Marshal(ventana)
		if err := c.memoria.FijarEstado(ctx, claveVentanaCiclo, string(datos)); err != nil {
			return "No pude guardar el nuevo ciclo: " + err.Error() + ". No cambio nada.", true
		}
		_ = c.memoria.FijarEstado(ctx, clavePropuestaNuevoCiclo, "")
		resp := fmt.Sprintf("Nuevo ciclo guardado: empezó el %s y termina el %s (%d días).",
			fechaESdeISO(prop.Inicio), fechaESdeISO(prop.Fin), diasVentana(prop.Inicio, prop.Fin))
		if anterior.Inicio != "" {
			resp += fmt.Sprintf(" El anterior (%s al %s) queda en el registro.",
				fechaESdeISO(anterior.Inicio), fechaESdeISO(anterior.Fin))
		}
		// Recalcular ya: parte, promedio y proyección con
		// la ventana nueva; el aviso la lee en cada ronda.
		if _, err := c.ProcesarConsumo(ctx); err == nil {
			if parte, err := c.memoria.Estado(ctx, "consumo"); err == nil && parte != "" {
				resp += " " + respuestaConsumo("cuál es la proyección de consumo", parte)
			}
		}
		return resp, true
	}
	if !pideNuevoCiclo(minusculas) {
		return "", false
	}
	if pet.Quien != QuienEsequiel {
		return "El nuevo ciclo lo dicta y lo aprueba Esequiel. No preparo nada.", true
	}
	ini, fin, ok := parseNuevoCiclo(minusculas)
	if !ok {
		return "No te entendí las fechas del nuevo ciclo. Dime cuándo empezó y cuándo termina, por ejemplo: «comenzó un nuevo ciclo el 15 de enero y termina el 14 de febrero». No cambio nada.", true
	}
	prop := propuestaNuevoCiclo{
		Inicio: ini, Fin: fin, Canal: pet.Canal,
		Fecha: time.Now().UTC().Format(time.RFC3339),
	}
	datos, _ := json.Marshal(prop)
	if err := c.memoria.FijarEstado(ctx, clavePropuestaNuevoCiclo, string(datos)); err != nil {
		return "No pude guardar la propuesta: " + err.Error() + ". No cambio nada.", true
	}
	return fmt.Sprintf("Preparo el nuevo ciclo: empieza el %s y termina el %s (%d días). "+
		"No he cambiado nada. Di «apruebo» en este canal para guardarlo y recalcular, o «no cambies el ciclo» para descartarlo.",
		fechaESdeISO(ini), fechaESdeISO(fin), diasVentana(ini, fin)), true
}
