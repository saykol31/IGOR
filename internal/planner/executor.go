// Ejecuta los pasos permitidos y verifica cada resultado.
package planner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/security"
	"igor/internal/tools"
)

// Registro es lo que el ejecutor necesita de la bitácora.
type Registro interface {
	Evento(tipo, detalle string)
}

// Ejecutor corre planes paso a paso, pasando cada llamada por la
// puerta y verificando el efecto antes de seguir. Si un paso no
// está autorizado o falla, el plan se detiene ahí: ejecutar a
// ciegas lo que no se pudo verificar no es una opción de la casa.
type Ejecutor struct {
	registro *tools.Registro
	puerta   *security.Puerta
	memoria  *memory.Almacen
	bitacora Registro
}

// NuevoEjecutor crea el ejecutor con sus piezas.
func NuevoEjecutor(r *tools.Registro, puerta *security.Puerta, m *memory.Almacen, b Registro) *Ejecutor {
	return &Ejecutor{registro: r, puerta: puerta, memoria: m, bitacora: b}
}

// Ejecutar corre el plan dentro de la petición dada.
func (e *Ejecutor) Ejecutar(ctx context.Context, pet contrato.Peticion, plan TareaPlan) Informe {
	return e.EjecutarConDiario(ctx, pet, plan, nil)
}

// DiarioPasos es el diario por paso de una tarea (S-05
// completo): el registro persistente que hace a cada
// operación idempotente y reconciliable. Registrados levanta
// lo que un proceso anterior dejó anotado; AnotarInicio deja
// constancia ANTES de que el paso toque el mundo, y
// AnotarCierre solo cuando el efecto quedó verificado. Sin
// diario (nil) el plan corre como siempre, sin red de
// recuperación: es el camino de los planes de conversación.
type DiarioPasos interface {
	Registrados(ctx context.Context) (map[int]memory.PasoRegistrado, error)
	AnotarInicio(ctx context.Context, indice int, huella string, previo string) error
	AnotarCierre(ctx context.Context, indice int, verificado bool) error
}

// HuellaPaso es el identificador idempotente de una operación
// (S-05): la huella canónica de la llamada — herramienta,
// clave real (S-02) y argumentos en su forma canónica (el
// JSON de un mapa ordena sus claves), más la verificación
// declarada. Dos llamadas con la misma huella son la misma
// operación; una huella distinta en el mismo índice dice que
// el plan cambió tras el corte.
func HuellaPaso(paso Paso) string {
	clave, _ := claveReal(paso)
	return huellaDe(paso, clave)
}

// RepetidoEnCiclo dice si un paso ya consta ejecutado en el
// mayor de un ciclo (B04-3): solo cuentan los pasos con
// efecto — escribir o destruir —; leer dos veces es
// observar dos veces, no repetir una acción.
func (e *Ejecutor) RepetidoEnCiclo(paso Paso, huellas map[string]int) bool {
	h, ok := e.registro.Obtener(paso.Herramienta)
	if !ok || h.Permiso() == tools.PermisoLectura {
		return false
	}
	_, ya := huellas[HuellaPaso(paso)]
	return ya
}

