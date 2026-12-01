// Ejecuta los pasos permitidos y verifica cada resultado.
package planner

import (
	"context"
	"fmt"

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
func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, yaHechos int, diario func(hechos int)) Informe {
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
		if v := e.puerta.Autorizar(pet, h, paso.ClaveAccion); !v.Permitido {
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
		// Verificación: si el paso declara una comprobación, esta
		// pasa por la puerta como cualquier llamada y solo puede
		// ser una herramienta de LECTURA, comprobado aquí y no en
		// un comentario (R-2): una «verificación» que escriba o
		// destruya no verifica, ejecuta por la puerta de atrás.
		rp.Verificado = true
		if paso.VerificarCon != "" {
			verif, vok := e.registro.Obtener(paso.VerificarCon)
			if !vok {
				rp.Verificado = false
				rp.Error = "verificación desconocida: " + paso.VerificarCon
			} else if verif.Permiso() != tools.PermisoLectura {
				rp.Verificado = false
				rp.Error = "la verificación «" + paso.VerificarCon + "» no es de lectura: no pasa como comprobación"
			} else if v := e.puerta.Autorizar(pet, verif, ""); !v.Permitido {
				rp.Verificado = false
				rp.Error = "la verificación no pasó la puerta: " + v.Motivo
			} else if _, verr := verif.Ejecutar(ctx, paso.VerificarArgs); verr != nil {
				rp.Verificado = false
				rp.Error = "la verificación falló: " + verr.Error()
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
			diario(i + 1)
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
