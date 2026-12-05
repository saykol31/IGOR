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
	estado := p.cargarEstado()
	for i, v := range p.vigilias {
		proximas[i] = ahora.Add(v.Periodo)
		if texto, ok := estado.Proximas[v.Nombre]; ok {
			if t, err := time.Parse(time.RFC3339, texto); err == nil {
				proximas[i] = t
			}
		}
	}
	debidas := estado.Debidas
	p.reconciliar(proximas, debidas)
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
				p.disparar(ctx, v, proximas, debidas, i, ahora)
			}
		}
	}
}

// reconciliar ajusta las próximas corridas con las deudas
// del estado (F): una corrida cuya entrega quedó anotada y
// nunca se confirmó se debe — su vigilia corre al primer
// tic, adelantando su próxima a la hora debida.
func (p *PlanificadorVigilias) reconciliar(proximas []time.Time, debidas map[string]string) {
	for i, v := range p.vigilias {
		texto, ok := debidas[v.Nombre]
		if !ok {
			continue
		}
		if t, err := time.Parse(time.RFC3339, texto); err == nil && t.Before(proximas[i]) {
			proximas[i] = t
		}
	}
}

// estadoVigilias es el estado durable de las vigilias: el
// calendario de próximas corridas y las deudas — corridas
// vencidas cuya entrega quedó anotada antes de encolar y
// aún no se confirma (F). El formato anterior (el mapa
// plano nombre → próxima) se sigue leyendo al cargar: un
// calendario viejo se levanta como próximas, sin deudas.
type estadoVigilias struct {
	Proximas map[string]string `json:"proximas"`
	Debidas  map[string]string `json:"debidas,omitempty"`
}

// cargarEstado lee el estado guardado. Sin archivo o
// ilegible, devuelve el estado vacío: la casa arranca su
// calendario de cero, como la primera vez.
func (p *PlanificadorVigilias) cargarEstado() estadoVigilias {
	estado := estadoVigilias{Proximas: map[string]string{}, Debidas: map[string]string{}}
	if p.rutaEstado == "" {
		return estado
	}
	crudo, err := os.ReadFile(p.rutaEstado)
	if err != nil {
		return estado
	}
	var nuevo estadoVigilias
	if json.Unmarshal(crudo, &nuevo) == nil && nuevo.Proximas != nil {
		estado.Proximas = nuevo.Proximas
		if nuevo.Debidas != nil {
			estado.Debidas = nuevo.Debidas
		}
		return estado
	}
	var viejo map[string]string
	if json.Unmarshal(crudo, &viejo) == nil {
		estado.Proximas = viejo
	}
	return estado
}

// guardarEstado persiste el calendario y las deudas, de
// forma atómica (temporal y renombre): un corte a mitad de
// escritura no corrompe el estado anterior. Devuelve el
// error: quien anota una deuda decide con él, porque sin
// deuda durable no hay entrega que valga.
func (p *PlanificadorVigilias) guardarEstado(proximas []time.Time, debidas map[string]string) error {
	if p.rutaEstado == "" {
		return nil
	}
	estado := estadoVigilias{Proximas: map[string]string{}, Debidas: debidas}
	for i, v := range p.vigilias {
		estado.Proximas[v.Nombre] = proximas[i].UTC().Format(time.RFC3339)
	}
	crudo, err := json.Marshal(estado)
	if err != nil {
		return err
	}
	temporal := p.rutaEstado + ".tmp"
	if err := os.WriteFile(temporal, crudo, 0o644); err != nil {
		return err
	}
	return os.Rename(temporal, p.rutaEstado)
}

// disparar entrega una vigilia vencida con entrega durable
// (F): primero anota la deuda en el estado, después encola,
// y solo entonces avanza el calendario y borra la deuda, en
// una sola escritura. Un corte entre la anotación y el
// encolado deja la deuda viva: al arrancar se reconcilia y
// la corrida no se pierde. Si la deuda no se puede anotar,
// no se encola — encolar sin deuda durable es lo que
// duplicaba la corrida al reiniciar —: la vigilia sigue
// vencida y se reintenta al próximo tic. Si el encolado
// falla, la deuda también queda: la entrega se reintenta,
// no se olvida.
func (p *PlanificadorVigilias) disparar(ctx context.Context, v Vigilia, proximas []time.Time, debidas map[string]string, i int, ahora time.Time) {
	_, ya := debidas[v.Nombre]
	if !ya {
		debidas[v.Nombre] = proximas[i].UTC().Format(time.RFC3339)
		if err := p.guardarEstado(proximas, debidas); err != nil {
			if p.bitacora != nil {
				p.bitacora.Error("vigilias: anotar la deuda de %s: %v", v.Nombre, err)
			}
			return
		}
	}
	if ya {
		// La deuda viene del estado: pudo quedar de un
		// corte entre el encolado y su confirmación. Antes
		// de encolar una copia, se mira la cola: si la
		// tarea de esta vigilia ya nació después de la hora
		// debida, la deuda se da por entregada.
		debida, _ := time.Parse(time.RFC3339, debidas[v.Nombre])
		existe, err := p.cola.TrabajoDeLaVigiliaDesde(ctx, "Vigilia "+v.Nombre, debida)
		if err == nil && existe {
			delete(debidas, v.Nombre)
			proximas[i] = ahora.Add(v.Periodo)
			if err := p.guardarEstado(proximas, debidas); err != nil && p.bitacora != nil {
				p.bitacora.Error("vigilias: guardar el calendario: %v", err)
			}
			return
		}
	}
	if err := p.encolar(ctx, v); err != nil {
		if p.bitacora != nil {
			p.bitacora.Error("vigilia %s: encolar: %v", v.Nombre, err)
		}
		return
	}
	delete(debidas, v.Nombre)
	proximas[i] = ahora.Add(v.Periodo)
	if err := p.guardarEstado(proximas, debidas); err != nil && p.bitacora != nil {
		p.bitacora.Error("vigilias: guardar el calendario: %v", err)
	}
}

// encolar convierte una vigilia vencida en trabajo y
// devuelve el error del encolado, para que disparar decida
// la deuda. Un plan fuera del catálogo cerrado no es un
// error de entrega: se avisa y la deuda se da por resuelta,
// porque insistir no lo mete en el catálogo.
func (p *PlanificadorVigilias) encolar(ctx context.Context, v Vigilia) error {
	plan, ok := jobs.PlanDesdeTitulo(v.TituloTrabajo)
	if !ok {
		if p.bitacora != nil {
			p.bitacora.Aviso("vigilia %s: el plan «%s» no está en el catálogo cerrado", v.Nombre, v.TituloTrabajo)
		}
		return nil
	}
	_, err := p.cola.EncolarTrabajo(ctx, jobs.Trabajo{
		Plan: plan,
		Peticion: contrato.Peticion{
			Quien: contrato.QuienSistema, Canal: "interno",
			Objetivo: "Vigilia " + v.Nombre,
		},
	})
	return err
}
