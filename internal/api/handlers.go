// Los manejadores de cada ruta.
package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"igor/internal/behavior"
	"igor/internal/communication"
	"igor/internal/core"
	"igor/internal/jobs"
	"igor/internal/memory"
	"igor/internal/security"
	"igor/internal/tools/remote"
)

// accionIngresos nombra, ante el registro de aprobaciones,
// la orden de ejecutar el ingreso de fotos: una acción de la
// casa que no es una herramienta del registro (S-03).
const accionIngresos = "ingresos"

// claveEjecutarIngreso es la clave de acción de esa orden.
const claveEjecutarIngreso = "ejecutar"

// manejarSalud dice si Igor vive, qué cerebro responde y
// qué servicios vigila: el paso 0 de la batería R-9 pide que
// /salud los nombre, y Salud() ya los recoge — el handler
// solo tenía que contarlos.
func (s *Servidor) manejarSalud(w http.ResponseWriter, r *http.Request) {
	salud := s.igor.Salud(r.Context())
	escribirJSON(w, http.StatusOK, map[string]any{
		"vivo":      true,
		"memoria":   salud.MemoriaOK,
		"cerebro":   salud.Cerebro,
		"primitivo": salud.Primitivo,
		"servicio":  "igor",
		"servicios": salud.Servicios,
	})
}

// topeTrabajosEstado es el techo del conteo de trabajos
// por estado en /estado: un vistazo, no un censo. La
// respuesta declara el tope y qué estados lo rebasaron
// (medias repasada): un 50 sin declarar se leía como total.
const topeTrabajosEstado = 50

// estadosTrabajo son los estados que una tarea puede tener:
// la lista cerrada contra la que se valida ?estado= (familia
// 5: un estado inventado es 400, no una lista vacía con 200).
var estadosTrabajo = []string{
	memory.TareaPendiente, memory.TareaReclamada, memory.TareaEjecutada,
	memory.TareaVerificada, memory.TareaFallida, memory.TareaEnEspera,
	memory.TareaNoVerificable,
}

// limiteDeQuery lee ?limite=: ausente vale 0 (el defecto de
// cada mano manda); presente debe ser un entero positivo —
// limite=abc o limite=-2 no caen al defecto en silencio
// (familia 5).
func limiteDeQuery(r *http.Request) (int, bool) {
	crudo, presente := r.URL.Query()["limite"]
	if !presente || len(crudo) == 0 {
		return 0, true
	}
	limite, err := strconv.Atoi(crudo[0])
	if err != nil || limite <= 0 {
		return 0, false
	}
	return limite, true
}

// manejarEstado cuenta el estado de la casa de un vistazo:
// herramientas, trabajos por estado y aprobaciones vigentes.
func (s *Servidor) manejarEstado(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	conteo := map[string]int{}
	truncado := map[string]bool{}
	// Un conteo que falla se declara por estado (familia 5):
	// antes el estado desaparecía del mapa y el vistazo
	// parecía sano con la memoria caída.
	erroresConteo := map[string]string{}
	for _, estado := range estadosTrabajo {
		// Una fila de más que el tope: si llega, el conteo
		// quedó truncado y se declara; si no, el conteo es
		// el total exacto de ese estado.
		var tareas []memory.Tarea
		var err error
		switch {
		case s.igor.Memoria != nil:
			tareas, err = s.igor.Memoria.TareasPorEstado(ctx, estado, topeTrabajosEstado+1)
		case s.igor.Cola != nil:
			tareas, err = s.igor.Cola.PorEstado(ctx, estado)
		default:
			err = errors.New("ni memoria ni cola conectadas")
		}
		if err != nil {
			erroresConteo[estado] = err.Error()
			continue
		}
		conteo[estado] = min(len(tareas), topeTrabajosEstado)
		truncado[estado] = len(tareas) > topeTrabajosEstado
	}
	// Lista vacía es [], nunca null (familia 5).
	herramientas := []string{}
	if s.igor.Registro != nil {
		for _, h := range s.igor.Registro.Lista() {
			herramientas = append(herramientas, h.Nombre())
		}
	}
	aprobaciones, perdidos, sinPersistir := 0, 0, 0
	if s.igor.Aprobaciones != nil {
		aprobaciones = len(s.igor.Aprobaciones.Pendientes())
	}
	if s.difusor != nil {
		perdidos = s.difusor.Perdidos()
		sinPersistir = s.difusor.SinPersistir()
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"herramientas":          herramientas,
		"trabajos":              conteo,
		"trabajos_tope":         topeTrabajosEstado,
		"trabajos_truncado":     truncado,
		"trabajos_errores":      erroresConteo,
		"aprobaciones":          aprobaciones,
		"eventos_perdidos":      perdidos,
		"eventos_sin_persistir": sinPersistir,
	})
}