func huellaDe(paso Paso, clave string) string {
	args, errArgs := json.Marshal(paso.Argumentos)
	vargs, errVargs := json.Marshal(paso.VerificarArgs)
	campos := []string{paso.Herramienta, clave, paso.VerificarCon, paso.VerificarEspera}
	// La forma histórica separa con \x00 y las huellas ya
	// guardadas en el diario son de esa forma: se conserva
	// tal cual mientras ningún campo traiga \x00 y los
	// argumentos codifiquen. Con \x00 dentro de un campo la
	// frontera se vuelve ambigua y dos pasos distintos
	// colisionaban (bajas familia 9); y un error de marshal
	// tragado dejaba los argumentos fuera de la huella.
	// Esos casos van por la forma con longitud, con marca
	// de dominio para no casar nunca con una histórica.
	ambigua := errArgs != nil || errVargs != nil
	for _, campo := range campos {
		if strings.ContainsRune(campo, 0) {
			ambigua = true
		}
	}
	h := sha256.New()
	if !ambigua {
		for _, parte := range campos {
			h.Write([]byte(parte))
			h.Write([]byte{0})
		}
		h.Write(args)
		h.Write([]byte{0})
		h.Write(vargs)
		return hex.EncodeToString(h.Sum(nil))
	}
	partes := append([]string{"huella-paso-v2"}, campos...)
	partes = append(partes, parteArgumentos(args, errArgs, paso.Argumentos),
		parteArgumentos(vargs, errVargs, paso.VerificarArgs))
	for _, parte := range partes {
		h.Write([]byte(strconv.Itoa(len(parte))))
		h.Write([]byte{':'})
		h.Write([]byte(parte))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// parteArgumentos es la parte de los argumentos en la forma
// con longitud: el JSON si codificó; si no, el error y la
// representación del valor, para que dos argumentos
// distintos no codificables no compartan huella.
func parteArgumentos(codificado []byte, err error, valor any) string {
	if err == nil {
		return "json:" + string(codificado)
	}
	return "sin-json:" + err.Error() + ":" + fmt.Sprintf("%#v", valor)
}

// Los tres desenlaces de una verificación: el efecto se
// confirma, el efecto está ausente, o no se puede saber. La
// distinción manda en la reconciliación (S-05): ausente se
// puede ejecutar; incierto detiene el plan.
type resultadoVerificacion int

const (
	verifConfirmada resultadoVerificacion = iota
	verifAusente
	verifIncierta
)

// verificar corre la comprobación declarada de un paso que
// escribe o destruye y dice si el efecto esperado está.
// Verificación (S-01): un paso que escribe o destruye solo
// queda verificado si declara su comprobación Y el efecto
// esperado, y la salida de la comprobación lo contiene: que
// la herramienta de lectura haya corrido no prueba que el
// efecto ocurriera. La comprobación pasa por la puerta como
// cualquier llamada y solo puede ser de LECTURA, comprobado
// aquí y no en un comentario (R-2): una «verificación» que
// escriba o destruya no verifica, ejecuta por la puerta de
// atrás.
func (e *Ejecutor) verificar(ctx context.Context, pet contrato.Peticion, paso Paso) (resultadoVerificacion, string) {
	switch {
	case paso.VerificarCon == "":
		return verifIncierta, "paso sin verificación declarada: el efecto no queda comprobado"
	case paso.VerificarEspera == "":
		return verifIncierta, "la verificación no declara el efecto esperado (verificar_espera): correr la comprobación no prueba el efecto"
	}
	verif, vok := e.registro.Obtener(paso.VerificarCon)
	switch {
	case !vok:
		return verifIncierta, "verificación desconocida: " + paso.VerificarCon
	case verif.Permiso() != tools.PermisoLectura:
		return verifIncierta, "la verificación «" + paso.VerificarCon + "» no es de lectura: no pasa como comprobación"
	}
	if v := e.puerta.AutorizarConArgumentos(pet, verif, "", paso.VerificarArgs); !v.Permitido {
		return verifIncierta, "la verificación no pasó la puerta: " + v.Motivo
	}
	// La verificación corre por el registro (P1): la
	// validación de esquemas vive ahí, y este es el camino
	// real — en directo se la saltaba, como la del paso.
	vres, verr := e.registro.Ejecutar(tools.ConPeticion(ctx, pet), paso.VerificarCon, paso.VerificarArgs)
	if verr != nil {
		return verifIncierta, "la verificación falló: " + verr.Error()
	}
	if valor := valorDeVerificacion(vres); valor != strings.TrimSpace(paso.VerificarEspera) {
		return verifAusente, "la verificación no confirma el efecto: rindió «" + valor + "» y se esperaba «" + paso.VerificarEspera + "»"
	}
	return verifConfirmada, ""
}

// valorDeVerificacion extrae el valor que una verificación
// rinde (P0): el estado declarado en sus datos, si lo trae;
// si no, su texto completo ya recortado. La comparación del
// ejecutor es de igualdad contra ese valor — nunca una
// búsqueda de subcadena: «inactive» contiene «active» como
// letras, no como estado, y dar por verificado un servicio
// detenido era declarar correcto un resultado incorrecto.
func valorDeVerificacion(r tools.Resultado) string {
	if m, ok := r.Datos.(map[string]any); ok {
		if estado, ok := m["estado"].(string); ok {
			return estado
		}
	}
	if s, ok := r.Datos.(string); ok {
		return s
	}
	return strings.TrimSpace(r.Texto)
}

// EjecutarConDiario corre el plan con el diario por paso de
// su tarea (S-05 completo): ningún efecto se repite a ciegas.
// Un paso registrado como hecho no se repite; uno que quedó
// iniciado en un corte se RECONCILIA antes de decidir — su
// verificación dice si el efecto ya ocurrió (se cierra, no se
// repite), si no ocurrió (se ejecuta) o si no se puede saber
// (el plan se detiene, a fallo de Esequiel) —; y cada paso
// nuevo anota su inicio antes de tocar el mundo y su cierre
// solo tras quedar verificado. Si el diario no puede anotar,
// el plan se detiene: un efecto sin registro no es
// recuperable.
func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, diario DiarioPasos) Informe {
	inf := Informe{Tarea: plan.Titulo}
	var previos map[int]memory.PasoRegistrado
	if diario != nil {
		p, err := diario.Registrados(ctx)
		if err != nil {
			inf.Motivo = "el diario de pasos no se pudo leer (" + err.Error() + "): sin diario no se ejecuta a ciegas"
			return inf
		}
		previos = p
	}
	// La fase EVALUAR del ciclo (O): el supervisor pasa el
	// plan entero por la puerta, los esquemas y la
	// verificación exigible antes de que el primer paso
	// toque el mundo. Un plan que va a ser denegado en su
	// tercer paso no ejecuta los dos primeros.
	if len(plan.Pasos) == 0 {
		// Un plan vacío con «final» es la declaración del
		// ciclo al replanificar, no un trabajo ejecutable:
		// marcarlo completo era cerrar por palabra del
		// modelo sin evidencia (medias repasada).
		inf.Motivo = "plan vacío: sin pasos no hay nada verificado que cerrar"
		inf.Detencion = DetencionVerificacion
		return inf
	}
	if infE, detenido := e.EvaluarPlan(pet, plan, previos); detenido {
		return infE
	}
	for i, paso := range plan.Pasos {
		rp := ResultadoPaso{Paso: paso}
		h, ok := e.registro.Obtener(paso.Herramienta)
		if !ok {
			rp.Error = "herramienta desconocida"
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = "la herramienta «" + paso.Herramienta + "» no está en el registro"
			if err := e.anotar(ctx, paso, pet, false, rp.Error); err != nil {
				inf.Motivo += "; además no se pudo registrar la operación: " + err.Error()
			}
			return inf
		}
		// La clave que la puerta juzga sale de la llamada real,
		// no de lo que el paso declara (S-02): si la declarada no
		// casa con los argumentos que se ejecutarían, el paso se
		// detiene antes de tocar la puerta.
		clave, claveErr := claveReal(paso)
		if claveErr != "" {
			rp.Error = claveErr
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = claveErr
			if err := e.anotar(ctx, paso, pet, false, rp.Error); err != nil {
				inf.Motivo += "; además no se pudo registrar la operación: " + err.Error()
			}
			return inf
		}
		huella := huellaDe(paso, clave)
		if reg, existe := previos[i]; existe {
			if reg.Huella != huella {
				rp.Error = "el paso registrado no es este paso (huella distinta)"
				inf.Pasos = append(inf.Pasos, rp)
				inf.DetenidoEn = i
				inf.Motivo = "el paso " + strconv.Itoa(i+1) + " del plan no es el paso registrado en el diario: el plan cambió tras el corte y no se continúa a ciegas"
				return inf
			}
			if reg.Estado == memory.PasoHecho || reg.Estado == memory.PasoSaldado {
				inf.Pasos = append(inf.Pasos, ResultadoPaso{
					Paso:       paso,
					Resultado:  tools.Resultado{Texto: "ya cerrado en el diario (hecho o saldado por Esequiel): no se repite"},
					Verificado: reg.Verificado,
				})
				continue
			}
			// Quedó iniciado en un corte: reconciliar antes de
			// decidir. Una lectura no deja efecto — repetirla
			// ES su reconciliación —; lo que escribe o destruye
			// se juzga por su verificación.
			if h.Permiso() != tools.PermisoLectura {
				estado, detalle := e.verificar(ctx, pet, paso)
				switch estado {
				case verifConfirmada:
					// Sin transición no hay atribución (alta
					// 25): si el previo ya era el valor
					// esperado —o no consta—, el efecto
					// pudo preexistir y el paso nunca
					// correr (un reinicio saldado sin
					// reiniciar). No se cierra: queda a
					// fallo de Esequiel.
					if previo := strings.TrimSpace(reg.Previo); previo == "" ||
						previo == strings.TrimSpace(paso.VerificarEspera) {
						rp.Error = "el efecto ya constaba antes del paso (previo «" + reg.Previo + "»): no se puede atribuir a esta ejecución"
						inf.Pasos = append(inf.Pasos, rp)
						inf.DetenidoEn = i
						inf.Motivo = "el paso " + strconv.Itoa(i+1) + " quedó iniciado en un corte y su efecto ya estaba antes de correr: no se salda sin el fallo de Esequiel"
						inf.Detencion = DetencionVerificacion
						return inf
					}
					if err := diario.AnotarCierre(ctx, i, true); err != nil {
						inf.DetenidoEn = i
						inf.Motivo = "el diario no pudo anotar el cierre del paso " + strconv.Itoa(i+1) + " reconciliado (" + err.Error() + ")"
						return inf
					}
					inf.Pasos = append(inf.Pasos, ResultadoPaso{
						Paso:       paso,
						Resultado:  tools.Resultado{Texto: "el efecto ya estaba aplicado al recuperar: reconciliado por su verificación, no se repite"},
						Verificado: true,
					})
					continue
				case verifAusente:
					// El efecto no ocurrió: el paso se ejecuta
					// abajo como si nunca hubiera empezado.
				default:
					rp.Error = detalle
					inf.Pasos = append(inf.Pasos, rp)
					inf.DetenidoEn = i
					inf.Motivo = "el paso " + strconv.Itoa(i+1) + " quedó iniciado en un corte y su efecto no se puede reconciliar (" + detalle + "): el plan se detiene, a fallo de Esequiel"
					inf.Detencion = DetencionVerificacion
					return inf
				}
			}
		}
		// En seco primero: si la puerta va a denegar, se
		// sabe sin consumir aprobación alguna.
		if v := e.puerta.ConsultarConArgumentos(pet, h, clave, paso.Argumentos); !v.Permitido {
			rp.Error = v.Motivo
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = v.Motivo
			inf.Detencion = DetencionPuerta
			if err := e.anotar(ctx, paso, pet, false, rp.Error); err != nil {
				inf.Motivo += "; además no se pudo registrar la operación: " + err.Error()
			}
			return inf
		}
		if diario != nil {
			// PREPARAR (P): antes del inicio, el estado
			// inicial de un paso con efecto se observa por
			// su propia verificación y queda en el diario.
			// Sin estado inicial observable no hay efecto:
			// lo que no se puede mirar antes no se puede
			// reconciliar después.
			previo := ""
			if h.Permiso() != tools.PermisoLectura {
				p, perr := e.observarPrevio(ctx, pet, paso)
				if perr != "" {
					rp.Error = perr
					inf.Pasos = append(inf.Pasos, rp)
					inf.DetenidoEn = i
					inf.Motivo = "el paso " + strconv.Itoa(i+1) + " no tiene estado inicial observable (" + perr + "): sin preparación no hay efecto"
					inf.Detencion = DetencionVerificacion
					return inf
				}
				previo = p
			}
			if err := diario.AnotarInicio(ctx, i, huella, previo); err != nil {
				rp.Error = err.Error()
				inf.Pasos = append(inf.Pasos, rp)
				inf.DetenidoEn = i
				inf.Motivo = "el diario no pudo anotar el inicio del paso " + strconv.Itoa(i+1) + " (" + err.Error() + "): sin registro de inicio no se ejecuta — su efecto no sería reconciliable"
				return inf
			}
		}
		// La autorización que CONSUME va aquí, con el paso
		// ya preparado y anotado y a punto de correr: antes
		// se consumía al principio y un fallo de preparación
		// o del diario quemaba la aprobación sin efecto
		// (medias repasada 2026-12-15).
		if v := e.puerta.AutorizarConArgumentos(pet, h, clave, paso.Argumentos); !v.Permitido {
			rp.Error = v.Motivo
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = v.Motivo
			inf.Detencion = DetencionPuerta
			if err := e.anotar(ctx, paso, pet, false, rp.Error); err != nil {
				inf.Motivo += "; además no se pudo registrar la operación: " + err.Error()
			}
			return inf
		}
		// La ejecución corre por el registro (P1): la
		// validación de esquemas (T-02) vive ahí, y este es
		// el camino real de los planes — llamando a la
		// herramienta en directo, el ejecutor se la saltaba.
		res, err := e.registro.Ejecutar(tools.ConPeticion(ctx, pet), paso.Herramienta, paso.Argumentos)
		if err != nil {
			rp.Error = err.Error()
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = fmt.Sprintf("la herramienta «%s» falló: %v", paso.Herramienta, err)
			if err := e.anotar(ctx, paso, pet, false, rp.Error); err != nil {
				inf.Motivo += "; además no se pudo registrar la operación: " + err.Error()
			}
			return inf
		}
		rp.Resultado = res
		// Un paso de lectura se prueba con su propio resultado;
		// el que escribe o destruye, con su verificación (S-01).
		// Si no queda verificado, su registro queda «iniciado»:
		// al recuperar se reconciliará, no se repetirá.
		rp.Verificado = false
		if h.Permiso() == tools.PermisoLectura {
			rp.Verificado = true
		} else if estado, detalle := e.verificar(ctx, pet, paso); estado == verifConfirmada {
			rp.Verificado = true
		} else {
			rp.Error = detalle
			if estado == verifIncierta {
				// La verificación no pudo demostrar el
				// resultado: si el plan se detiene aquí,
				// su clase es «no verificable», no fallo.
				inf.Detencion = DetencionVerificacion
			}
		}
		inf.Pasos = append(inf.Pasos, rp)
		errRegistro := e.anotar(ctx, paso, pet, true, res.Texto)
		if !rp.Verificado {
			inf.DetenidoEn = i
			inf.Motivo = "el paso «" + paso.Herramienta + "» no quedó verificado"
			if errRegistro != nil {
				inf.Motivo += "; además no se pudo registrar la operación: " + errRegistro.Error()
			}
			return inf
		}
		if errRegistro != nil {
			// Corrió y quedó verificado, pero sin constancia en
			// la memoria no se declara completo (bajas familia
			// 5): ejecutar no es éxito si el registro se tragó.
			// El diario, si lo hay, queda sin cierre: no se
			// finge cerrado lo que no se pudo registrar.
			inf.DetenidoEn = i
			inf.Motivo = "la operación «" + paso.Herramienta + "» corrió y quedó verificada, pero no se pudo registrar en la memoria (" + errRegistro.Error() + "): el plan se detiene, sin constancia no se declara completo"
			return inf
		}
		if diario != nil {
			if err := diario.AnotarCierre(ctx, i, true); err != nil {
				inf.DetenidoEn = i
				inf.Motivo = "el diario no pudo anotar el cierre del paso " + strconv.Itoa(i+1) + " (" + err.Error() + "): el plan se detiene para no repetir su efecto al recuperar"
				return inf
			}
		}
	}
	inf.Completo = true
	return inf
}

// anotar deja la operación en la memoria y en la bitácora.
// Si la memoria no la registra, el error vuelve a quien llama
// y queda también en la bitácora: nunca se traga (bajas
// familia 5).
func (e *Ejecutor) anotar(ctx context.Context, paso Paso, pet contrato.Peticion, autorizada bool, resultado string) error {
	var err error
	if e.memoria != nil {
		err = e.memoria.RegistrarOperacion(ctx, paso.Herramienta, paso.Descripcion, autorizada, resultado)
	}
	if e.bitacora != nil {
		e.bitacora.Evento("herramienta", paso.Herramienta+" — "+resultado)
		if err != nil {
			e.bitacora.Evento("herramienta", paso.Herramienta+" — sin registro en la memoria: "+err.Error())
		}
	}
	return err
}

// claveReal devuelve la clave de acción de un paso (S-02):
// la aprobación se concede para la acción exacta —
// herramienta, etiqueta declarada y argumentos —, no para
// la etiqueta sola (repasada 2026-12-15).
func claveReal(paso Paso) (string, string) {
	return security.ClaveAccionCanonica(paso.Herramienta, paso.ClaveAccion, paso.Argumentos), ""
}

// observarPrevio corre la verificación declarada de un paso
// ANTES de su efecto y devuelve el valor que rinde (P): el
// estado inicial que PREPARAR registra en el diario. Un
// valor que declara la ausencia del efecto es un estado
// inicial válido — es el mundo antes del paso —; lo que no
// vale es no poder mirar.
func (e *Ejecutor) observarPrevio(ctx context.Context, pet contrato.Peticion, paso Paso) (string, string) {
	verif, ok := e.registro.Obtener(paso.VerificarCon)
	if !ok {
		return "", "verificación desconocida: " + paso.VerificarCon
	}
	if verif.Permiso() != tools.PermisoLectura {
		return "", "la verificación «" + paso.VerificarCon + "» no es de lectura: no observa, ejecuta"
	}
	if strings.TrimSpace(paso.VerificarEspera) == "" {
		return "", "la verificación no declara el efecto esperado (verificar_espera)"
	}
	if v := e.puerta.AutorizarConArgumentos(pet, verif, "", paso.VerificarArgs); !v.Permitido {
		return "", "la observación previa no pasó la puerta: " + v.Motivo
	}
	res, err := e.registro.Ejecutar(tools.ConPeticion(ctx, pet), paso.VerificarCon, paso.VerificarArgs)
	if err != nil {
		return "", "la observación previa falló: " + err.Error()
	}
	return valorDeVerificacion(res), ""
}
