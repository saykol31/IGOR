// El banco de acuses: frases fijas de PERSONALITY para el
// patrón de los dos carriles. El acuse sale al instante, sin
// modelo (0 tokens); la respuesta se genera por el otro carril.
package communication

import (
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
	"sync"
)

// marcaProcedencia es la marca al final de una frase del banco
// ([L — ...] literal, [R — ...] registro): es metadato del
// archivo, NO se dice. Se corta al leer.
var marcaProcedencia = regexp.MustCompile(`\s*\[[LR][^\]]*\]\s*$`)

// BancoAcuses es el banco leído de memory/acuses_igor.txt:
// secciones de frases cortas (recibo, en-proceso, sin-resultado,
// entrega, peligro). La rotación nunca repite la última frase
// dicha de una sección, para que Igor no suene a disco rayado.
type BancoAcuses struct {
	mu        sync.Mutex
	secciones map[string][]string
	ultimas   map[string]string
}

// CargarBancoAcuses lee el banco de la ruta dada. Si el archivo
// no está o no se puede leer, devuelve nil: sin banco no hay
// acuses y el patrón de los dos carriles queda apagado — el
// hueco lo declara el arranque, no esta lectura.
func CargarBancoAcuses(ruta string) *BancoAcuses {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil
	}
	b := &BancoAcuses{
		secciones: map[string][]string{},
		ultimas:   map[string]string{},
	}
	seccion := ""
	for _, linea := range strings.Split(string(datos), "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		if strings.HasPrefix(linea, "[") && strings.HasSuffix(linea, "]") {
			seccion = strings.TrimSpace(linea[1 : len(linea)-1])
			continue
		}
		if seccion == "" {
			continue
		}
		if frase := marcaProcedencia.ReplaceAllString(linea, ""); frase != "" {
			b.secciones[seccion] = append(b.secciones[seccion], frase)
		}
	}
	if len(b.secciones) == 0 {
		return nil
	}
	return b
}

// Total cuenta las frases de todas las secciones.
func (b *BancoAcuses) Total() int {
	if b == nil {
		return 0
	}
	n := 0
	for _, frases := range b.secciones {
		n += len(frases)
	}
	return n
}

// Decir sortea una frase de la sección, sin repetir la última
// dicha de esa sección (si la sección tiene más de una). Banco
// nil o sección vacía: cadena vacía — el que llama sigue sin
// acuse, como si el patrón no existiera.
func (b *BancoAcuses) Decir(seccion string) string {
	if b == nil {
		return ""
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	frases := b.secciones[seccion]
	if len(frases) == 0 {
		return ""
	}
	frase := frases[rand.IntN(len(frases))]
	for len(frases) > 1 && frase == b.ultimas[seccion] {
		frase = frases[rand.IntN(len(frases))]
	}
	b.ultimas[seccion] = frase
	return frase
}