// manejarAnimo lee el termómetro RAA (rebanada 5): la
// sumatoria ponderada de los cinco centros, con su
// desglose auditable. Solo se lee; no autoriza ni cambia
// conducta. Autenticado: la conducta de Igor no es pública.
func (s *Servidor) manejarAnimo(w http.ResponseWriter, r *http.Request) {
	animo, err := behavior.CalcularAnimo(behavior.RutaLibro())
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, animo)
}

// manejarConsolidacionRAA lee el manifiesto de consolidación
// RAA (rebanada 6) sin escribir: A/B/C solo desde lo juzgado.
// Autenticado: el dataset de conducta no es público.
func (s *Servidor) manejarConsolidacionRAA(w http.ResponseWriter, r *http.Request) {
	res, err := behavior.Consolidar(behavior.RutaLibro())
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, res.Manifiesto)
}

// manejarExportarRAA escribe A/B/C JSONL + manifiesto de forma
// atómica. Exportar no entrena ni autoriza nada: Gen 3 sigue
// necesitando examen y fallo de Esequiel. Solo Esequiel lo
// ordena (medias repasada): el dataset de conducta sale de
// la casa por su mano, no por la delegación de Muse.
func (s *Servidor) manejarExportarRAA(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel exporta el RAA")
		return
	}
	manifiesto, err := behavior.ExportarConsolidacion(
		behavior.RutaLibro(), behavior.RutaExportacionRAA())
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, manifiesto)
}

// manejarCandidatoRAA emite el dictamen de la puerta Gen 3
// (rebanada 7): material A/B/C contra umbrales, examen
// histórico retenido y motivos. Solo lee; no entrena, no
// instala, no autoriza. Instalar exige fallo de Esequiel.
func (s *Servidor) manejarCandidatoRAA(w http.ResponseWriter, r *http.Request) {
	dictamen, err := behavior.DictaminarCandidatoRAA(behavior.RutaLibro())
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, dictamen)
}

