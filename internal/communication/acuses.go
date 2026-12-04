// El banco de acuses: frases fijas de PERSONALITY para el
// patrón de los dos carriles. El acuse sale al instante, sin
// modelo (0 tokens); la respuesta se genera por el otro carril.
package communication

import (
	"math/rand/v2"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// marcaProcedencia es la marca al final de una frase del banco
// ([L — ...] literal, [R — ...] registro): es metadato del
// archivo, NO se dice. Se corta al leer.
var marcaProcedencia = regexp.MustCompile(`\s*\[[LR][^\]]*\]\s*$`)

// marcaBanda es la banda horaria de una frase de saludo
// ([h:5-12]): la frase solo es elegible dentro de su banda, según
// el reloj de la computadora — un «buenos días» no sale a
// medianoche. La banda puede cruzar la medianoche ([h:20-5]).
// Es metadato del archivo, NO se dice. Se corta al leer.
var marcaBanda = regexp.MustCompile(`\s*\[h:(\d{1,2})-(\d{1,2})\]\s*$`)

// fraseAcuse es una frase del banco con su banda horaria (si la
// lleva): sin banda, siempre es elegible.
type fraseAcuse struct {
	texto   string
	desde   int
	hasta   int
	acotada bool
}

// enBanda dice si la hora cae en la banda de la frase; la banda
// que cruza la medianoche (desde > hasta) cubre los dos lados.
func (f fraseAcuse) enBanda(hora int) bool {
	if !f.acotada {
		return true
	}
	if f.desde <= f.hasta {
		return hora >= f.desde && hora < f.hasta
	}
	return hora >= f.desde || hora < f.hasta
}

// BancoAcuses es el banco leído de memory/acuses_igor.txt:
// secciones de frases cortas (recibo, en-proceso, sin-resultado,
// entrega, peligro). La rotación nunca repite la última frase
// dicha de una sección, para que Igor no suene a disco rayado.
type BancoAcuses struct {
	mu        sync.Mutex
	secciones map[string][]fraseAcuse
	ultimas   map[string]string
	ahora     func() time.Time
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
		secciones: map[string][]fraseAcuse{},
		ultimas:   map[string]string{},
		ahora:     time.Now,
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
		frase := marcaProcedencia.ReplaceAllString(linea, "")
		f := fraseAcuse{texto: frase}
		if m := marcaBanda.FindStringSubmatch(frase); m != nil {
			desde, errD := strconv.Atoi(m[1])
			hasta, errH := strconv.Atoi(m[2])
			if errD == nil && errH == nil && desde >= 0 && desde <= 23 && hasta >= 0 && hasta <= 24 {
				f.desde, f.hasta, f.acotada = desde, hasta, true
				f.texto = marcaBanda.ReplaceAllString(frase, "")
			}
		}
		if f.texto != "" {
			b.secciones[seccion] = append(b.secciones[seccion], f)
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

// Decir sortea una frase de la sección entre las elegibles a
// esta hora (las acotadas por banda solo dentro de la suya), sin
// repetir la última dicha de esa sección (si hay más de una
// elegible). Banco nil, sección vacía o ninguna elegible a esta
// hora: cadena vacía — el que llama sigue sin acuse, como si el
// patrón no existiera.
func (b *BancoAcuses) Decir(seccion string) string {
	if b == nil {
		return ""
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	hora := b.ahora().Hour()
	var frases []string
	for _, f := range b.secciones[seccion] {
		if f.enBanda(hora) {
			frases = append(frases, f.texto)
		}
	}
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
