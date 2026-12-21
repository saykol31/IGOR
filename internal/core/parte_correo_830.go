package core

import (
	"context"
	"fmt"
	"time"

	"igor/internal/monitor"
)

// El parte de correo de las 8:30 (fallo de Esequiel,
// 2026-12-15): cada mañana el resumen medular sale por el
// canal de siempre — difusor con outbox persistente, el
// flujo 2 por el que Igor llama — sin esperar a que
// pregunten. Una vez al día, America/Chicago; el estado
// guarda el último día entregado para no duplicar al
// reiniciar. Si Igor estaba caído a las 8:30, el parte
// se recupera esa mañana, pero con hora límite 12:00
// (fallo de Esequiel, 2026-12-20): pasada la límite se
// omite, se anota y el día queda marcado, para que el
// parte de la mañana no salga de noche ni se arrastre.
// El día de la instalación no sale retroactivo: la
// primera ronda fija la línea base.

const claveParteCorreo830 = "parte-correo-830"

type estadoParteCorreo830 struct {
	Ultimo string `json:"ultimo"`
}

// zonaCasa es la zona de la casa: America/Chicago, con
// su horario de verano; sin tzdata, la local declarada
// por el propio sello del parte.
func zonaCasa() *time.Location {
	if zona, err := time.LoadLocation("America/Chicago"); err == nil {
		return zona
	}
	return time.Local
}

func horaParteCorreo830(dia time.Time) time.Time {
	zona := zonaCasa()
	dia = dia.In(zona)
	return time.Date(dia.Year(), dia.Month(), dia.Day(), 8, 30, 0, 0, zona)
}

// horaLimiteParteCorreo830 es el mediodía de la casa:
// el parte de las 8:30 se recupera solo antes de las
// 12:00 America/Chicago (fallo de Esequiel, 2026-12-20).
func horaLimiteParteCorreo830(dia time.Time) time.Time {
	zona := zonaCasa()
	dia = dia.In(zona)
	return time.Date(dia.Year(), dia.Month(), dia.Day(), 12, 0, 0, 0, zona)
}

// proximaParteCorreo830 es la próxima 8:30 de la casa
// estrictamente después de ahora.
func proximaParteCorreo830(ahora time.Time) time.Time {
	candidata := horaParteCorreo830(ahora)
	if !ahora.Before(candidata) {
		candidata = horaParteCorreo830(ahora.AddDate(0, 0, 1))
	}
	return candidata
}

// enviarParteCorreo830SiToca entrega el parte de hoy si
// ya pasaron las 8:30 y aún no salió. Sin avisador
// conectado no marca el día: reintenta en la ronda
// siguiente, el aviso no se consume en silencio.
func (c *Coordinador) enviarParteCorreo830SiToca(ctx context.Context, ahora time.Time) (bool, error) {
	ahora = ahora.In(zonaCasa())
	hoy := ahora.Format("2006-01-02")
	est := cargarEstado(c, ctx, claveParteCorreo830, estadoParteCorreo830{}, func(*estadoParteCorreo830) {})
	if est.Ultimo == "" {
		// Línea base del día de la instalación: no se
		// manda de noche el parte de la mañana.
		est.Ultimo = hoy
		guardarEstado(c, ctx, claveParteCorreo830, est)
		return false, nil
	}
	if est.Ultimo == hoy || ahora.Before(horaParteCorreo830(ahora)) {
		return false, nil
	}
	if !ahora.Before(horaLimiteParteCorreo830(ahora)) {
		// Pasó la hora límite: se omite y el día queda
		// marcado; mañana a las 8:30 sale el suyo.
		est.Ultimo = hoy
		guardarEstado(c, ctx, claveParteCorreo830, est)
		if c.log != nil {
			c.log.Evento("correo", "parte de las 8:30 omitido por hora límite 12:00 del "+hoy)
		}
		return false, nil
	}
	parte, err := c.ParteDiarioCorreo(ctx, "ezekiel", QuienEsequiel)
	if err != nil {
		return false, err
	}
	if !c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelInfo,
		Titulo:  "Parte de correo de las 8:30",
		Detalle: parte,
	}) {
		return false, fmt.Errorf("sin avisador conectado: el parte de las 8:30 no se consumió")
	}
	est.Ultimo = hoy
	guardarEstado(c, ctx, claveParteCorreo830, est)
	c.log.Evento("correo", "parte de las 8:30 entregado por el difusor")
	return true, nil
}

// VigilarParteCorreo830 es la ronda del parte de la
// mañana: juzga cada minuto y entrega una vez al día.
func (c *Coordinador) VigilarParteCorreo830(ctx context.Context) {
	if _, err := c.enviarParteCorreo830SiToca(ctx, time.Now()); err != nil && c.log != nil {
		c.log.Aviso("parte de correo 8:30: %v", err)
	}
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ahora := <-t.C:
			if _, err := c.enviarParteCorreo830SiToca(ctx, ahora); err != nil && c.log != nil {
				c.log.Aviso("parte de correo 8:30: %v", err)
			}
		}
	}
}
