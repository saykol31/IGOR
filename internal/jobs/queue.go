// La cola de trabajos.
package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"igor/internal/memory"
	"igor/internal/planner"
)

// Cola registra los trabajos en la memoria y los sirve a los
// trabajadores. El registro en la base es la fuente de verdad de
// los estados Y del plan (R-5): el plan viaja persistido con la
// tarea; el mapa del proceso es solo la vía rápida para los
// trabajos nacidos en esta vida.
type Cola struct {
	memoria  *memory.Almacen
	aviso    chan struct{}
	avisador AvisadorTrabajos
	// muAvisador guarda la fijación/lectura del avisador:
	// se conecta tras el arranque, con la cola ya avisando.
	muAvisador sync.RWMutex

	mu     sync.Mutex
	planes map[int64]Trabajo // vía rápida: nacidos en este proceso, por id de tarea
}

// NuevaCola crea la cola sobre la memoria.
func NuevaCola(m *memory.Almacen) *Cola {
	return &Cola{memoria: m, aviso: make(chan struct{}, 1), planes: map[int64]Trabajo{}}
}

// FijarAvisador conecta el anuncio de los cambios de estado de
// las tareas (los acuses de estado). Sin avisador, los estados
// cambian como siempre, en silencio.
func (c *Cola) FijarAvisador(a AvisadorTrabajos) {
	c.muAvisador.Lock()
	defer c.muAvisador.Unlock()
	c.avisador = a
}

// avisar anuncia un cambio de estado si hay avisador.
func (c *Cola) avisar(id int64, titulo, estado string) {
	c.muAvisador.RLock()
	avisador := c.avisador
	c.muAvisador.RUnlock()
	if avisador != nil {
		avisador.AvisarTrabajo(id, titulo, estado)
	}
}

// sobreConVigilia es el sobre persistido con la marca de la
// vigilia que parió el trabajo (bajas familia 9): la corrida
// de una vigilia se reconoce por esta marca, no por el texto
// del objetivo, que cualquiera puede escribir igual.
type sobreConVigilia struct {
	sobreTrabajo
	Vigilia string `json:"vigilia,omitempty"`
}

// EncolarTrabajo registra el plan como tarea pendiente, guarda el
// plan para su reclamo y despierta a los trabajadores.
func (c *Cola) EncolarTrabajo(ctx context.Context, t Trabajo) (int64, error) {
	return c.encolarTrabajo(ctx, t, "")
}

// EncolarTrabajoVigilia encola la corrida de una vigilia con
// su marca en el sobre: es la única vía que la marca, y un
// trabajo corriente con el mismo objetivo no la lleva.
func (c *Cola) EncolarTrabajoVigilia(ctx context.Context, t Trabajo, nombre string) (int64, error) {
	if nombre == "" {
		return 0, fmt.Errorf("encolar la corrida de una vigilia sin nombre")
	}
	return c.encolarTrabajo(ctx, t, nombre)
}

func (c *Cola) encolarTrabajo(ctx context.Context, t Trabajo, vigilia string) (int64, error) {
	sobre, err := json.Marshal(sobreConVigilia{
		sobreTrabajo: sobreTrabajo{Plan: t.Plan, Peticion: t.Peticion, Ciclo: t.Ciclo, Vuelta: t.Vuelta, CicloRaiz: t.CicloRaiz},
		Vigilia:      vigilia,
	})
	if err != nil {
		return 0, fmt.Errorf("persistir el plan: %w", err)
	}
	id, err := c.memoria.CrearTareaConPlan(ctx, t.Plan.Titulo, t.Plan.Objetivo, string(sobre))
	if err != nil {
		return 0, err
	}
	t.Plan.ID = id
	c.mu.Lock()
	c.planes[id] = t
	c.mu.Unlock()
	// El objetivo fue reconocido (el plan existe) y el trabajo
	// quedó registrado: los dos primeros acuses de su vida.
	c.avisar(id, t.Plan.Titulo, EstadoAceptado)
	c.avisar(id, t.Plan.Titulo, EstadoEnCola)
	select {
	case c.aviso <- struct{}{}:
	default:
	}
	return id, nil
}

