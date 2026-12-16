// Privacidad y escape (bajas familia 1, 2026-12-15):
// secretos, permisos y forja de registros. Lo que Igor
// guarda de la casa nace cerrado (directorio 750, archivo
// 640), lo que ya existe flojo se aprieta al tocarlo, y
// ningún texto ajeno forja líneas ni secuencias de terminal
// en los registros.
package utilidades

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// AsegurarDirectorioPrivado crea el directorio si falta y
// lo deja en 750 como techo: un directorio preexistente en
// 755/777 se aprieta, uno en 700 se respeta. Un enlace
// simbólico no vale: el directorio privado es el de verdad,
// no el que otro apunte. Los padres no se tocan: pueden ser
// compartidos (/Igor) y no son de esta pieza.
func AsegurarDirectorioPrivado(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%s no es un directorio de verdad", dir)
	}
	if destino := info.Mode().Perm() & 0o750; destino != info.Mode().Perm() {
		return os.Chmod(dir, destino)
	}
	return nil
}

// ApretarArchivo deja el archivo en su permiso actual
// recortado por el techo dado: aprieta, nunca ensancha.
// Un archivo ausente no es error (el -wal puede no existir).
func ApretarArchivo(ruta string, techo os.FileMode) error {
	info, err := os.Stat(ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if destino := info.Mode().Perm() & techo; destino != info.Mode().Perm() {
		return os.Chmod(ruta, destino)
	}
	return nil
}

// ApretarSQLite aprieta la base y sus compañeros WAL/SHM a
// 640: el diario WAL lleva las mismas páginas que la base y
// no puede quedar legible por todos.
func ApretarSQLite(ruta string) error {
	for _, sufijo := range []string{"", "-wal", "-shm"} {
		if err := ApretarArchivo(ruta+sufijo, 0o640); err != nil {
			return err
		}
	}
	return nil
}

// DSNSQLite compone el DSN file: con la ruta escapada: un
// «?» o un «#» en el nombre del directorio no cuela
// parámetros (mode=ro ajeno) ni corta la ruta.
func DSNSQLite(ruta string, consulta url.Values) string {
	u := url.URL{
		Scheme:   "file",
		Opaque:   (&url.URL{Path: filepath.Clean(ruta)}).EscapedPath(),
		RawQuery: consulta.Encode(),
	}
	return u.String()
}

// SanearUnaLinea aplana un texto ajeno a una sola línea
// legible: saltos, retornos, ESC y demás controles salen
// como escapes visibles (\n, \e, \x07) y los controles
// bidireccionales Unicode también. Sin esto, un título con
// salto forja una línea de bitácora y un ESC pinta la
// consola del puente.
func SanearUnaLinea(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == 0x1b:
			b.WriteString(`\e`)
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			fmt.Fprintf(&b, `\x%02x`, r)
		case (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069):
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// UnirURLBase une una base configurada con una ruta de la
// API sin concatenar a ciegas: la base debe ser http(s) o
// ws(s) con anfitrión, sin usuario/clave, sin consulta ni
// fragmento (eso sería otra petición escondida), y la ruta
// empieza por «/». El prefijo de la base se conserva.
func UnirURLBase(base, ruta string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("base ilegible: %w", err)
	}
	switch u.Scheme {
	case "http", "https", "ws", "wss":
	default:
		return "", fmt.Errorf("base con esquema no admitido: %q", u.Scheme)
	}
	if u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return "", fmt.Errorf("base no admitida: anfitrión sí, usuario/consulta/fragmento no")
	}
	if !strings.HasPrefix(ruta, "/") {
		return "", fmt.Errorf("ruta sin barra inicial: %q", ruta)
	}
	r, err := url.Parse(ruta)
	if err != nil || r.Host != "" || r.Scheme != "" || r.Fragment != "" {
		return "", fmt.Errorf("ruta no admitida: %q", ruta)
	}
	u.Path = strings.TrimSuffix(u.Path, "/") + r.Path
	u.RawPath = ""
	u.RawQuery = r.RawQuery
	return u.String(), nil
}

// ValidarValorCabecera exige que una llave pueda viajar en
// una cabecera HTTP sin inyectar otra: ASCII visible, sin
// espacios ni controles. Un CRLF en la llave es una segunda
// cabecera escrita por quien la plantó.
func ValidarValorCabecera(valor string) error {
	if valor == "" {
		return fmt.Errorf("valor de cabecera vacío")
	}
	for i := 0; i < len(valor); i++ {
		if valor[i] < 0x21 || valor[i] > 0x7e {
			return fmt.Errorf("valor de cabecera con bytes no admitidos")
		}
	}
	return nil
}
