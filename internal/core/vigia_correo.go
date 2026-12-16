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

	"igor/internal/monitor"
)

// El vigía del correo (fallo del 2026-12-10, piso 2 del
// circuito reverberante del correo): cuando un remitente
// desconocido escribe 5 correos en 7 días o menos, Igor
// propone clasificarlo y espera el fallo de Esequiel —
// la clasificación que hoy se hizo a mano, convertida en
// circuito. Igor propone; cerrar puertas sigue siendo
// orden con aprobación, nunca suya.
//
// La libreta de remitentes clasificados vive en
// REMITENTES.md, en la memoria: el archivo manda, como
// la libreta de la red en HOUSE.md. Lo que Esequiel
// escribe ahí deja de ser desconocido en la ronda
// siguiente; lo que borra, vuelve a serlo.

// umbralRemitente: correos en siete días a partir de los
// cuales un remitente desconocido merece propuesta.
// Número de Esequiel, fallado el 2026-12-10.
const umbralRemitente = 5

// recordatorioRemitente es el silencio mínimo entre
// avisos del mismo remitente sin clasificar.
const recordatorioRemitente = 3 * 24 * time.Hour

var reDominio = regexp.MustCompile(`[a-z0-9][a-z0-9.-]*\.[a-z]{2,}`)

// leerLibretaRemitentes lee los dominios clasificados de
// REMITENTES.md: cualquier dominio escrito en el archivo
// es conocido, diga la clase que diga al lado.
// leerLibretaRemitentes devuelve error si REMITENTES.md no
// se puede leer: sin libreta todos serían «desconocidos» y
// el vigía propondría a la casa entera (medias repasada).
func leerLibretaRemitentes(dirMemoria string) (map[string]bool, error) {
	conocidos := map[string]bool{}
	crudo, err := os.ReadFile(filepath.Join(dirMemoria, "REMITENTES.md"))
	if err != nil {
		return nil, err
	}
	for _, dominio := range reDominio.FindAllString(strings.ToLower(string(crudo)), -1) {
		conocidos[dominio] = true
	}
	return conocidos, nil
}

// propuestaRemitente es la propuesta viva de un dominio:
// cuándo se avisó por última vez y cuántos avisos van.
type propuestaRemitente struct {
	UltimoAviso string `json:"ultimo_aviso"`
	Avisos      int    `json:"avisos"`
}

// estadoVigiaCorreo es la memoria del vigía entre
// rondas, guardada en la tabla de estados, clave
// «vigia-correo».
type estadoVigiaCorreo struct {
	Propuestas map[string]propuestaRemitente `json:"propuestas"`
}

// avisoRemitente es lo que una ronda decidió avisar: el
// dominio, su cuenta de la semana y si es recordatorio.
type avisoRemitente struct {
	Dominio      string
	Correos      int
	Recordatorio bool
}

// juzgarRemitentes cruza la cuenta de la semana con la
// libreta y el estado del vigía. Devuelve los avisos de
// esta ronda; el estado se muta al día. Función pura:
// sin reloj propio ni memoria, para que el examen la
// juzgue.
func juzgarRemitentes(cuentas map[string]int, conocidos map[string]bool, est *estadoVigiaCorreo, ahora time.Time) []avisoRemitente {
	dominios := make([]string, 0, len(cuentas))
	for dominio := range cuentas {
		dominios = append(dominios, dominio)
	}
	sort.Strings(dominios)
	var avisos []avisoRemitente
	for _, dominio := range dominios {
		if conocidos[dominio] || cuentas[dominio] < umbralRemitente {
			// Clasificado o por debajo del umbral: la
			// propuesta, si la había, muere.
			delete(est.Propuestas, dominio)
			continue
		}
		aviso := avisoRemitente{Dominio: dominio, Correos: cuentas[dominio]}
		p, viva := est.Propuestas[dominio]
		if !viva {
			est.Propuestas[dominio] = propuestaRemitente{
				UltimoAviso: ahora.UTC().Format(time.RFC3339),
				Avisos:      1,
			}
			avisos = append(avisos, aviso)
			continue
		}
		ultimo, err := time.Parse(time.RFC3339, p.UltimoAviso)
		if err == nil && ahora.Sub(ultimo) >= recordatorioRemitente {
			p.UltimoAviso = ahora.UTC().Format(time.RFC3339)
			p.Avisos++
			est.Propuestas[dominio] = p
			aviso.Recordatorio = true
			avisos = append(avisos, aviso)
		}
	}
	// Quien dejó de escribir deja de contar: su propuesta
	// muere con su silencio.
	for dominio := range est.Propuestas {
		if _, sigue := cuentas[dominio]; !sigue {
			delete(est.Propuestas, dominio)
		}
	}
	return avisos
}

func (c *Coordinador) cargarEstadoVigiaCorreo(ctx context.Context) estadoVigiaCorreo {
	return cargarEstado(c, ctx, "vigia-correo",
		estadoVigiaCorreo{Propuestas: map[string]propuestaRemitente{}},
		func(e *estadoVigiaCorreo) {
			if e.Propuestas == nil {
				e.Propuestas = map[string]propuestaRemitente{}
			}
		})
}

func (c *Coordinador) guardarEstadoVigiaCorreo(ctx context.Context, e estadoVigiaCorreo) {
	guardarEstado(c, ctx, "vigia-correo", e)
}

// VigilarCorreo es la ronda del vigía: juzga al arrancar
// y después cada seis horas, que la frecuencia del
// correo se mide en días.
func (c *Coordinador) VigilarCorreo(ctx context.Context, dirMemoria string) {
	if c.brazo == nil {
		return
	}
	c.rondaCorreo(ctx, dirMemoria)
	t := time.NewTicker(6 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.rondaCorreo(ctx, dirMemoria)
		}
	}
}

func (c *Coordinador) rondaCorreo(ctx context.Context, dirMemoria string) {
	cuentas, err := c.brazo.ContarRemitentes(ctx)
	if err != nil {
		c.log.Aviso("vigía del correo: %v", err)
		return
	}
	conocidos, err := leerLibretaRemitentes(dirMemoria)
	if err != nil {
		c.log.Aviso("vigía del correo: libreta REMITENTES.md ilegible, no juzgo: %v", err)
		return
	}
	est := c.cargarEstadoVigiaCorreo(ctx)
	avisos := juzgarRemitentes(cuentas, conocidos, &est, time.Now())
	// Avisar antes de guardar (rebanada 3 medias): si el
	// difusor cae, la propuesta no queda marcada y la
	// ronda siguiente reintenta; guardar primero perdía
	// el aviso en silencio.
	for _, a := range avisos {
		detalle := fmt.Sprintf("El remitente %s escribió %d correos en los últimos 7 días y no está en la libreta. Propongo clasificarlo; espero tu fallo.",
			a.Dominio, a.Correos)
		if a.Recordatorio {
			detalle = "Sigue sin clasificar. " + detalle
		}
		c.avisar(monitor.Alerta{
			Nivel:   monitor.NivelVigilar,
			Titulo:  "Remitente nuevo frecuente: " + a.Dominio,
			Detalle: detalle,
		})
		// La propuesta pasa; la nota queda: tu fallo
		// sobre este remitente es material de ficha.
		_, _ = c.AnotarNota(ctx, "del vigía del correo", detalle)
		c.log.Evento("vigía del correo", detalle)
	}
	c.guardarEstadoVigiaCorreo(ctx, est)
}