// Aviso es el canal que despierta a los trabajadores.
func (c *Cola) Aviso() <-chan struct{} { return c.aviso }

// Reclamar busca la próxima tarea pendiente y la reclama de forma
// atómica. Si la tarea nació en un proceso anterior, su plan se
// levanta de la base con su diario (R-5): no se ejecuta a ciegas
// — los pasos del diario no se repiten y cada paso restante pasa
// su puerta y su verificación. Solo la tarea sin plan persistido
// (anterior a la R-5) pasa a en_espera, a fallo de Esequiel.
func (c *Cola) Reclamar(ctx context.Context) (Trabajo, bool, error) {
	candidatas, err := c.memoria.TareasPorEstado(ctx, memory.TareaPendiente, 20)
	if err != nil {
		return Trabajo{}, false, err
	}
	for _, cand := range candidatas {
		ok, err := c.memoria.ReclamarTarea(ctx, cand.ID)
		if err != nil {
			return Trabajo{}, false, err
		}
		if !ok {
			continue
		}
		c.mu.Lock()
		t, existe := c.planes[cand.ID]
		if existe {
			delete(c.planes, cand.ID)
		}
		c.mu.Unlock()
		if !existe {
			// Recuperación (R-5): el plan se levanta de la base.
			// Sin plan persistido (tareas anteriores a la R-5) la
			// huérfana va a fallo de Esequiel, como siempre.
			var sobre sobreTrabajo
			if cand.Plan == "" || json.Unmarshal([]byte(cand.Plan), &sobre) != nil {
				hecho, err := c.memoria.CambiarEstadoTarea(ctx, cand.ID,
					memory.TareaReclamada, memory.TareaEnEspera,
					"tarea huérfana sin plan persistido: a fallo de Esequiel")
				if err != nil {
					// Sin aterrizar en en_espera no se anuncia
					// esperando autorización y el error sale
					// (bajas familia 5): la huérfana sigue
					// reclamada y eso se dice, no se traga.
					return Trabajo{}, false, fmt.Errorf("mover la tarea huérfana %d a en_espera: %w", cand.ID, err)
				}
				if !hecho {
					return Trabajo{}, false, fmt.Errorf("mover la tarea huérfana %d a en_espera no se aplicó: ya no estaba reclamada", cand.ID)
				}
				c.avisar(cand.ID, cand.Titulo, EstadoEsperandoAutorizacion)
				continue
			}
			t = Trabajo{Plan: sobre.Plan, Peticion: sobre.Peticion, Ciclo: sobre.Ciclo, Vuelta: sobre.Vuelta, CicloRaiz: sobre.CicloRaiz}
			// La aprobación no sobrevive al proceso que la vio
			// nacer: lo recuperado vuelve sin ella. La vuelta
			// existe (S-06): la puerta acepta la aprobación
			// expresa nueva del registro también para escribir,
			// no solo para lo destructivo.
			t.Peticion.ConAprobacion = false
		}
		t.Plan.ID = cand.ID
		t.PasosHechos = cand.PasosHechos
		c.avisar(cand.ID, t.Plan.Titulo, EstadoEjecutando)
		return t, true, nil
	}
	return Trabajo{}, false, nil
}

// mayorCiclo es el libro mayor de un ciclo abierto (B04-3):
// los pasos ya ejecutados en el ciclo, por su huella, con la
// vuelta que los corrió, y las vueltas ya encoladas, por su
// número, con la tarea que las corre (-1: la intención quedó
// anotada y el encolado no llegó — al recuperarse, se encola
// entonces). Vive en la tabla de estados, junto al parte
// vigente y al estado de la red: un registro por ciclo, con
// clave «ciclo-<raíz>».
type mayorCiclo struct {
	Pasos   map[string]int `json:"pasos"`
	Vueltas map[int]int64  `json:"vueltas"`
}

func claveMayor(raiz int64) string { return fmt.Sprintf("ciclo-%d", raiz) }

