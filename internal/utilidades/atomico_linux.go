//go:build linux

package utilidades

import (
	"os"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// bloquearArchivo toma el flock exclusivo del archivo: los
// escritores de AgregarDurable de otro proceso esperan su
// turno en vez de pegar líneas (familia 8). Devuelve la
// función que lo suelta.
func bloquearArchivo(f *os.File) (func(), error) {
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		return nil, err
	}
	return func() { _ = unix.Flock(int(f.Fd()), unix.LOCK_UN) }, nil
}

// preservarDuenoYAtributos pasa al temporal el dueño y los
// atributos extendidos (ACL POSIX y user.*) del archivo que
// va a sustituir: el renombre atómico no debe cambiar de
// dueño ni tirar la ACL que la casa puso. Si el dueño no se
// puede preservar, se falla antes del renombre y el
// original queda intacto.
func preservarDuenoYAtributos(ruta string, tmp *os.File) error {
	info, err := os.Stat(ruta)
	if err != nil {
		return err
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		actual, err := tmp.Stat()
		if err != nil {
			return err
		}
		if stTmp, ok := actual.Sys().(*syscall.Stat_t); ok &&
			(stTmp.Uid != st.Uid || stTmp.Gid != st.Gid) {
			if err := tmp.Chown(int(st.Uid), int(st.Gid)); err != nil {
				return err
			}
		}
	}
	tam, err := unix.Listxattr(ruta, nil)
	if err != nil || tam == 0 {
		return nil // sin atributos o sistema sin soporte
	}
	buf := make([]byte, tam)
	tam, err = unix.Listxattr(ruta, buf)
	if err != nil {
		return nil
	}
	for _, nombre := range strings.Split(strings.TrimSuffix(string(buf[:tam]), "\x00"), "\x00") {
		if nombre == "" {
			continue
		}
		valor := make([]byte, 4096)
		n, err := unix.Getxattr(ruta, nombre, valor)
		if err != nil {
			continue
		}
		if err := unix.Setxattr(tmp.Name(), nombre, valor[:n], 0); err != nil {
			// La ACL y los user.* son de la casa: si no
			// pasan, no se sustituye en silencio. El resto
			// (security.*, trusted.*) es del sistema.
			if nombre == "system.posix_acl_access" || strings.HasPrefix(nombre, "user.") {
				return err
			}
		}
	}
	return nil
}
