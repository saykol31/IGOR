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

// MarcarEjecutada pasa una tarea reclamada a ejecutada, con el
// resumen del informe como detalle.
func (c *Cola) MarcarEjecutada(ctx context.Context, id int64, detalle string) (bool, error) {
	return c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaEjecutada, detalle)
}

// MarcarVerificada cierra el ciclo: ejecutada → verificada.
func (c *Cola) MarcarVerificada(ctx context.Context, id int64, detalle string) (bool, error) {
	return c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaVerificada, detalle)
}

// MarcarCompleta cierra el ciclo en UNA escritura (C-08):
// reclamada → verificada, sin pasar por «ejecutada». El estado
// intermedio era una ventana: un corte entre las dos marcas
// dejaba la tarea ejecutada para siempre, sin verificar y sin
// que nadie la retomara.
func (c *Cola) MarcarCompleta(ctx context.Context, id int64, detalle string) (bool, error) {
	return c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaVerificada, detalle)
}

// MarcarFallida registra el fracaso con su motivo.
func (c *Cola) MarcarFallida(ctx context.Context, id int64, detalle string) (bool, error) {
	if ok, err := c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaFallida, detalle); ok || err != nil {
		return ok, err
	}
	return c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaFallida, detalle)
}
