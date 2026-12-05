// Ejecuta los pasos permitidos y verifica cada resultado.
package planner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	h := sha256.New()
	for _, parte := range []string{paso.Herramienta, clave, paso.VerificarCon, paso.VerificarEspera} {
		h.Write([]byte(parte))
		h.Write([]byte{0})
	}
	args, _ := json.Marshal(paso.Argumentos)
	h.Write(args)
	h.Write([]byte{0})
	vargs, _ := json.Marshal(paso.VerificarArgs)
	h.Write(vargs)
	return hex.EncodeToString(h.Sum(nil))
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
	if v := e.puerta.Autorizar(pet, verif, ""); !v.Permitido {
		return verifIncierta, "la verificación no pasó la puerta: " + v.Motivo
	}
	// La verificación corre por el registro (P1): la
	// validación de esquemas vive ahí, y este es el camino
	// real — en directo se la saltaba, como la del paso.
	vres, verr := e.registro.Ejecutar(ctx, paso.VerificarCon, paso.VerificarArgs)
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
			e.anotar(ctx, paso, pet, false, rp.Error)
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
			e.anotar(ctx, paso, pet, false, rp.Error)
			return inf
		}
		huella := huellaDe(paso, clave)
		if reg, existe := previos[i]; existe {
			if reg.Huella != huella {
				rp.Error = "el paso registrado no es este paso (huella distinta)"
				inf.Pasos = append(inf.Pasos, rp)
				inf.DetenidoEn = i
				inf.Motivo = "el paso " + itoa(i+1) + " del plan no es el paso registrado en el diario: el plan cambió tras el corte y no se continúa a ciegas"
				return inf
			}
			if reg.Estado == memory.PasoHecho {
				inf.Pasos = append(inf.Pasos, ResultadoPaso{
					Paso:       paso,
					Resultado:  tools.Resultado{Texto: "ya hecho y registrado en el diario: no se repite"},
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
					if err := diario.AnotarCierre(ctx, i, true); err != nil {
						inf.DetenidoEn = i
						inf.Motivo = "el diario no pudo anotar el cierre del paso " + itoa(i+1) + " reconciliado (" + err.Error() + ")"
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
					inf.Motivo = "el paso " + itoa(i+1) + " quedó iniciado en un corte y su efecto no se puede reconciliar (" + detalle + "): el plan se detiene, a fallo de Esequiel"
					inf.Detencion = DetencionVerificacion
					return inf
				}
			}
		}
		if v := e.puerta.Autorizar(pet, h, clave); !v.Permitido {
			rp.Error = v.Motivo
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = v.Motivo
			inf.Detencion = DetencionPuerta
			e.anotar(ctx, paso, pet, false, rp.Error)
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
					inf.Motivo = "el paso " + itoa(i+1) + " no tiene estado inicial observable (" + perr + "): sin preparación no hay efecto"
					inf.Detencion = DetencionVerificacion
					return inf
				}
				previo = p
			}
			if err := diario.AnotarInicio(ctx, i, huella, previo); err != nil {
				rp.Error = err.Error()
				inf.Pasos = append(inf.Pasos, rp)
				inf.DetenidoEn = i
				inf.Motivo = "el diario no pudo anotar el inicio del paso " + itoa(i+1) + " (" + err.Error() + "): sin registro de inicio no se ejecuta — su efecto no sería reconciliable"
				return inf
			}
		}
		// La ejecución corre por el registro (P1): la
		// validación de esquemas (T-02) vive ahí, y este es
		// el camino real de los planes — llamando a la
		// herramienta en directo, el ejecutor se la saltaba.
		res, err := e.registro.Ejecutar(ctx, paso.Herramienta, paso.Argumentos)
		if err != nil {
			rp.Error = err.Error()
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = fmt.Sprintf("la herramienta «%s» falló: %v", paso.Herramienta, err)
			e.anotar(ctx, paso, pet, false, rp.Error)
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
		e.anotar(ctx, paso, pet, true, res.Texto)
		if !rp.Verificado {
			inf.DetenidoEn = i
			inf.Motivo = "el paso «" + paso.Herramienta + "» no quedó verificado"
			return inf
		}
		if diario != nil {
			if err := diario.AnotarCierre(ctx, i, true); err != nil {
				inf.DetenidoEn = i
				inf.Motivo = "el diario no pudo anotar el cierre del paso " + itoa(i+1) + " (" + err.Error() + "): el plan se detiene para no repetir su efecto al recuperar"
				return inf
			}
		}
	}
	inf.Completo = true
	return inf
}

// anotar deja la operación en la memoria y en la bitácora.
func (e *Ejecutor) anotar(ctx context.Context, paso Paso, pet contrato.Peticion, autorizada bool, resultado string) {
	if e.memoria != nil {
		_ = e.memoria.RegistrarOperacion(ctx, paso.Herramienta, paso.Descripcion, autorizada, resultado)
	}
	if e.bitacora != nil {
		e.bitacora.Evento("herramienta", paso.Herramienta+" — "+resultado)
	}
}

// claveReal deriva la clave de acción de la llamada que de
// verdad se ejecutaría (S-02): la aprobación se concede para
// una acción concreta, y lo concreto son los argumentos, no la
// etiqueta que el paso declara. En remoto.comando la clave ES
// el comando; una clave declarada distinta del comando, o un
// paso sin comando, detiene el plan antes de la puerta.
func claveReal(paso Paso) (string, string) {
	if paso.Herramienta != "remoto.comando" {
		return paso.ClaveAccion, ""
	}
	comando := paso.Argumentos.Texto("comando")
	if comando == "" {
		return "", "remoto.comando sin argumento «comando»: no hay acción concreta que autorizar"
	}
	if paso.ClaveAccion != "" && paso.ClaveAccion != comando {
		return "", "la clave de acción declarada no es el comando real: la aprobación no casa con lo que se ejecutaría"
	}
	return comando, ""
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
	if v := e.puerta.Autorizar(pet, verif, ""); !v.Permitido {
		return "", "la observación previa no pasó la puerta: " + v.Motivo
	}
	res, err := e.registro.Ejecutar(ctx, paso.VerificarCon, paso.VerificarArgs)
	if err != nil {
		return "", "la observación previa falló: " + err.Error()
	}
	return valorDeVerificacion(res), ""
}
