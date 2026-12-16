//go:build !linux

package utilidades

import "os"

// Fuera de Linux no hay ACL POSIX que preservar por esta vía.
func preservarDuenoYAtributos(ruta string, tmp *os.File) error { return nil }

// Fuera de Linux el cerrojo entre escritores es solo el del
// proceso (muAgregarDurable); no hay flock por esta vía.
func bloquearArchivo(f *os.File) (func(), error) { return func() {}, nil }
