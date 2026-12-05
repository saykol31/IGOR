// Herramientas de archivos.
package files

import (
	"context"
	"fmt"
	"io/fs"
	"os"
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

// Acceso es una ruta ya dentro de la jaula, agarrada por
// el asa (U): la raíz abierta como os.Root y el camino
// relativo dentro de ella. Todo acceso posterior se decide
// sobre el asa abierta — el sistema resuelve cada apertura
// sin salir de la raíz, enlaces incluidos — y no sobre una
// comprobación de la ruta hecha antes de abrir, que dejaba
// una ventana en la que un enlace podía cambiar entre el
// chequeo y la apertura (TOCTOU).
type Acceso struct {
	Root *os.Root
	Rel  string // camino dentro de la raíz, con «/»; «.» es la raíz misma
	Base string // ruta real absoluta de Rel, para mostrar resultados
}

// Abrir selecciona la raíz permitida que contiene la ruta
// y la abre: si la ruta cae fuera, no hay asa.
func (r Raices) Abrir(ruta string) (*Acceso, error) {
	real, err := resolverReal(ruta)
	if err != nil {
		return nil, err
	}
	for _, raiz := range r {
		raizReal, err := resolverReal(raiz)
		if err != nil {
			continue
		}
		var rel string
		switch {
		case real == raizReal:
			rel = "."
		case strings.HasPrefix(real, raizReal+string(filepath.Separator)):
			relativa, err := filepath.Rel(raizReal, real)
			if err != nil {
				continue
			}
			rel = filepath.ToSlash(relativa)
		default:
			continue
		}
		root, err := os.OpenRoot(raizReal)
		if err != nil {
			return nil, err
		}
		return &Acceso{Root: root, Rel: rel, Base: real}, nil
	}
	return nil, fmt.Errorf("ruta fuera de las raíces permitidas: %s", ruta)
}

// Cerrar suelta el asa.
func (a *Acceso) Cerrar() error { return a.Root.Close() }

// Mostrar convierte un camino del paseo (relativo a la
// raíz abierta, empezando en Rel) en la ruta real que se
// enseña en los resultados.
func (a *Acceso) Mostrar(caminoFS string) string {
	sub := caminoFS
	if a.Rel != "." {
		sub = strings.TrimPrefix(caminoFS, a.Rel)
		sub = strings.TrimPrefix(sub, "/")
	}
	if sub == "" || sub == "." {
		return a.Base
	}
	return filepath.Join(a.Base, filepath.FromSlash(sub))
}

// Stat lee la ficha del propio acceso por el asa.
func (a *Acceso) Stat() (fs.FileInfo, error) {
	return a.Root.Stat(a.Rel)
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
			acc, err := raices.Abrir(ruta)
			if err != nil {
				return tools.Resultado{}, err
			}
			defer acc.Cerrar()
			info, err := acc.Stat()
			if err != nil {
				return tools.Resultado{}, err
			}
			m := MetadatosDe{
				Ruta:         ruta,
				EsDirectorio: info.IsDir(),
				Tamano:       info.Size(),
				Modificado:   info.ModTime().Format("2006-01-02T15:04:05Z07:00"),
				Permisos:     info.Mode().Perm().String(),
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
			acc, err := raices.Abrir(raiz)
			if err != nil {
				return tools.Resultado{}, err
			}
			defer acc.Cerrar()
			hallados, err := acc.Buscar(args.Texto("patron"), 200)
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
			acc, err := raices.Abrir(raiz)
			if err != nil {
				return tools.Resultado{}, err
			}
			defer acc.Cerrar()
			grupos, err := acc.Duplicados()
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
