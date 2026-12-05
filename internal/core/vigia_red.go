package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"igor/internal/contrato"
	"igor/internal/monitor"
	"igor/internal/tools/remote"
)

// El vigía de la red (fallo del 2026-12-04): la libreta
// de HOUSE.md no es un inventario, es el contraste. Cada
// cinco minutos el censo nuevo se cruza contra la libreta
// con las tres reglas de la casa:
//
//  1. MAC conocida → de la casa, con su nombre.
//  2. MAC nueva pero nombre anunciado conocido → el mismo
//     aparato con la MAC rotada (el vicio del wifi y de
//     Apple): de la casa, y la MAC nueva se aprende.
//  3. MAC nueva y nombre desconocido → sospechoso: a la
//     primera vista se anota en silencio; si sigue en el
//     censo siguiente, la alerta salta.
//
// Las ausencias no avisan: que un aparato conocido esté
// apagado o no responda no es asunto de este vigía. Y su
// vista es la red de la casa: la red Invitado está aislada
// y no se ve desde aquí.

var reMAC = regexp.MustCompile(`(?i)[0-9a-f]{2}(:[0-9a-f]{2}){5}`)

// entradaLibreta es una viñeta de HOUSE.md con al menos
// una MAC: el texto entero (en minúsculas) es su ficha —
// nombre, papel, IP y MAC en una sola línea que se nombra
// a sí misma.
type entradaLibreta struct {
	texto string
	macs  []string
}

// leerLibreta lee las viñetas con MAC de HOUSE.md, en
// crudo del archivo: la libreta manda el archivo, no la
// memoria acumulada — lo que se borra de HOUSE deja de
// ser conocido en el censo siguiente.
func leerLibreta(dirMemoria string) []entradaLibreta {
	crudo, err := os.ReadFile(filepath.Join(dirMemoria, "HOUSE.md"))
	if err != nil {
		return nil
	}
	var libreta []entradaLibreta
	for _, linea := range strings.Split(string(crudo), "\n") {
		l := strings.TrimSpace(linea)
		if !strings.HasPrefix(l, "- ") {
			continue
		}
		minus := strings.ToLower(l)
		macs := reMAC.FindAllString(minus, -1)
		if len(macs) == 0 {
			continue
		}
		libreta = append(libreta, entradaLibreta{texto: minus, macs: macs})
	}
	return libreta
}

func macEnLibreta(libreta []entradaLibreta, mac string) bool {
	for _, e := range libreta {
		for _, m := range e.macs {
			if m == mac {
				return true
			}
		}
	}
	return false
}

// nombreConocido dice si el nombre que un aparato anuncia
// aparece en alguna viñeta de la libreta. Los raspados
// genéricos («unknown…») nunca son un nombre.
func nombreConocido(nombre string, libreta []entradaLibreta) bool {
	n := strings.ToLower(strings.TrimSpace(nombre))
	if len(n) < 3 || strings.HasPrefix(n, "unknown") {
		return false
	}
	for _, e := range libreta {
		if strings.Contains(e.texto, n) {
			return true
		}
	}
	return false
}

// sospechosoRed es un aparato que no cruzó por ningún
// piso: su MAC, su IP y el nombre que anunció, con la
// fecha de su primera vista.
type sospechosoRed struct {
	MAC        string `json:"mac"`
	IP         string `json:"ip"`
	Nombre     string `json:"nombre"`
	PrimeraVez string `json:"primera_vez"`
}

// estadoRed es la memoria del vigía entre rondas, guardada
// en la tabla de estados (clave «red»): el último censo
// juzgado, las MAC aprendidas por nombre, los sospechosos
// en su primera vista y los ya alertados.
type estadoRed struct {
	UltimoCenso string              `json:"ultimo_censo"`
	Aprendidas  map[string]string   `json:"aprendidas"`
	Pendientes  map[string]sospechosoRed `json:"pendientes"`
	Alertados   map[string]string   `json:"alertados"`
}

func (c *Coordinador) cargarEstadoRed(ctx context.Context) estadoRed {
	e := estadoRed{
		Aprendidas: map[string]string{},
		Pendientes: map[string]sospechosoRed{},
		Alertados:  map[string]string{},
	}
	if texto, err := c.memoria.Estado(ctx, "red"); err == nil && texto != "" {
		_ = json.Unmarshal([]byte(texto), &e)
		if e.Aprendidas == nil {
			e.Aprendidas = map[string]string{}
		}
		if e.Pendientes == nil {
			e.Pendientes = map[string]sospechosoRed{}
		}
		if e.Alertados == nil {
			e.Alertados = map[string]string{}
		}
	}
	return e
}

