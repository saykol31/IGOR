package planner

import (
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/tools"
	"strconv"
)

// El supervisor: la fase EVALUAR del ciclo de operación
// verificada, como pasada completa sobre el plan antes del
// primer efecto (O). Hasta aquí la puerta se consultaba
// paso a paso, en el momento de ejecutar cada uno: un plan
// cuyo tercer paso iba a ser denegado ejecutaba los dos
// primeros, y con efectos eso es un efecto a medias. El
// supervisor comprueba de cada paso — herramienta conocida,
// clave real, argumentos contra su esquema, la puerta en
// seco y, si el paso escribe o destruye, su verificación
// completa y exigible — y el plan solo arranca si el plan
// entero pasa. Consulta a la puerta (Consultar), no la
// clona: la ley sigue viviendo en un solo sitio, y la
// ejecución volverá a autorizar cada paso, consumiendo lo
// que haya que consumir.
//
// Los pasos que el diario ya trae juzgados no se
// reevalúan: el hecho no se repite ni se vuelve a autorizar
// (su aprobación se consumió al ejecutarlo), y el iniciado
// lo decide su reconciliación, no una autorización nueva.
func (e *Ejecutor) EvaluarPlan(pet contrato.Peticion, plan TareaPlan, previos map[int]memory.PasoRegistrado) (Informe, bool) {
	inf := Informe{Tarea: plan.Titulo}
	efectos := map[string]int{}
	necesidades := map[string]int{}
	observado := false
	for i, paso := range plan.Pasos {
		if reg, existe := previos[i]; existe {
			// Huella distinta: el bucle principal se detiene
			// con su propio mensaje; hecho o iniciado: su
			// suerte ya está echada en el diario. Pero lo
			// ya hecho SÍ cuenta para el resto del plan
			// (medias repasada 2026-12-15): la lectura hecha
			// es la observación, y el efecto hecho entra en
			// el mapa de duplicados.
			if reg.Estado == memory.PasoHecho || reg.Estado == memory.PasoSaldado {
				if h, ok := e.registro.Obtener(paso.Herramienta); ok {
					if h.Permiso() == tools.PermisoLectura {
						observado = true
					} else {
						efectos[HuellaPaso(paso)] = i
					}
				}
			}
			continue
		}
		h, ok := e.registro.Obtener(paso.Herramienta)
		if !ok {
			return e.falloEvaluacion(inf, i, "",
				"evaluación previa: la herramienta «"+paso.Herramienta+"» no está en el registro"), true
		}
		clave, claveErr := claveReal(paso)
		if claveErr != "" {
			return e.falloEvaluacion(inf, i, "", "evaluación previa: "+claveErr), true
		}
		if err := e.registro.Validar(paso.Herramienta, paso.Argumentos); err != nil {
			return e.falloEvaluacion(inf, i, "",
				"evaluación previa: el paso "+strconv.Itoa(i+1)+" no pasa la validación: "+err.Error()), true
		}
		if v := e.puerta.ConsultarConArgumentos(pet, h, clave, paso.Argumentos); !v.Permitido {
			return e.falloEvaluacion(inf, i, DetencionPuerta,
				"evaluación previa, paso "+strconv.Itoa(i+1)+": "+v.Motivo), true
		}
		// Contar aprobaciones (repasada 2026-12-15): la misma
		// aprobación no aprueba en seco dos pasos; si el plan
		// necesita más de las que hay, se detiene aquí, antes
		// del primer efecto, no a medias.
		requiere := h.Permiso() == tools.PermisoDestructivo ||
			(h.Permiso() == tools.PermisoEscritura && !pet.PuedeEjecutar())
		if requiere {
			llave := paso.Herramienta + "\x00" + clave + "\x00" + pet.Quien
			necesidades[llave]++
			if disponibles := e.puerta.AprobacionesDisponibles(paso.Herramienta, clave, pet.Quien); necesidades[llave] > disponibles {
				return e.falloEvaluacion(inf, i, DetencionPuerta,
					"evaluación previa, paso "+strconv.Itoa(i+1)+": el plan necesita "+strconv.Itoa(necesidades[llave])+" aprobaciones para esta acción y hay "+strconv.Itoa(disponibles)), true
			}
		}
		if h.Permiso() == tools.PermisoLectura {
			observado = true
			continue
		}
		// OBSERVAR (Q): ningún efecto sin una lectura previa
		// en el mismo plan. El plan toca solo después de
		// mirar el mundo que va a tocar; la observación de
		// otro día u otra vuelta no vale como fase.
		if !observado {
			return e.falloEvaluacion(inf, i, DetencionVerificacion,
				"evaluación previa: el paso "+strconv.Itoa(i+1)+" escribe o destruye y el plan no observa antes de tocar: sin OBSERVAR no hay efectos"), true
		}
		// Un paso con efecto sin su verificación completa no
		// arranca: descubrirlo tras el efecto era llegar
		// tarde por diseño.
		if paso.VerificarCon == "" || paso.VerificarEspera == "" {
			return e.falloEvaluacion(inf, i, DetencionVerificacion,
				"evaluación previa: el paso "+strconv.Itoa(i+1)+" escribe o destruye y no declara su verificación completa: sin comprobación no hay efecto"), true
		}
		verif, vok := e.registro.Obtener(paso.VerificarCon)
		if !vok || verif.Permiso() != tools.PermisoLectura {
			return e.falloEvaluacion(inf, i, DetencionVerificacion,
				"evaluación previa: la verificación del paso "+strconv.Itoa(i+1)+" no es una herramienta de lectura del registro"), true
		}
		if err := e.registro.Validar(paso.VerificarCon, paso.VerificarArgs); err != nil {
			return e.falloEvaluacion(inf, i, DetencionVerificacion,
				"evaluación previa: los argumentos de la verificación del paso "+strconv.Itoa(i+1)+" no validan: "+err.Error()), true
		}
		if v := e.puerta.ConsultarConArgumentos(pet, verif, "", paso.VerificarArgs); !v.Permitido {
			return e.falloEvaluacion(inf, i, DetencionPuerta,
				"evaluación previa: la verificación del paso "+strconv.Itoa(i+1)+" no pasa la puerta: "+v.Motivo), true
		}
		// El mismo efecto dos veces en un plan no es un plan:
		// es un descuido, y se caza antes de tocar el mundo
		// (la misma regla que el mayor impone entre vueltas).
		huella := HuellaPaso(paso)
		if _, repetido := efectos[huella]; repetido {
			return e.falloEvaluacion(inf, i, "",
				"evaluación previa: el paso "+strconv.Itoa(i+1)+" repite un efecto ya presente en este plan"), true
		}
		efectos[huella] = i
	}
	return Informe{}, false
}

// falloEvaluacion compone el informe de una detención en la
// evaluación previa: ningún paso corrió, y el plan espera
// el desenlace de su clase (la puerta, a fallo de Esequiel;
// la verificación imposible, como no verificable; el plan
// defectuoso, como fallo).
func (e *Ejecutor) falloEvaluacion(inf Informe, i int, detencion, motivo string) Informe {
	inf.DetenidoEn = i
	inf.Motivo = motivo
	inf.Detencion = detencion
	return inf
}
