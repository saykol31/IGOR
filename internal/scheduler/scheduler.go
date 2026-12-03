// El planificador de vigilias: cada revisión periódica nace de una necesidad.
package scheduler

import (
	"context"
	"encoding/json"
	"os"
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
	// rutaEstado es dónde vive el calendario persistido de las
	// vigilias (C-05); vacía = calendario solo en RAM.
	rutaEstado string
}

// NuevoPlanificador crea el planificador de vigilias.
func NuevoPlanificador(c *jobs.Cola, v []Vigilia, b Registro) *PlanificadorVigilias {
	return &PlanificadorVigilias{cola: c, vigilias: v, bitacora: b}
}

// NuevoPlanificadorConEstado crea el planificador con el
// calendario persistido en la ruta dada (C-05): las próximas
// corridas sobreviven al proceso.
func NuevoPlanificadorConEstado(c *jobs.Cola, v []Vigilia, b Registro, rutaEstado string) *PlanificadorVigilias {
	p := NuevoPlanificador(c, v, b)
	p.rutaEstado = rutaEstado
	return p
}

// Servir corre los relojes de todas las vigilias hasta cancelar.
// Igor no nace atosigando: la primera vez de la casa cada vigilia
// espera su periodo completo; después manda el calendario
// guardado (C-05) y un reinicio no retrasa ninguna vigilia.
func (p *PlanificadorVigilias) Servir(ctx context.Context) {
	proximas := make([]time.Time, len(p.vigilias))
	ahora := time.Now()
	// El calendario sobrevive al proceso (C-05): las próximas
	// corridas se levantan del estado guardado. Una vigilia
	// vencida durante el apagón se debe: corre al primer tic,
	// no un periodo después. Solo sin estado (la primera vez
	// de la casa) cada vigilia espera su periodo completo.
	guardadas := p.cargarCalendario()
	for i, v := range p.vigilias {
		if t, ok := guardadas[v.Nombre]; ok {
			proximas[i] = t
		} else {
			proximas[i] = ahora.Add(v.Periodo)
		}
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
				p.guardarCalendario(proximas)
				p.encolar(ctx, v)
			}
		}
	}
}

// cargarCalendario lee las próximas corridas guardadas (nombre
// → instante). Sin archivo o ilegible, devuelve el mapa vacío:
// la casa arranca su calendario de cero, como la primera vez.
func (p *PlanificadorVigilias) cargarCalendario() map[string]time.Time {
	salida := map[string]time.Time{}
	if p.rutaEstado == "" {
		return salida
	}
	crudo, err := os.ReadFile(p.rutaEstado)
	if err != nil {
		return salida
	}
	var guardado map[string]string
	if json.Unmarshal(crudo, &guardado) != nil {
		return salida
	}
	for nombre, texto := range guardado {
		if t, err := time.Parse(time.RFC3339, texto); err == nil {
			salida[nombre] = t
		}
	}
	return salida
}

// guardarCalendario persiste las próximas corridas. Un fallo al
// guardar se anota y no detiene las vigilias: el calendario en
// RAM sigue mandando hasta el próximo reinicio.
func (p *PlanificadorVigilias) guardarCalendario(proximas []time.Time) {
	if p.rutaEstado == "" {
		return
	}
	guardado := map[string]string{}
	for i, v := range p.vigilias {
		guardado[v.Nombre] = proximas[i].UTC().Format(time.RFC3339)
	}
	crudo, err := json.Marshal(guardado)
	if err == nil {
		err = os.WriteFile(p.rutaEstado, crudo, 0o644)
	}
	if err != nil && p.bitacora != nil {
		p.bitacora.Error("vigilias: guardar el calendario: %v", err)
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
