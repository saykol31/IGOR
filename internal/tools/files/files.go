// Herramientas de archivos.
package files

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"igor/internal/tools"
)

// Raices son las raíces bajo las que las herramientas de archivos
// pueden mirar. Nada fuera de ellas: la jaula de los sentidos.
type Raices []string

// Permitida dice si una ruta cae dentro de alguna raíz
// permitida, resolviendo los enlaces simbólicos (S-07): la
// comparación se hace sobre la ruta REAL de los dos lados, no
// sobre su escritura. Un enlace plantado dentro de la raíz y
// apuntando fuera ya no pasa la jaula, ni él ni lo que cuelga
// de él.
func (r Raices) Permitida(ruta string) bool {
	real, err := resolverReal(ruta)
	if err != nil {
		return false
	}
	for _, raiz := range r {
		raizReal, err := resolverReal(raiz)
		if err != nil {
			continue
		}
		if real == raizReal || strings.HasPrefix(real, raizReal+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// resolverReal devuelve la ruta absoluta con los enlaces
// resueltos. Si la ruta aún no existe (una escritura nueva),
// se resuelve el ancestro existente más cercano y se
// reengancha el resto: el destino se juzga por dónde cae de
// verdad, no por cómo se escribe.
func resolverReal(ruta string) (string, error) {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	actual := abs
	var resto []string
	for {
		padre := filepath.Dir(actual)
		if padre == actual {
			return abs, nil
		}
		resto = append([]string{filepath.Base(actual)}, resto...)
		actual = padre
		if real, err := filepath.EvalSymlinks(actual); err == nil {
			partes := append([]string{real}, resto...)
			return filepath.Join(partes...), nil
		}
	}
}

// Registrar añade las herramientas de archivos, atadas a sus raíces.
func Registrar(r *tools.Registro, raices Raices) {
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "archivos.metadatos",
		DescripcionH: "Metadatos de un archivo o directorio (argumento: ruta).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "ruta", Tipo: tools.ArgTexto}},
		Funcion: func(_ context.Context, args tools.Argumentos) (tools.Resultado, error) {
			ruta := args.Texto("ruta")
			if !raices.Permitida(ruta) {
				return tools.Resultado{}, fmt.Errorf("ruta fuera de las raíces permitidas: %s", ruta)
			}
			m, err := Metadatos(ruta)
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: m.Resumen(), Datos: m}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "archivos.buscar",
		DescripcionH: "Busca archivos por nombre bajo una raíz (argumentos: raiz, patron).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH: []tools.ArgumentoSpec{
			{Nombre: "raiz", Tipo: tools.ArgTexto},
			{Nombre: "patron", Tipo: tools.ArgTexto},
		},
		Funcion: func(_ context.Context, args tools.Argumentos) (tools.Resultado, error) {
			raiz := args.Texto("raiz")
			if !raices.Permitida(raiz) {
				return tools.Resultado{}, fmt.Errorf("raíz fuera de las permitidas: %s", raiz)
			}
			hallados, err := Buscar(raiz, args.Texto("patron"), 200)
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{
				Texto: fmt.Sprintf("%d archivos coinciden con «%s» bajo %s", len(hallados), args.Texto("patron"), raiz),
				Datos: hallados,
			}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "archivos.duplicados",
		DescripcionH: "Informe de archivos duplicados bajo una raíz (argumento: raiz). Solo informa: borrar es otra decisión.",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "raiz", Tipo: tools.ArgTexto}},
		Funcion: func(_ context.Context, args tools.Argumentos) (tools.Resultado, error) {
			raiz := args.Texto("raiz")
			if !raices.Permitida(raiz) {
				return tools.Resultado{}, fmt.Errorf("raíz fuera de las permitidas: %s", raiz)
			}
			grupos, err := Duplicados(raiz)
			if err != nil {
				return tools.Resultado{}, err
			}
			var desperdicio uint64
			for _, g := range grupos {
				desperdicio += g.Tamano * uint64(len(g.Rutas)-1)
			}
			return tools.Resultado{
				Texto: fmt.Sprintf("%d grupos duplicados bajo %s; %.1f GiB recuperables si se decide borrar",
					len(grupos), raiz, float64(desperdicio)/(1024*1024*1024)),
				Datos: grupos,
			}, nil
		},
	})
}
