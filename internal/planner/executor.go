// Ejecuta los pasos permitidos y verifica cada resultado.
package planner

import (
	"context"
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
	return e.EjecutarConDiario(ctx, pet, plan, 0, nil)
}

// EjecutarConDiario corre el plan sabiendo cuántos pasos ya
// terminaron (el diario de la tarea, R-5): esos pasos NO se
// repiten — constan en el informe como hechos — y cada paso que
// termina se anota en el diario en el acto, para que un corte a
// mitad de plan no pierda lo ya hecho.
func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, yaHechos int, diario func(hechos int) error) Informe {
	inf := Informe{Tarea: plan.Titulo}
	for i, paso := range plan.Pasos {
		if i < yaHechos {
			inf.Pasos = append(inf.Pasos, ResultadoPaso{
				Paso:       paso,
				Resultado:  tools.Resultado{Texto: "ya hecho según el diario: no se repite"},
				Verificado: true,
			})
			continue
		}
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
		if v := e.puerta.Autorizar(pet, h, clave); !v.Permitido {
			rp.Error = v.Motivo
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = v.Motivo
			e.anotar(ctx, paso, pet, false, rp.Error)
			return inf
		}
		res, err := h.Ejecutar(ctx, paso.Argumentos)
		if err != nil {
			rp.Error = err.Error()
			inf.Pasos = append(inf.Pasos, rp)
			inf.DetenidoEn = i
			inf.Motivo = fmt.Sprintf("la herramienta «%s» falló: %v", paso.Herramienta, err)
			e.anotar(ctx, paso, pet, false, rp.Error)
			return inf
		}
		rp.Resultado = res
		// Verificación (S-01): un paso de lectura se prueba con
		// su propio resultado. Un paso que escribe o destruye
		// solo queda verificado si declara su comprobación Y el
		// efecto esperado, y la salida de la comprobación lo
		// contiene: que la herramienta de lectura haya corrido
		// no prueba que el efecto ocurriera. La comprobación
		// pasa por la puerta como cualquier llamada y solo
		// puede ser de LECTURA, comprobado aquí y no en un
		// comentario (R-2): una «verificación» que escriba o
		// destruya no verifica, ejecuta por la puerta de atrás.
		rp.Verificado = false
		switch {
		case h.Permiso() == tools.PermisoLectura:
			rp.Verificado = true
		case paso.VerificarCon == "":
			rp.Error = "paso sin verificación declarada: el efecto no queda comprobado"
		case paso.VerificarEspera == "":
			rp.Error = "la verificación no declara el efecto esperado (verificar_espera): correr la comprobación no prueba el efecto"
		default:
			verif, vok := e.registro.Obtener(paso.VerificarCon)
			switch {
			case !vok:
				rp.Error = "verificación desconocida: " + paso.VerificarCon
			case verif.Permiso() != tools.PermisoLectura:
				rp.Error = "la verificación «" + paso.VerificarCon + "» no es de lectura: no pasa como comprobación"
			default:
				if v := e.puerta.Autorizar(pet, verif, ""); !v.Permitido {
					rp.Error = "la verificación no pasó la puerta: " + v.Motivo
				} else if vres, verr := verif.Ejecutar(ctx, paso.VerificarArgs); verr != nil {
					rp.Error = "la verificación falló: " + verr.Error()
				} else if !strings.Contains(vres.Texto, paso.VerificarEspera) {
					rp.Error = "la verificación no confirma el efecto: su salida no contiene «" + paso.VerificarEspera + "»"
				} else {
					rp.Verificado = true
				}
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
			// Si el diario no puede anotar, el plan se detiene
			// en el acto (S-05): seguir dejaría un efecto hecho
			// y no anotado, y al recuperar ese paso se
			// repetiría. La tarea queda fallida y visible,
			// no repetida en silencio.
			if err := diario(i + 1); err != nil {
				inf.DetenidoEn = i
				inf.Motivo = "el diario no pudo anotar el paso " + itoa(i+1) + " (" + err.Error() + "): el plan se detiene para no repetir su efecto al recuperar"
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
