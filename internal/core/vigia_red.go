package core

import (
	"context"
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
//  2. MAC nueva pero nombre anunciado distintivo y
//     conocido → el mismo aparato con la MAC rotada (el
//     vicio del wifi y de Apple): de la casa, y la MAC
//     nueva se aprende. Un hostname genérico («iphone»,
//     «casa») no es identidad (repasada 2026-12-15).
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
// leerLibreta devuelve error si HOUSE.md no se puede leer:
// libreta ilegible no es «todos desconocidos» (medias
// repasada 2026-12-15) — es un hueco, y sin libreta no se
// juzga ni se borra lo aprendido.
func leerLibreta(dirMemoria string) ([]entradaLibreta, error) {
	crudo, err := os.ReadFile(filepath.Join(dirMemoria, "HOUSE.md"))
	if err != nil {
		return nil, err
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
	return libreta, nil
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

// nombresGenericos son tipos de aparato o palabras de la
// casa: anunciarse así no prueba ser el de la libreta.
var nombresGenericos = map[string]bool{
	"iphone": true, "ipad": true, "ipod": true, "macbook": true,
	"imac": true, "android": true, "samsung": true, "galaxy": true,
	"casa": true, "home": true, "router": true, "pc": true,
	"laptop": true, "telefono": true, "celular": true, "movil": true,
	"tv": true, "smarttv": true, "printer": true, "impresora": true,
	"desktop": true, "windows": true, "linux": true, "unknown": true,
}

func normalizarNombre(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, r := range []string{"-", "_", ".", ",", ";", ":", "(", ")"} {
		s = strings.ReplaceAll(s, r, " ")
	}
	return strings.Join(strings.Fields(s), " ")
}

// nombreConocido exige nombre distintivo: frase completa de
// al menos dos palabras presente en la viñeta, o una sola
// palabra larga y no genérica como token exacto. Subcadena
// suelta no basta.
func nombreConocido(nombre string, libreta []entradaLibreta) bool {
	n := normalizarNombre(nombre)
	palabras := strings.Fields(n)
	if len(palabras) == 0 || strings.HasPrefix(n, "unknown") {
		return false
	}
	distintivo := false
	for _, palabra := range palabras {
		if !nombresGenericos[palabra] && len(palabra) >= 3 {
			distintivo = true
		}
	}
	if !distintivo {
		return false
	}
	if len(palabras) == 1 && (len(n) < 6 || nombresGenericos[n]) {
		return false
	}
	for _, e := range libreta {
		texto := " " + normalizarNombre(e.texto) + " "
		if strings.Contains(texto, " "+n+" ") {
			return true
		}
	}
	return false
}

// Aprendidas guarda «nombre\x00última vista RFC3339»: sin
// fecha no hay caducidad que valga. Los valores viejos sin
// fecha se revalidan contra la libreta y se fechan hoy.
const caducidadAprendida = 30 * 24 * time.Hour

func partirAprendida(valor string) (nombre, vista string) {
	if i := strings.Index(valor, "\x00"); i >= 0 {
		return valor[:i], valor[i+1:]
	}
	return valor, ""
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
	UltimoCenso string                   `json:"ultimo_censo"`
	Aprendidas  map[string]string        `json:"aprendidas"`
	Pendientes  map[string]sospechosoRed `json:"pendientes"`
	Alertados   map[string]string        `json:"alertados"`
}

func (c *Coordinador) cargarEstadoRed(ctx context.Context) estadoRed {
	return cargarEstado(c, ctx, "red",
		estadoRed{
			Aprendidas: map[string]string{},
			Pendientes: map[string]sospechosoRed{},
			Alertados:  map[string]string{},
		},
		func(e *estadoRed) {
			if e.Aprendidas == nil {
				e.Aprendidas = map[string]string{}
			}
			if e.Pendientes == nil {
				e.Pendientes = map[string]sospechosoRed{}
			}
			if e.Alertados == nil {
				e.Alertados = map[string]string{}
			}
		})
}

func (c *Coordinador) guardarEstadoRed(ctx context.Context, e estadoRed) {
	guardarEstado(c, ctx, "red", e)
}

// clasificarCenso cruza un censo con la libreta y el
// estado del vigía, aplicando las tres reglas. Devuelve
// los sospechosos que cumplen la regla de los dos censos
// seguidos y deben alertarse en esta ronda. El estado se
// muta: aprendizajes, pendientes y alertados al día.
func clasificarCenso(censo contrato.CensoRed, libreta []entradaLibreta, est *estadoRed) []sospechosoRed {
	presentes := map[string]bool{}
	var paraAlertar []sospechosoRed
	ahora, errFecha := time.Parse(time.RFC3339, censo.Fecha)
	// Revocar y caducar antes de juzgar: si la ficha salió
	// de HOUSE.md, lo aprendido deja de ser conocido; si
	// lleva más de 30 días sin verse, se olvida.
	for mac, valor := range est.Aprendidas {
		nombre, vista := partirAprendida(valor)
		if !nombreConocido(nombre, libreta) {
			delete(est.Aprendidas, mac)
			continue
		}
		if errFecha == nil {
			cuando, errVista := time.Parse(time.RFC3339, vista)
			if vista == "" || errVista != nil || cuando.After(ahora) || ahora.Sub(cuando) > caducidadAprendida {
				// Caducada: solo se renueva si el aparato está
				// en este censo con su nombre distintivo; si
				// no está, se olvida aquí.
				sigue := false
				for _, d := range censo.Dispositivos {
					if strings.ToLower(strings.TrimSpace(d.MAC)) == mac && nombreConocido(d.Nombre, libreta) {
						sigue = true
					}
				}
				if !sigue {
					delete(est.Aprendidas, mac)
				}
			}
		}
	}
	for _, d := range censo.Dispositivos {
		mac := strings.ToLower(strings.TrimSpace(d.MAC))
		if mac == "" || presentes[mac] {
			// Duplicado en el mismo censo no es una
			// segunda vista: la regla es dos censos
			// seguidos, no dos filas.
			continue
		}
		presentes[mac] = true
		if macEnLibreta(libreta, mac) {
			delete(est.Pendientes, mac)
			continue
		}
		if valor, aprendida := est.Aprendidas[mac]; aprendida {
			// Renovar la última vista: la caducidad cuenta
			// desde que se vio, no desde que se aprendió.
			nombre, _ := partirAprendida(valor)
			est.Aprendidas[mac] = nombre + "\x00" + censo.Fecha
			delete(est.Pendientes, mac)
			continue
		}
		if nombreConocido(d.Nombre, libreta) {
			est.Aprendidas[mac] = d.Nombre + "\x00" + censo.Fecha
			delete(est.Pendientes, mac)
			continue
		}
		sospechoso := sospechosoRed{MAC: mac, IP: d.IP, Nombre: d.Nombre, PrimeraVez: censo.Fecha}
		if pendiente, ya := est.Pendientes[mac]; !ya {
			est.Pendientes[mac] = sospechoso
			continue
		} else {
			// La alerta dice la primera vista real.
			sospechoso.PrimeraVez = pendiente.PrimeraVez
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
	libreta, err := leerLibreta(dirMemoria)
	if err != nil {
		c.log.Aviso("vigía de red: libreta HOUSE.md ilegible, no juzgo el censo: %v", err)
		return
	}
	paraAlertar := clasificarCenso(censo, libreta, &est)
	est.UltimoCenso = nuevo
	_ = c.memoria.Aprender(ctx, "red", remote.ResumenCenso(censo), "censo")
	// Avisar antes de guardar (rebanada 3 medias): aviso
	// caído no marca alertado ni censo juzgado.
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
	c.guardarEstadoRed(ctx, est)
	c.log.Evento("vigía de red", "censo juzgado el del "+censo.Fecha)
}
