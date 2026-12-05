// El registro de herramientas: lo que Igor puede hacer vive aquí y en ningún otro sitio.
package tools

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// Registro es el catálogo vivo de capacidades de Igor.
type Registro struct {
	mu    sync.RWMutex
	tools map[string]Herramienta
}

// NuevoRegistro crea un registro vacío.
func NuevoRegistro() *Registro {
	return &Registro{tools: make(map[string]Herramienta)}
}

// Registrar añade una herramienta. Un nombre duplicado es un error
// de programación y se señala en el arranque, no en silencio.
func (r *Registro) Registrar(h Herramienta) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, existe := r.tools[h.Nombre()]; existe {
		return fmt.Errorf("herramienta duplicada: %s", h.Nombre())
	}
	r.tools[h.Nombre()] = h
	return nil
}

// DebeRegistrar registra o entra en pánico: para el cableado del arranque.
func (r *Registro) DebeRegistrar(h Herramienta) {
	if err := r.Registrar(h); err != nil {
		panic(err)
	}
}

// Obtener busca una herramienta por su nombre.
func (r *Registro) Obtener(nombre string) (Herramienta, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.tools[nombre]
	return h, ok
}

// Lista devuelve el catálogo ordenado por nombre.
func (r *Registro) Lista() []Herramienta {
	r.mu.RLock()
	defer r.mu.RUnlock()
	nombres := make([]string, 0, len(r.tools))
	for n := range r.tools {
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	salida := make([]Herramienta, 0, len(nombres))
	for _, n := range nombres {
		salida = append(salida, r.tools[n])
	}
	return salida
}

// Ejecutar invoca una herramienta por nombre. Esta vía es interna:
// la puerta de seguridad se aplica antes, en el planificador.
func (r *Registro) Ejecutar(ctx context.Context, nombre string, args Argumentos) (Resultado, error) {
	h, ok := r.Obtener(nombre)
	if !ok {
		return Resultado{}, fmt.Errorf("herramienta desconocida: %s", nombre)
	}
	if err := validarArgs(nombre, h, args); err != nil {
		return Resultado{}, err
	}
	return h.Ejecutar(ctx, args)
}

// Validar comprueba los argumentos contra el esquema de la
// herramienta sin ejecutarla (O): la misma capa de
// validación que Ejecutar impone al despachar, ofrecida en
// seco para la evaluación previa de un plan.
func (r *Registro) Validar(nombre string, args Argumentos) error {
	h, ok := r.Obtener(nombre)
	if !ok {
		return fmt.Errorf("herramienta desconocida: %s", nombre)
	}
	return validarArgs(nombre, h, args)
}

// validarArgs es la capa de validación (T-02): si la
// herramienta declara su esquema, los argumentos se
// comprueban antes de despachar. Un plan con argumentos
// ausentes o de otro tipo falla aquí, nombrando el
// argumento, en vez de degradar a ceros dentro de la
// herramienta.
func validarArgs(nombre string, h Herramienta, args Argumentos) error {
	if conEsquema, ok := h.(interface{ Esquema() []ArgumentoSpec }); ok {
		if err := args.Validar(conEsquema.Esquema()); err != nil {
			return fmt.Errorf("%s: %w", nombre, err)
		}
	}
	return nil
}