// manejarPeticion es el flujo 1: una petición conversacional.
func (s *Servidor) manejarPeticion(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Texto string `json:"texto"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	resp := s.enrutador.Atender(r.Context(), communication.PeticionEntrante{
		Quien: identidadDe(r), Canal: "api", Texto: entrada.Texto,
	})
	if resp.Error != "" {
		escribirError(w, http.StatusBadGateway, resp.Error)
		return
	}
	escribirJSON(w, http.StatusOK, resp)
}

// manejarTrabajos lista los trabajos en un estado (defecto: todos
// los recientes por estado conocido).
func (s *Servidor) manejarTrabajos(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")
	if estado == "" {
		estado = memory.TareaPendiente
	}
	conocido := false
	for _, e := range estadosTrabajo {
		if e == estado {
			conocido = true
			break
		}
	}
	if !conocido {
		escribirError(w, http.StatusBadRequest, "estado de tarea desconocido: "+estado)
		return
	}
	tareas, err := s.igor.Cola.PorEstado(r.Context(), estado)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tareas == nil {
		tareas = []memory.Tarea{}
	}
	escribirJSON(w, http.StatusOK, tareas)
}

// manejarCrearTrabajo encola un trabajo: un plan cerrado por su
// título, o un objetivo abierto que el planificador divide.
func (s *Servidor) manejarCrearTrabajo(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Titulo   string `json:"titulo"`
		Objetivo string `json:"objetivo"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	ctx := r.Context()
	plan, cerrado := jobs.PlanDesdeTitulo(entrada.Titulo)
	if !cerrado {
		if entrada.Objetivo == "" {
			escribirError(w, http.StatusBadRequest, "hace falta un título de plan cerrado o un objetivo")
			return
		}
		var err error
		plan, err = s.igor.Planificador.Planificar(ctx, entrada.Objetivo)
		if err != nil {
			escribirError(w, http.StatusBadGateway, "planificar: "+err.Error())
			return
		}
	}
	// La aprobación de la petición nace aquí, dentro del
	// proceso, desde la identidad demostrada por la llave
	// (S-06): si quien crea el trabajo es Esequiel, su petición
	// nace aprobada; la de Muse nace sin ella y sus escrituras
	// pasan por la aprobación expresa del registro. El cliente
	// no declara la aprobación en el cuerpo: jamás llega por
	// la red (R-1).
	// Los trabajos de plan abierto nacen dentro del ciclo
	// (B-04): su informe volverá al planificador hasta que
	// declare el objetivo cumplido o se alcance el tope de
	// vueltas. Los planes cerrados corren de un tiro.
	id, err := s.igor.Cola.EncolarTrabajo(ctx, jobs.Trabajo{
		Plan: plan, Ciclo: !cerrado, Vuelta: 1,
		Peticion: core.Peticion{
			Quien: identidadDe(r), Canal: "api",
			Objetivo:      plan.Objetivo,
			ConAprobacion: identidadDe(r) == core.QuienEsequiel,
		},
	})
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{"id": id, "titulo": plan.Titulo, "pasos": len(plan.Pasos)})
}

// manejarReanudarTrabajo devuelve a la cola una tarea en
// espera (N): solo Esequiel reanuda, y la tarea vuelve a
// pasar por la puerta al ejecutarse — reanudar no aprueba
// nada por sí mismo, solo la pone otra vez en el camino.
func (s *Servidor) manejarReanudarTrabajo(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel reanuda tareas en espera")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		escribirError(w, http.StatusBadRequest, "identificador de tarea ilegible")
		return
	}
	switch err := s.igor.Cola.Reanudar(r.Context(), id); {
	case err == nil:
		escribirJSON(w, http.StatusOK, map[string]any{"id": id, "estado": "pendiente"})
	case errors.Is(err, jobs.ErrTareaNoExiste):
		escribirError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, jobs.ErrTareaNoEnEspera):
		escribirError(w, http.StatusConflict, err.Error())
	default:
		escribirError(w, http.StatusInternalServerError, err.Error())
	}
}

// manejarAprobaciones lista las aprobaciones expresas vigentes.
func (s *Servidor) manejarAprobaciones(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, s.igor.Aprobaciones.Pendientes())
}