// MayorDelCiclo lee el mayor de un ciclo; un ciclo que aún
// no tiene mayor nace con uno vacío.
func (c *Cola) MayorDelCiclo(ctx context.Context, raiz int64) (mayorCiclo, error) {
	m := mayorCiclo{Pasos: map[string]int{}, Vueltas: map[int]int64{}}
	texto, err := c.memoria.Estado(ctx, claveMayor(raiz))
	if err != nil || texto == "" {
		return m, err
	}
	if err := json.Unmarshal([]byte(texto), &m); err != nil {
		return mayorCiclo{}, fmt.Errorf("mayor del ciclo %d ilegible: %w", raiz, err)
	}
	if m.Pasos == nil {
		m.Pasos = map[string]int{}
	}
	if m.Vueltas == nil {
		m.Vueltas = map[int]int64{}
	}
	return m, nil
}

// AnotarMayorDelCiclo persiste el mayor de un ciclo.
func (c *Cola) AnotarMayorDelCiclo(ctx context.Context, raiz int64, m mayorCiclo) error {
	datos, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return c.memoria.FijarEstado(ctx, claveMayor(raiz), string(datos))
}

// Los dos fallos con nombre de la reanudación (N): la
// ruta de la API los traduce a 404 y 409.
var (
	ErrTareaNoExiste   = errors.New("la tarea no existe")
	ErrTareaNoEnEspera = errors.New("la tarea no está en espera")
)

// Reanudar devuelve una tarea en espera a la cola (N). Una
// tarea que la puerta detuvo quedaba en en_espera para
// siempre: la cola solo reclama pendientes, y ni siquiera
// la aprobación concedida después la movía. La reanuda
// Esequiel, por la API, cuando la aprobación ya existe —
// la tarea vuelve a pendiente y el trabajador la reclama
// y la pasa otra vez por la puerta, como cualquier otra.
func (c *Cola) Reanudar(ctx context.Context, id int64) error {
	t, err := c.memoria.ObtenerTarea(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTareaNoExiste
	}
	if err != nil {
		return err
	}
	if t.Estado != memory.TareaEnEspera {
		return ErrTareaNoEnEspera
	}
	hecho, err := c.memoria.CambiarEstadoTarea(ctx, id,
		memory.TareaEnEspera, memory.TareaPendiente,
		"reanudada por Esequiel")
	if err != nil {
		return err
	}
	if !hecho {
		return ErrTareaNoEnEspera
	}
	c.avisar(id, t.Titulo, EstadoEnCola)
	select {
	case c.aviso <- struct{}{}:
	default:
	}
	return nil
}

// TrabajoDeLaVigiliaDesde dice si la cola ya guarda una
// tarea nacida de la vigilia de ese nombre — reconocida por
// la marca del sobre, no por el objetivo (bajas familia 9) —,
// creada desde el instante dado. Es la pieza con la que
// una deuda de vigilia cuya confirmación se perdió en un
// corte se reconoce como entregada, sin encolar una
// copia (F).
func (c *Cola) TrabajoDeLaVigiliaDesde(ctx context.Context, nombre string, desde time.Time) (bool, error) {
	// Sin techo sobre las más viejas (alta 20): se mira todo
	// lo creado desde la hora debida, en cualquier estado —
	// la tarea nació, la deuda se entregó.
	tareas, err := c.memoria.TareasCreadasDesde(ctx, desde)
	if err != nil {
		return false, err
	}
	if nombre == "" {
		return false, nil
	}
	for _, t := range tareas {
		var sobre sobreConVigilia
		if json.Unmarshal([]byte(t.Plan), &sobre) == nil && sobre.Vigilia == nombre {
			return true, nil
		}
	}
	return false, nil
}

