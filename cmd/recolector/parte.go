// El parte del recolector nace para que el brazo lo
// lea: directorio privado 750 y archivo 640 con el
// grupo del directorio de salida (igor en la Legion).
// El recolector corre como root; sin el grupo de
// salida, el 640 de familia 1 dejaba al brazo fuera
// (campo 2026-12-15: /salud todo desconocido).
package main

import (
	"fmt"
	"os"
	"syscall"

	"igor/internal/utilidades"
)

func escribirParte(dirSalida, ruta string, datos []byte) error {
	info, err := os.Stat(dirSalida)
	if err != nil {
		return fmt.Errorf("salida del parte: %w", err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("salida del parte sin grupo legible: %s", dirSalida)
	}
	return utilidades.EscribirAtomicoConGrupo(ruta, datos, 0o640, int(st.Gid))
}