// manejarConceder registra una aprobación expresa. Solo Esequiel
// concede: una petición con identidad de Muse no puede abrir
// la puerta destructiva.
func (s *Servidor) manejarConceder(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel concede aprobaciones expresas")
		return
	}
	var entrada struct {
		Herramienta  string         `json:"herramienta"`
		ClaveAccion  string         `json:"clave_accion"`
		Argumentos   map[string]any `json:"argumentos"`
		Descripcion  string         `json:"descripcion"`
		Destinatario string         `json:"destinatario"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	if entrada.Destinatario == "" {
		entrada.Destinatario = core.QuienEsequiel
	}
	if entrada.Destinatario != core.QuienEsequiel && entrada.Destinatario != core.QuienMuse {
		escribirError(w, http.StatusBadRequest, "destinatario desconocido: "+entrada.Destinatario)
		return
	}
	// La aprobación expresa nombra una herramienta del
	// registro o una acción de la casa sin herramienta propia:
	// «ingresos», la orden de lanzar la mano de fotos (S-03).
	if _, ok := s.igor.Registro.Obtener(entrada.Herramienta); !ok && entrada.Herramienta != accionIngresos {
		escribirError(w, http.StatusBadRequest, "herramienta desconocida: "+entrada.Herramienta)
		return
	}
	// La aprobación ata la acción exacta: herramienta,
	// etiqueta y argumentos (repasada 2026-12-15). La
	// orden de ingresos no es herramienta y conserva su clave.
	clave := entrada.ClaveAccion
	if entrada.Herramienta != accionIngresos {
		clave = security.ClaveAccionCanonica(entrada.Herramienta, entrada.ClaveAccion, entrada.Argumentos)
	}
	sol := s.igor.Aprobaciones.ConcederPara(entrada.Herramienta, clave, entrada.Descripcion, entrada.Destinatario)
	s.igor.Log.Evento("aprobacion", fmt.Sprintf("concedida para %s (%s)", entrada.Herramienta, sol.ID))
	escribirJSON(w, http.StatusCreated, sol)
}

// manejarDataset dice cuántos ejemplos buenos lleva el
// dataset: la leña juntada para el adaptador del futuro.
func (s *Servidor) manejarDataset(w http.ResponseWriter, r *http.Request) {
	total := 0
	if s.igor.Dataset != nil {
		total = s.igor.Dataset.Total()
	}
	escribirJSON(w, http.StatusOK, map[string]any{"total": total})
}

// manejarMarcarDataset guarda el último intercambio de la
// conversación de Esequiel como ejemplo bueno. Solo
// Esequiel marca: el criterio de «buena» es suyo, y sin su
// marca el dataset aprendería también de las malas.
func (s *Servidor) manejarMarcarDataset(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel marca ejemplos para el dataset")
		return
	}
	if s.igor.Dataset == nil {
		escribirError(w, http.StatusInternalServerError, "el dataset no está conectado")
		return
	}
	_, agregado, err := s.igor.Coordinador.MarcarParaDataset(r.Context(), "api", identidadDe(r))
	if err != nil {
		// Sin conversación o sin intercambio que marcar es
		// «no hay qué marcar» (404); cualquier otro fallo —
		// la base, el dataset — es interno y se declara
		// como tal (familia 5: antes todo salía 404).
		if strings.Contains(err.Error(), "no hay conversación") ||
			strings.Contains(err.Error(), "no tiene un intercambio completo") {
			escribirError(w, http.StatusNotFound, err.Error())
		} else {
			escribirError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	if !agregado {
		escribirError(w, http.StatusConflict, "ese intercambio ya está en el dataset")
		return
	}
	s.igor.Log.Evento("dataset", fmt.Sprintf("ejemplo marcado; total %d", s.igor.Dataset.Total()))
	escribirJSON(w, http.StatusCreated, map[string]any{"agregado": true, "total": s.igor.Dataset.Total()})
}

// manejarAgregarDataset guarda un ejemplo dictado por
// Esequiel: la petición y la respuesta BUENA tal como él la
// dicta (una corrección suya, no lo que Igor contestó). Solo
// Esequiel agrega, por la misma ley que el marcar.
func (s *Servidor) manejarAgregarDataset(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel agrega ejemplos al dataset")
		return
	}
	if s.igor.Dataset == nil {
		escribirError(w, http.StatusInternalServerError, "el dataset no está conectado")
		return
	}
	var entrada struct {
		Peticion  string `json:"peticion"`
		Contexto  string `json:"contexto"`
		Respuesta string `json:"respuesta"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	if entrada.Peticion == "" || entrada.Respuesta == "" {
		escribirError(w, http.StatusBadRequest, "un ejemplo necesita petición y respuesta")
		return
	}
	e := memory.Ejemplo{
		Quien: identidadDe(r), Canal: "api", Origen: "correccion",
		Sistema: s.igor.Coordinador.Identidad(), Peticion: entrada.Peticion,
		Contexto: entrada.Contexto, Respuesta: entrada.Respuesta,
	}
	agregado, err := s.igor.Dataset.Agregar(e)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !agregado {
		escribirError(w, http.StatusConflict, "ese ejemplo ya está en el dataset")
		return
	}
	s.igor.Log.Evento("dataset", fmt.Sprintf("ejemplo dictado; total %d", s.igor.Dataset.Total()))
	escribirJSON(w, http.StatusCreated, map[string]any{"agregado": true, "total": s.igor.Dataset.Total()})
}

