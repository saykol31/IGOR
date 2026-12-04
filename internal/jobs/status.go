// Estado y progreso de cada trabajo.
package jobs

import (
	"context"

	"igor/internal/memory"
)

// Estado devuelve la ficha de una tarea por su id.
func (c *Cola) Estado(ctx context.Context, id int64) (*memory.Tarea, error) {
	return c.memoria.ObtenerTarea(ctx, id)
}

// PorEstado lista las tareas en un estado dado.
func (c *Cola) PorEstado(ctx context.Context, estado string) ([]memory.Tarea, error) {
	return c.memoria.TareasPorEstado(ctx, estado, 50)
}

// tituloDe lee el título de una tarea para nombrarla en su
// acuse de estado; si no se puede leer, el acuse sale sin
// detalle antes que no salir.
func (c *Cola) tituloDe(ctx context.Context, id int64) string {
	t, err := c.memoria.ObtenerTarea(ctx, id)
	if err != nil || t == nil {
		return ""
	}
	return t.Titulo
}

// MarcarEjecutada pasa una tarea reclamada a ejecutada, con el
// resumen del informe como detalle. Al quedar ejecutada entra
// en verificación: ese es su acuse.
func (c *Cola) MarcarEjecutada(ctx context.Context, id int64, detalle string) (bool, error) {
	ok, err := c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaEjecutada, detalle)
	if ok {
		c.avisar(id, c.tituloDe(ctx, id), EstadoVerificando)
	}
	return ok, err
}

// MarcarVerificada cierra el ciclo: ejecutada → verificada.
func (c *Cola) MarcarVerificada(ctx context.Context, id int64, detalle string) (bool, error) {
	ok, err := c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaVerificada, detalle)
	if ok {
		c.avisar(id, c.tituloDe(ctx, id), EstadoCumplido)
	}
	return ok, err
}

// MarcarCompleta cierra el ciclo en UNA escritura (C-08):
// reclamada → verificada, sin pasar por «ejecutada». El estado
// intermedio era una ventana: un corte entre las dos marcas
// dejaba la tarea ejecutada para siempre, sin verificar y sin
// que nadie la retomara. Los acuses sí dicen los dos tiempos —
// verificando y cumplido — alrededor de la única escritura.
func (c *Cola) MarcarCompleta(ctx context.Context, id int64, detalle string) (bool, error) {
	titulo := c.tituloDe(ctx, id)
	ok, err := c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaVerificada, detalle)
	if ok {
		c.avisar(id, titulo, EstadoVerificando)
		c.avisar(id, titulo, EstadoCumplido)
	}
	return ok, err
}

// MarcarFallida registra el fracaso con su motivo.
func (c *Cola) MarcarFallida(ctx context.Context, id int64, detalle string) (bool, error) {
	ok, err := c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaFallida, detalle)
	if !ok && err == nil {
		ok, err = c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaFallida, detalle)
	}
	if ok {
		c.avisar(id, c.tituloDe(ctx, id), EstadoFallido)
	}
	return ok, err
}

// MarcarEnEspera deja la tarea esperando el fallo de Esequiel
// (la puerta la detuvo por falta de permiso): no es un fracaso,
// es una espera con nombre, y su acuse lo dice.
func (c *Cola) MarcarEnEspera(ctx context.Context, id int64, detalle string) (bool, error) {
	ok, err := c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaEnEspera, detalle)
	if !ok && err == nil {
		ok, err = c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaEnEspera, detalle)
	}
	if ok {
		c.avisar(id, c.tituloDe(ctx, id), EstadoEsperandoAutorizacion)
	}
	return ok, err
}

// MarcarNoVerificable cierra la tarea sin veredicto: corrió,
// se intentó comprobar y el resultado no se puede demostrar.
// Los acuses dicen verificando y no verificable.
func (c *Cola) MarcarNoVerificable(ctx context.Context, id int64, detalle string) (bool, error) {
	titulo := c.tituloDe(ctx, id)
	ok, err := c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaNoVerificable, detalle)
	if !ok && err == nil {
		ok, err = c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaNoVerificable, detalle)
	}
	if ok {
		c.avisar(id, titulo, EstadoVerificando)
		c.avisar(id, titulo, EstadoNoVerificable)
	}
	return ok, err
}
