// El planificador de vigilias: cada revisión periódica nace de una necesidad.
package scheduler

import (
	"context"
	"time"

	"igor/internal/contrato"
	"igor/internal/jobs"
)

// Registro es lo que el planificador necesita de la bitácora.
type Registro interface {
	Aviso(formato string, args ...any)
	Error(formato string, args ...any)
}

// PlanificadorVigilias encola los trabajos de las vigilias cuando
// su periodo vence. No ejecuta nada: encarga, y la cola trabaja.
type PlanificadorVigilias struct {
	cola     *jobs.Cola
	vigilias []Vigilia
	bitacora Registro
}

// NuevoPlanificador crea el planificador de vigilias.
func NuevoPlanificador(c *jobs.Cola, v []Vigilia, b Registro) *PlanificadorVigilias {
	return &PlanificadorVigilias{cola: c, vigilias: v, bitacora: b}
}

// Servir corre los relojes de todas las vigilias hasta cancelar.
// Cada vigilia espera su periodo completo antes de la primera
// corrida: Igor no nace atosigando; la primera revisión la pide
// una persona o llega a su hora.
func (p *PlanificadorVigilias) Servir(ctx context.Context) {
	proximas := make([]time.Time, len(p.vigilias))
	ahora := time.Now()
	for i, v := range p.vigilias {
		proximas[i] = ahora.Add(v.Periodo)
		_ = v
	}
	reloj := time.NewTicker(time.Minute)
	defer reloj.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ahora := <-reloj.C:
			for i, v := range p.vigilias {
				if ahora.Before(proximas[i]) {
					continue
				}
				proximas[i] = ahora.Add(v.Periodo)
				p.encolar(ctx, v)
			}
		}
	}
}

// encolar convierte una vigilia vencida en trabajo.
func (p *PlanificadorVigilias) encolar(ctx context.Context, v Vigilia) {
	plan, ok := jobs.PlanDesdeTitulo(v.TituloTrabajo)
	if !ok {
		if p.bitacora != nil {
			p.bitacora.Aviso("vigilia %s: el plan «%s» no está en el catálogo cerrado", v.Nombre, v.TituloTrabajo)
		}
		return
	}
	_, err := p.cola.EncolarTrabajo(ctx, jobs.Trabajo{
		Plan: plan,
		Peticion: contrato.Peticion{
			Quien: contrato.QuienSistema, Canal: "interno",
			Objetivo: "Vigilia " + v.Nombre,
		},
	})
	if err != nil && p.bitacora != nil {
		p.bitacora.Error("vigilia %s: encolar: %v", v.Nombre, err)
	}
}