// vueltaYaEncolada busca en la cola la tarea de una vuelta del
// ciclo (alta 19): el mayor puede guardar solo la intención
// (-1) si el corte llegó entre encolar la vuelta y anotar su
// id; la tarea misma, con su raíz y su número en el sobre, es
// la prueba de que ya nació.
func (c *Cola) vueltaYaEncolada(ctx context.Context, raiz int64, vuelta int) (int64, bool, error) {
	raizTarea, err := c.memoria.ObtenerTarea(ctx, raiz)
	if err != nil {
		return 0, false, err
	}
	desde, err := time.Parse(time.RFC3339, raizTarea.Creada)
	if err != nil {
		desde = time.Time{}
	}
	tareas, err := c.memoria.TareasCreadasDesde(ctx, desde)
	if err != nil {
		return 0, false, err
	}
	for _, t := range tareas {
		var sobre sobreTrabajo
		if json.Unmarshal([]byte(t.Plan), &sobre) == nil &&
			sobre.Ciclo && sobre.CicloRaiz == raiz && sobre.Vuelta == vuelta {
			return t.ID, true, nil
		}
	}
	return 0, false, nil
}

// Recuperar devuelve a la cola las tareas que un proceso
// muerto dejó reclamadas (R-5): se llama al arrancar el
// trabajador, antes de atender.
func (c *Cola) Recuperar(ctx context.Context) (int64, error) {
	return c.memoria.RecuperarReclamadas(ctx)
}

// AnotarPaso escribe en el diario de la tarea cuántos pasos ya
// terminaron (R-5).
func (c *Cola) AnotarPaso(ctx context.Context, id int64, hechos int) error {
	return c.memoria.RegistrarPasoTarea(ctx, id, hechos)
}

// El diario por paso (S-05 completo): la cola lo ata a la
// tarea en curso y el ejecutor lo consume por su interfaz.

// PasosRegistrados levanta los pasos que el diario guarda de
// la tarea.
func (c *Cola) PasosRegistrados(ctx context.Context, id int64) (map[int]memory.PasoRegistrado, error) {
	return c.memoria.PasosDeTarea(ctx, id)
}

// AnotarInicioPaso registra el inicio de un paso antes de que
// toque el mundo.
func (c *Cola) AnotarInicioPaso(ctx context.Context, id int64, indice int, huella string, previo string) error {
	return c.memoria.IniciarPasoTarea(ctx, id, indice, huella, previo)
}

// AnotarCierrePaso registra el cierre verificado de un paso.
func (c *Cola) AnotarCierrePaso(ctx context.Context, id int64, indice int, verificado bool) error {
	return c.memoria.CerrarPasoTarea(ctx, id, indice, verificado)
}

// PlanDesdeTitulo resuelve los planes cerrados conocidos por su
// título (lo cerrado va a regla, no al modelo).
func PlanDesdeTitulo(titulo string) (planner.TareaPlan, bool) {
	if titulo == "Revisión de la casa" {
		return planner.PlanRevisionCasa(), true
	}
	return planner.TareaPlan{}, false
}

// ErrTareaNoDudosa: resolver exige una tarea no
// verificable; otra cosa es otro camino.
var ErrTareaNoDudosa = errors.New("la tarea no está en duda: no es no-verificable")

// AvisarPregunta lleva la duda de una tarea a Esequiel
// (Z) si el avisador sabe preguntar: qué paso, qué se
// esperaba, qué se vio — y que la tarea espera su fallo
// sin repetir nada.
func (c *Cola) AvisarPregunta(ctx context.Context, id int64, detalle string) {
	// La lectura va con la misma llave que FijarAvisador
	// (familia 8): sin ella corría contra la fijación.
	c.muAvisador.RLock()
	avisador := c.avisador
	c.muAvisador.RUnlock()
	if p, ok := avisador.(AvisadorPreguntas); ok {
		p.AvisarPregunta(id, c.tituloDe(ctx, id), detalle)
	}
}