// manejarBuscar consulta el índice de la memoria.
func (s *Servidor) manejarBuscar(w http.ResponseWriter, r *http.Request) {
	if s.igor.Memoria == nil {
		escribirError(w, http.StatusInternalServerError, "la memoria no está conectada")
		return
	}
	q := r.URL.Query().Get("q")
	limite, ok := limiteDeQuery(r)
	if !ok {
		escribirError(w, http.StatusBadRequest, "limite debe ser un entero positivo")
		return
	}
	hallazgos, err := s.igor.Memoria.Buscar(r.Context(), q, limite)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, hallazgos)
}

// manejarProcesarInstantaneas recoge las instantáneas del brazo
// y corre el ciclo sobre ellas.
func (s *Servidor) manejarProcesarInstantaneas(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarPendientes(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesadas": n})
}

// manejarProcesarInventarios recoge los inventarios de fotos
// del brazo y presenta su informe: memoria y difusor.
func (s *Servidor) manejarProcesarInventarios(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarInventarios(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// manejarProcesarIngresos recoge los ingresos de fotos del
// brazo y presenta su cuenta: memoria y difusor.
func (s *Servidor) manejarProcesarIngresos(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarIngresos(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// manejarProcesarActualizaciones refresca los índices
// de apt en la Legion y cuenta — solo contar, nunca
// upgrade — y fija el parte vigente.
func (s *Servidor) manejarProcesarActualizaciones(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarActualizaciones(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// manejarProcesarCensos recoge los censos de red del brazo
// y presenta su informe: memoria y difusor.
func (s *Servidor) manejarProcesarCensos(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarCensos(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// manejarEjecutarIngreso recibe la orden de Esequiel: Igor
// manda al brazo lanzar la mano en la Legion y vigila el
// ciclo. La ruta pasa por la misma ley que todo lo que hace
// efectos (S-03): solo la identidad de Esequiel ordena, y
// solo con su aprobación expresa vigente para esta acción
// (POST /aprobaciones, herramienta «ingresos», clave
// «ejecutar»). La aprobación se consume ANTES de ejecutar y
// su bool manda (medias repasada): si no consumió, no se
// ejecuta — antes se ejecutaba primero y el bool se
// ignoraba, con la aprobación libre durante la corrida
// para que otro la gastara. Si la corrida no arranca, la
// aprobación se restaura (R-2): una orden que no lanza nada
// no la quema. La respuesta es el acuse; la cuenta y la
// comprobación llegan por el difusor al cerrar el ciclo.
func (s *Servidor) manejarEjecutarIngreso(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel ordena el ingreso de fotos")
		return
	}
	if !s.igor.Aprobaciones.Consumir(accionIngresos, claveEjecutarIngreso, core.QuienEsequiel) {
		escribirError(w, http.StatusForbidden, "falta la aprobación expresa de Esequiel para ejecutar el ingreso (POST /aprobaciones: ingresos/ejecutar)")
		return
	}
	err := s.igor.Coordinador.EjecutarIngreso(r.Context())
	if err != nil {
		s.igor.Aprobaciones.ConcederPara(accionIngresos, claveEjecutarIngreso,
			"restaurada: el lanzamiento del ingreso no arrancó", core.QuienEsequiel)
		if errors.Is(err, core.ErrCorridaEnCurso) {
			escribirError(w, http.StatusConflict, err.Error())
			return
		}
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusAccepted, map[string]any{"estado": "lanzada"})
}

// manejarCancelarIngreso es el freno de la corrida de fotos
// (C-03): solo Esequiel lo pisa, y no pide aprobación expresa
// — un freno no espera permiso —. La vigilia confirma la
// parada por el difusor al salir del ciclo.
func (s *Servidor) manejarCancelarIngreso(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel cancela el ingreso de fotos")
		return
	}
	if !s.igor.Coordinador.CancelarIngreso() {
		escribirError(w, http.StatusConflict, "no hay corrida de ingreso en curso")
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"estado": "cancelando"})
}

// manejarAuditoria recorre la cadena del diario de
// operaciones (X) y dice si está intacta: cuántos
// asientos la forman y, si se rompió, en qué fila.
func (s *Servidor) manejarAuditoria(w http.ResponseWriter, r *http.Request) {
	if s.igor.Memoria == nil {
		escribirError(w, http.StatusInternalServerError, "la memoria no está conectada")
		return
	}
	v, err := s.igor.Memoria.VerificarDiario(r.Context())
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, v)
}

// manejarResolverTrabajo recoge el fallo de Esequiel
// sobre una tarea no verificable (Z): solo él resuelve,
// y su respuesta es un acto expreso — confirmado o no —
// nunca una frase interpretada.
func (s *Servidor) manejarResolverTrabajo(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel resuelve las dudas de una tarea")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		escribirError(w, http.StatusBadRequest, "identificador de tarea ilegible")
		return
	}
	// El fallo de Esequiel es expreso (familia 5): sin el
	// campo confirmado no hay fallo que recoger — un {}
	// no es un «no» suyo.
	var entrada struct {
		Confirmado *bool `json:"confirmado"`
	}
	if err := decodificar(r, &entrada); err != nil || entrada.Confirmado == nil {
		escribirError(w, http.StatusBadRequest, "hace falta el fallo expreso: confirmado true o false")
		return
	}
	switch err := s.igor.Cola.Resolver(r.Context(), id, *entrada.Confirmado); {
	case err == nil:
		escribirJSON(w, http.StatusOK, map[string]any{"id": id, "confirmado": *entrada.Confirmado})
	case errors.Is(err, jobs.ErrTareaNoExiste):
		escribirError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, jobs.ErrTareaNoDudosa):
		escribirError(w, http.StatusConflict, err.Error())
	default:
		escribirError(w, http.StatusInternalServerError, err.Error())
	}
}

// manejarProcesarMultimedia recoge los inventarios del
// multimedia de Jellyfin del brazo y presenta su
// cuenta: memoria y difusor.
func (s *Servidor) manejarProcesarMultimedia(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarMultimedia(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// manejarProcesarCorreo cuenta los buzones por el brazo
// y fija el parte vigente del correo: memoria y difusor.
func (s *Servidor) manejarProcesarCorreo(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarCorreo(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// manejarProcesarCenso fija el parte vigente de la red
// desde el censo más nuevo que el brazo haya traído
// (cirugía del reloj del 2026-12-05).
func (s *Servidor) manejarProcesarCenso(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarCenso(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// manejarProcesarConsumo fija el parte vigente del
// consumo de la corriente desde el CSV que el brazo
// trae de la Legion (cirugía del reloj del 2026-12-05).
func (s *Servidor) manejarProcesarConsumo(w http.ResponseWriter, r *http.Request) {
	n, err := s.igor.Coordinador.ProcesarConsumo(r.Context())
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"procesados": n})
}

// Manos completas del correo (fallo 2026-12-14): listar,
// leer y parte diario son lectura; marcar y archivar
// exigen el fallo por lote citado en «autorizacion».
// Sin borrar, sin enviar, sin desuscribir.

// identidadCorreoAPI niega con 403 a quien no sea Esequiel
// o Muse con delegación, antes de tocar el brazo.
func identidadCorreoAPI(w http.ResponseWriter, r *http.Request) (string, bool) {
	quien := identidadDe(r)
	if quien != core.QuienEsequiel && quien != core.QuienMuse {
		escribirError(w, http.StatusForbidden, "el correo exige identidad de Esequiel o de Muse con delegación registrada")
		return "", false
	}
	return quien, true
}

func (s *Servidor) manejarListarCorreo(w http.ResponseWriter, r *http.Request) {
	quien, ok := identidadCorreoAPI(w, r)
	if !ok {
		return
	}
	limite, ok := limiteDeQuery(r)
	if !ok {
		escribirError(w, http.StatusBadRequest, "limite debe ser un entero positivo")
		return
	}
	lista, err := s.igor.Coordinador.ListarCorreoManos(r.Context(), r.URL.Query().Get("buzon"), limite, quien)
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"correos": lista})
}

func (s *Servidor) manejarLeerCorreo(w http.ResponseWriter, r *http.Request) {
	quien, ok := identidadCorreoAPI(w, r)
	if !ok {
		return
	}
	uid, err := strconv.Atoi(r.URL.Query().Get("uid"))
	if err != nil || uid <= 0 {
		escribirError(w, http.StatusBadRequest, "uid numérico positivo obligatorio")
		return
	}
	leido, err := s.igor.Coordinador.LeerCorreoManos(r.Context(), r.URL.Query().Get("buzon"), uid, quien)
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, leido)
}

func (s *Servidor) manejarParteDiarioCorreo(w http.ResponseWriter, r *http.Request) {
	quien, ok := identidadCorreoAPI(w, r)
	if !ok {
		return
	}
	parte, err := s.igor.Coordinador.ParteDiarioCorreo(r.Context(), r.URL.Query().Get("buzon"), quien)
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"parte": parte})
}

type ordenCorreo struct {
	Buzon        string `json:"buzon"`
	UIDs         []int  `json:"uids"`
	Autorizacion string `json:"autorizacion"`
}

func leerOrdenCorreo(w http.ResponseWriter, r *http.Request) (ordenCorreo, bool) {
	var orden ordenCorreo
	if err := decodificar(r, &orden); err != nil {
		escribirError(w, http.StatusBadRequest, "orden JSON inválida: "+err.Error())
		return orden, false
	}
	return orden, true
}

// manejarCorreoVerbo es la única vía HTTP de escritura
// del correo: misma orden, mismo error; solo cambian la
// mano llamada y la clave de respuesta.
func (s *Servidor) manejarCorreoVerbo(w http.ResponseWriter, r *http.Request, clave string,
	mano func(context.Context, string, []int, string, string) ([]remote.CorreoResumen, error)) {
	if _, ok := identidadCorreoAPI(w, r); !ok {
		return
	}
	orden, ok := leerOrdenCorreo(w, r)
	if !ok {
		return
	}
	lista, err := mano(r.Context(), orden.Buzon, orden.UIDs, identidadDe(r), orden.Autorizacion)
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{clave: lista})
}

func (s *Servidor) manejarMarcarCorreo(w http.ResponseWriter, r *http.Request) {
	s.manejarCorreoVerbo(w, r, "marcados", s.igor.Coordinador.MarcarLeidoManos)
}

func (s *Servidor) manejarArchivarCorreo(w http.ResponseWriter, r *http.Request) {
	s.manejarCorreoVerbo(w, r, "archivados", s.igor.Coordinador.ArchivarManos)
}