func (c *Coordinador) guardarEstadoRed(ctx context.Context, e estadoRed) {
	datos, err := json.Marshal(e)
	if err != nil {
		return
	}
	_ = c.memoria.FijarEstado(ctx, "red", string(datos))
}

// clasificarCenso cruza un censo con la libreta y el
// estado del vigía, aplicando las tres reglas. Devuelve
// los sospechosos que cumplen la regla de los dos censos
// seguidos y deben alertarse en esta ronda. El estado se
// muta: aprendizajes, pendientes y alertados al día.
func clasificarCenso(censo contrato.CensoRed, libreta []entradaLibreta, est *estadoRed) []sospechosoRed {
	presentes := map[string]bool{}
	var paraAlertar []sospechosoRed
	for _, d := range censo.Dispositivos {
		mac := strings.ToLower(strings.TrimSpace(d.MAC))
		if mac == "" {
			continue
		}
		presentes[mac] = true
		if macEnLibreta(libreta, mac) {
			delete(est.Pendientes, mac)
			continue
		}
		if _, aprendida := est.Aprendidas[mac]; aprendida {
			delete(est.Pendientes, mac)
			continue
		}
		if nombreConocido(d.Nombre, libreta) {
			est.Aprendidas[mac] = d.Nombre
			delete(est.Pendientes, mac)
			continue
		}
		sospechoso := sospechosoRed{MAC: mac, IP: d.IP, Nombre: d.Nombre, PrimeraVez: censo.Fecha}
		if _, ya := est.Pendientes[mac]; !ya {
			est.Pendientes[mac] = sospechoso
			continue
		}
		if _, alertado := est.Alertados[mac]; !alertado {
			est.Alertados[mac] = censo.Fecha
			paraAlertar = append(paraAlertar, sospechoso)
		}
	}
	// Quien ya no está deja de contar: si vuelve, la
	// cuenta de los dos censos empieza de nuevo.
	for mac := range est.Pendientes {
		if !presentes[mac] {
			delete(est.Pendientes, mac)
		}
	}
	for mac := range est.Alertados {
		if !presentes[mac] {
			delete(est.Alertados, mac)
		}
	}
	return paraAlertar
}

// VigilarRed es la ronda del vigía: cada cinco minutos
// juzga el censo más nuevo que el brazo haya traído y que
// aún no se haya juzgado. Sin censo nuevo, la ronda calla.
func (c *Coordinador) VigilarRed(ctx context.Context, dirMemoria string) {
	if c.brazo == nil {
		return
	}
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.rondaRed(ctx, dirMemoria)
		}
	}
}

func (c *Coordinador) rondaRed(ctx context.Context, dirMemoria string) {
	nombres, err := c.brazo.ListarCensos(ctx)
	if err != nil || len(nombres) == 0 {
		return
	}
	sort.Strings(nombres)
	nuevo := nombres[len(nombres)-1]
	est := c.cargarEstadoRed(ctx)
	if nuevo <= est.UltimoCenso {
		return
	}
	censo, err := c.brazo.LeerCenso(ctx, nuevo)
	if err != nil {
		c.log.Aviso("vigía de red: censo %s ilegible: %v", nuevo, err)
		return
	}
	libreta := leerLibreta(dirMemoria)
	paraAlertar := clasificarCenso(censo, libreta, &est)
	est.UltimoCenso = nuevo
	_ = c.memoria.Aprender(ctx, "red", remote.ResumenCenso(censo), "censo")
	c.guardarEstadoRed(ctx, est)
	for _, s := range paraAlertar {
		c.avisar(monitor.Alerta{
			Nivel:  monitor.NivelVigilar,
			Titulo: "Alguien nuevo en la red",
			Detalle: fmt.Sprintf("Un aparato desconocido sigue conectado: IP %s, MAC %s, se anuncia como %q. Primera vista: %s.",
				s.IP, s.MAC, s.Nombre, s.PrimeraVez),
		})
		// La alerta pasa; la nota queda: el día que se
		// pregunte «¿cuándo entró alguien nuevo?», la
		// respuesta está en el índice, no en el aire.
		_, _ = c.AnotarNota(ctx, "del vigía de red",
			fmt.Sprintf("alguien nuevo en la red: IP %s, MAC %s, se anuncia como %q. Primera vista: %s.",
				s.IP, s.MAC, s.Nombre, s.PrimeraVez))
	}
	c.log.Evento("vigía de red", "censo juzgado el del "+censo.Fecha)
}
