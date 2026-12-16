// Exportador RAA rebanada 6: consolida el libro contable en
// dataset A/B/C + manifiesto. Solo lee el libro; no toca
// conducta, pesos ni autorizaciones.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"igor/internal/behavior"
)

func main() {
	libro := flag.String("libro", behavior.RutaLibro(), "ruta del libro contable RAA")
	salida := flag.String("salida", behavior.RutaExportacionRAA(), "directorio de exportación")
	flag.Parse()
	manifiesto, err := behavior.ExportarConsolidacion(*libro, *salida)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exportar RAA:", err)
		os.Exit(1)
	}
	salidaJSON, err := json.MarshalIndent(manifiesto, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "manifiesto:", err)
		os.Exit(1)
	}
	fmt.Println(string(salidaJSON))
}
