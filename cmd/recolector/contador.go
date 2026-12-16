// El modo contador del recolector: deja una copia del
// CSV de la corriente en la carpeta de instantáneas,
// donde el brazo la puede leer. La cadena de SMT lo
// escribe como root en su carpeta propia
// (/Igor/contador/DailyData.csv, permisos 600): la
// cuenta del brazo no entra ahí, y no debe — esta
// copia es el puente, como la instantánea del pulso de
// servicios. Copia fiel, byte a byte: las manos no
// piensan, y el contador es quien sabe leer el CSV.
package main

import (
	"fmt"
	"igor/internal/utilidades"
	"os"
	"path/filepath"

	"igor/internal/tools/remote"
)

// correrContador copia el CSV de la corriente a la
// carpeta de salida con el nombre que el brazo busca.
func correrContador(dirSalida, fuente string) error {
	datos, err := os.ReadFile(fuente)
	if err != nil {
		return fmt.Errorf("leer el CSV de la corriente: %w", err)
	}
	if len(datos) == 0 {
		return fmt.Errorf("el CSV de la corriente está vacío: %s", fuente)
	}
	if err := utilidades.AsegurarDirectorioPrivado(dirSalida); err != nil {
		return fmt.Errorf("crear la salida: %w", err)
	}
	ruta := filepath.Join(dirSalida, remote.NombreDatosCorriente)
	if err := escribirParte(dirSalida, ruta, datos); err != nil {
		return fmt.Errorf("escribir la copia: %w", err)
	}
	fmt.Println(ruta)
	return nil
}
