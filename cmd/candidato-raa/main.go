// Puerta Gen 3 RAA rebanada 7: dictamina si hay material de
// campo suficiente para entrenar un LoRA candidato, con el
// examen histórico retenido. Solo lee el libro; no entrena,
// no instala, no autoriza. Instalar exige fallo de Esequiel.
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
	flag.Parse()
	dictamen, err := behavior.DictaminarCandidatoRAA(*libro)
	if err != nil {
		fmt.Fprintln(os.Stderr, "candidato RAA:", err)
		os.Exit(1)
	}
	salida, err := json.MarshalIndent(dictamen, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "dictamen:", err)
		os.Exit(1)
	}
	fmt.Println(string(salida))
}
