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
		if _, dentro := relacionConRaiz(raizReal, real); dentro {
			return true
		}
	}
	return false
}

// relacionConRaiz dice el camino de real dentro de la raíz
// («.» si es la raíz misma) o que cae fuera. Se juzga por
// segmentos con filepath.Rel, no por prefijo de texto: la raíz
// «/» cubre a sus hijos (con prefijo se buscaba «//» y no
// cubría a nadie) y «uno2» no cae en «uno».
func relacionConRaiz(raizReal, real string) (string, bool) {
	rel, err := filepath.Rel(raizReal, real)
	if err != nil {
		return "", false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// resolverReal devuelve la ruta absoluta con los enlaces
// resueltos. Si la ruta aún no existe (una escritura nueva),
// se resuelve el ancestro existente más cercano y se
// reengancha el resto: el destino se juzga por dónde cae de
// verdad, no por cómo se escribe.
func resolverReal(ruta string) (string, error) {
	if ruta == "" {
		// La ruta vacía no es el directorio de trabajo:
		// filepath.Abs("") lo devolvería y la jaula
		// concedería el cwd sin que nadie lo nombrara,
		// igual como ruta pedida que como raíz.
		return "", fmt.Errorf("ruta vacía")
	}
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
		relativa, dentro := relacionConRaiz(raizReal, real)
		if !dentro {
			continue
		}
		rel := filepath.ToSlash(relativa)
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
// enseña en los resultados. El recorte es por segmento, no
// por prefijo de texto: «foto2/b.jpg» no cuelga de «foto»
// aunque comparta las primeras letras.
func (a *Acceso) Mostrar(caminoFS string) string {
	if caminoFS == "" {
		caminoFS = "."
	}
	if a.Rel == "." {
		if caminoFS == "." {
			return a.Base
		}
		return filepath.Join(a.Base, filepath.FromSlash(caminoFS))
	}
	if caminoFS == a.Rel {
		return a.Base
	}
	if strings.HasPrefix(caminoFS, a.Rel+"/") {
		return filepath.Join(a.Base, filepath.FromSlash(caminoFS[len(a.Rel)+1:]))
	}
	// Camino de la raíz pero fuera de Rel: la raíz real se
	// reconstruye quitando a Base los segmentos de Rel.
	raiz := a.Base
	for range strings.Split(a.Rel, "/") {
		raiz = filepath.Dir(raiz)
	}
	if caminoFS == "." {
		return raiz
	}
	return filepath.Join(raiz, filepath.FromSlash(caminoFS))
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
			texto := fmt.Sprintf("%d archivos coinciden con «%s» bajo %s", len(hallados.Rutas), args.Texto("patron"), raiz)
			if hallados.Truncado {
				texto += "; búsqueda truncada en el límite o el techo de escaneo: puede haber más"
			}
			if hallados.Ilegibles > 0 {
				texto += fmt.Sprintf("; %d rincones ilegibles no se miraron", hallados.Ilegibles)
			}
			return tools.Resultado{Texto: texto, Datos: hallados}, nil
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
			res, err := acc.Duplicados()
			if err != nil {
				return tools.Resultado{}, err
			}
			var desperdicio uint64
			for _, g := range res.Grupos {
				desperdicio += g.Recuperable
			}
			texto := fmt.Sprintf("%d grupos duplicados bajo %s; hasta %.1f GiB recuperables si se decide borrar (según lo asignado en disco; extents compartidos tipo reflink pueden liberar menos)",
				len(res.Grupos), raiz, float64(desperdicio)/(1024*1024*1024))
			if res.Truncado {
				texto += "; escaneo truncado en el techo: puede haber más"
			}
			if res.Ilegibles > 0 {
				texto += fmt.Sprintf("; %d archivos ilegibles no se miraron", res.Ilegibles)
			}
			if res.Omitidos > 0 {
				texto += fmt.Sprintf("; %d no-regulares omitidos (enlaces, FIFO, dispositivos)", res.Omitidos)
			}
			if res.VaciosOmitidos > 0 {
				texto += fmt.Sprintf("; %d archivos vacíos omitidos (0 bytes: nada recuperable)", res.VaciosOmitidos)
			}
			if res.Cambiados > 0 {
				texto += fmt.Sprintf("; %d archivos cambiaron durante el escaneo y no se agruparon", res.Cambiados)
			}
			return tools.Resultado{Texto: texto, Datos: res}, nil
		},
	})
}
