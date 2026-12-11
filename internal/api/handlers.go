// Los manejadores de cada ruta.
package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"igor/internal/communication"
	"igor/internal/core"
	"igor/internal/jobs"
	"igor/internal/memory"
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

// manejarEstado cuenta el estado de la casa de un vistazo:
// herramientas, trabajos por estado y aprobaciones vigentes.
func (s *Servidor) manejarEstado(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	conteo := map[string]int{}
	for _, estado := range []string{memory.TareaPendiente, memory.TareaReclamada, memory.TareaEjecutada, memory.TareaVerificada, memory.TareaFallida, memory.TareaEnEspera, memory.TareaNoVerificable} {
		tareas, err := s.igor.Cola.PorEstado(ctx, estado)
		if err == nil {
			conteo[estado] = len(tareas)
		}
	}
	var herramientas []string
	for _, h := range s.igor.Registro.Lista() {
		herramientas = append(herramientas, h.Nombre())
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"herramientas":          herramientas,
		"trabajos":              conteo,
		"aprobaciones":          len(s.igor.Aprobaciones.Pendientes()),
		"eventos_perdidos":      s.difusor.Perdidos(),
		"eventos_sin_persistir": s.difusor.SinPersistir(),
	})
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
	tareas, err := s.igor.Cola.PorEstado(r.Context(), estado)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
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
	if err != nil {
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
		Herramienta string `json:"herramienta"`
		ClaveAccion string `json:"clave_accion"`
		Descripcion string `json:"descripcion"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	// La aprobación expresa nombra una herramienta del
	// registro o una acción de la casa sin herramienta propia:
	// «ingresos», la orden de lanzar la mano de fotos (S-03).
	if _, ok := s.igor.Registro.Obtener(entrada.Herramienta); !ok && entrada.Herramienta != accionIngresos {
		escribirError(w, http.StatusBadRequest, "herramienta desconocida: "+entrada.Herramienta)
		return
	}
	sol := s.igor.Aprobaciones.Conceder(entrada.Herramienta, entrada.ClaveAccion, entrada.Descripcion)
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
	_, agregado, err := s.igor.Coordinador.MarcarParaDataset(r.Context(), "api", identidadDe(r))
	if err != nil {
		escribirError(w, http.StatusNotFound, err.Error())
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
	q := r.URL.Query().Get("q")
	limite, _ := strconv.Atoi(r.URL.Query().Get("limite"))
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
// «ejecutar»), que se consume únicamente si la corrida
// arranca (R-2): una orden que no lanza nada no quema la
// aprobación. La respuesta es el acuse; la cuenta y la
// comprobación llegan por el difusor al cerrar el ciclo.
func (s *Servidor) manejarEjecutarIngreso(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel ordena el ingreso de fotos")
		return
	}
	if !s.igor.Aprobaciones.Vigente(accionIngresos, claveEjecutarIngreso) {
		escribirError(w, http.StatusForbidden, "falta la aprobación expresa de Esequiel para ejecutar el ingreso (POST /aprobaciones: ingresos/ejecutar)")
		return
	}
	err := s.igor.Coordinador.EjecutarIngreso(r.Context())
	if errors.Is(err, core.ErrCorridaEnCurso) {
		escribirError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		escribirError(w, http.StatusBadGateway, err.Error())
		return
	}
	s.igor.Aprobaciones.Consumir(accionIngresos, claveEjecutarIngreso)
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
	if err != nil {
		escribirError(w, http.StatusBadRequest, "identificador de tarea ilegible")
		return
	}
	var entrada struct {
		Confirmado bool `json:"confirmado"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	switch err := s.igor.Cola.Resolver(r.Context(), id, entrada.Confirmado); {
	case err == nil:
		escribirJSON(w, http.StatusOK, map[string]any{"id": id, "confirmado": entrada.Confirmado})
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