// Resolver recoge el fallo de Esequiel sobre una tarea
// no verificable (Z). Si confirma: el paso en duda queda
// saldado por su palabra y la tarea vuelve a pendiente
// para continuar por donde iba — el paso saldado no se
// repite jamás. Si el plan ya no tenía pasos en duda
// (la duda era el objetivo entero), su palabra la cierra
// como verificada. Si no confirma: la tarea se queda
// aparcada, con su negativa anotada. Nada se re-ejecuta
// por esta vía: resolver no es reanudar a ciegas.
func (c *Cola) Resolver(ctx context.Context, id int64, confirmado bool) error {
	t, err := c.memoria.ObtenerTarea(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTareaNoExiste
	}
	if err != nil {
		return err
	}
	if t.Estado != memory.TareaNoVerificable {
		return ErrTareaNoDudosa
	}
	if !confirmado {
		_, err := c.memoria.CambiarEstadoTarea(ctx, id,
			memory.TareaNoVerificable, memory.TareaNoVerificable,
			"Esequiel no confirmó el efecto: la tarea queda aparcada")
		return err
	}
	pasos, err := c.memoria.PasosDeTarea(ctx, id)
	if err != nil {
		return err
	}
	dudoso := -1
	for indice, reg := range pasos {
		if reg.Estado == memory.PasoIniciado && indice > dudoso {
			dudoso = indice
		}
	}
	if dudoso < 0 && pasosSinCorrer(t.Plan, pasos) > 0 {
		// Sin paso en duda pero con pasos del plan sin
		// correr: confirmar la duda no los ejecuta ni los
		// verifica — la tarea vuelve a pendiente y
		// continúa (medias repasada 2026-12-15).
		hecho, err := c.memoria.CambiarEstadoTarea(ctx, id,
			memory.TareaNoVerificable, memory.TareaPendiente,
			"Esequiel confirmó la duda: la tarea continúa con los pasos que faltan")
		if err != nil {
			return err
		}
		if !hecho {
			return ErrTareaNoDudosa
		}
		c.avisar(id, t.Titulo, EstadoEnCola)
		select {
		case c.aviso <- struct{}{}:
		default:
		}
		return nil
	}
	if dudoso < 0 {
		// Sin paso en duda y sin pasos por correr: la duda
		// era el objetivo; su palabra es el veredicto y la
		// tarea se cierra.
		hecho, err := c.memoria.CambiarEstadoTarea(ctx, id,
			memory.TareaNoVerificable, memory.TareaVerificada,
			"dada por verificada por Esequiel: su palabra cierra la duda")
		if err != nil {
			return err
		}
		if !hecho {
			return ErrTareaNoDudosa
		}
		c.avisar(id, t.Titulo, EstadoCumplido)
		return nil
	}
	if err := c.memoria.SaldarPasoTarea(ctx, id, dudoso); err != nil {
		return err
	}
	hecho, err := c.memoria.CambiarEstadoTarea(ctx, id,
		memory.TareaNoVerificable, memory.TareaPendiente,
		"el paso en duda quedó saldado por Esequiel: la tarea continúa sin repetirlo")
	if err != nil {
		return err
	}
	if !hecho {
		return ErrTareaNoDudosa
	}
	c.avisar(id, t.Titulo, EstadoEnCola)
	select {
	case c.aviso <- struct{}{}:
	default:
	}
	return nil
}

// pasosSinCorrer cuenta los pasos del plan persistido que
// no constan hechos ni saldados en el diario. Plan ilegible
// o ausente: se devuelve -1 y el llamador no cierra por
// esta vía... salvo que no haya plan que contar: sin pasos
// declarados no hay nada sin correr (la duda del objetivo
// entero, Z).
func pasosSinCorrer(planJSON string, registrados map[int]memory.PasoRegistrado) int {
	if planJSON == "" {
		return 0
	}
	var envoltorio struct {
		Plan planner.TareaPlan `json:"plan"`
	}
	if err := json.Unmarshal([]byte(planJSON), &envoltorio); err != nil {
		// Formato sin envoltorio: el plan a secas.
		if err := json.Unmarshal([]byte(planJSON), &envoltorio.Plan); err != nil {
			return 1
		}
	}
	sin := 0
	for i := range envoltorio.Plan.Pasos {
		reg, ok := registrados[i]
		if !ok || (reg.Estado != memory.PasoHecho && reg.Estado != memory.PasoSaldado) {
			sin++
		}
	}
	return sin
}
