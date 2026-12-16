package core

import (
	"context"
	"encoding/json"
)

// Estado de vigía: la memoria entre rondas vive en la
// tabla de estados, un JSON por clave. cargarEstado
// degrada a defecto ante estado ausente o ilegible y
// reponer garantiza mapas no nulos; guardarEstado
// calla el error, como siempre: la ronda siguiente
// reintenta.
func cargarEstado[T any](c *Coordinador, ctx context.Context, clave string, defecto T, reponer func(*T)) T {
	e := defecto
	if texto, err := c.memoria.Estado(ctx, clave); err == nil && texto != "" {
		_ = json.Unmarshal([]byte(texto), &e)
		reponer(&e)
	}
	return e
}

func guardarEstado[T any](c *Coordinador, ctx context.Context, clave string, e T) {
	datos, err := json.Marshal(e)
	if err != nil {
		return
	}
	_ = c.memoria.FijarEstado(ctx, clave, string(datos))
}
