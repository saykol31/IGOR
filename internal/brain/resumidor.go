// El resumidor de la ventana (B-01): lo que no cabe en su
// región se resume, no se corta — la ley de la ventana.
package brain

import (
	"context"
	"strings"
	"time"
)

// ResumidorConCerebro crea el resumidor de la arena a partir
// de un cerebro: le pide el resumen como una petición más,
// con el techo de la región como tope de salida y dos minutos
// de plazo. Sin cerebro (modo script) devuelve nil: la arena
// recorta con marca, y el corte se declara — nunca se
// disfraza de resumen.
func ResumidorConCerebro(cerebro Cerebro) func(texto string, techoTokens int) string {
	if cerebro == nil {
		return nil
	}
	return func(texto string, techoTokens int) string {
		ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancelar()
		resp, err := cerebro.Pensar(ctx, Peticion{
			Sistema:   "Resume el texto que sigue, en español y en menos espacio. Conserva todos los datos concretos: números, nombres, fechas y decisiones. Pierde solo lo accesorio. Devuelve solo el resumen, sin preámbulo.",
			Mensajes:  []Mensaje{{Papel: "user", Contenido: texto}},
			MaxTokens: techoTokens,
		})
		if err != nil {
			return ""
		}
		return strings.TrimSpace(resp.Texto)
	}
}
