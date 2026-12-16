// ============================================================
// CLASIFICADOR DE INTENCIÓN DEL MINI — REBANADA 2 (2026-12-14).
// Naive Bayes de palabras y bigramas entrenado con el corpus
// de intención (robadas + partes + órdenes + emergencias).
// Solo anota en sombra: NO activa ruta sin fallo de Esequiel.
// Modelo: IGOR_INTENCION_MODELO o /Igor/primitivo/intencion.json
// ============================================================
package brain

import (
	"encoding/json"
	"math"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

type modeloIntencion struct {
	Clases   []string                      `json:"clases"`
	LogPrior map[string]float64            `json:"log_prior"`
	LogProb  map[string]map[string]float64 `json:"log_prob"`
	Default  map[string]float64            `json:"default"`
}

var (
	// El mini se recarga cuando su archivo nace o cambia
	// (medias repasada 2026-12-15): con sync.Once, un
	// modelo ausente al primer uso — o reentrenado en
	// disco — no se veía hasta reiniciar el proceso.
	miniMu     sync.Mutex
	miniModel  *modeloIntencion
	miniVocab  map[string]bool
	miniRuta   string
	miniMarca  time.Time
	miniTamano int64
	miniVisto  bool // ya se miró esta ruta con esta marca
	reToken    = regexp.MustCompile(`[a-zñ0-9]+`)
)

// modeloMini rinde el modelo vigente, recargándolo si el
// archivo cambió desde la última mirada.
func modeloMini() (*modeloIntencion, map[string]bool) {
	ruta := os.Getenv("IGOR_INTENCION_MODELO")
	if ruta == "" {
		ruta = "/Igor/primitivo/intencion.json"
	}
	miniMu.Lock()
	defer miniMu.Unlock()
	info, err := os.Stat(ruta)
	if err != nil {
		// Sin archivo no hay modelo; si nace luego, la
		// próxima mirada lo carga.
		miniModel, miniVocab, miniVisto = nil, nil, false
		miniRuta = ruta
		return nil, nil
	}
	if miniVisto && miniRuta == ruta &&
		info.ModTime().Equal(miniMarca) && info.Size() == miniTamano {
		return miniModel, miniVocab
	}
	modelo, vocab := cargarMini(ruta)
	if modelo == nil {
		// Leído a mitad de escritura (o ilegible): el «sin
		// modelo» no se cachea por marca y tamaño — cuando
		// el archivo se complete, la próxima mirada lo
		// carga aunque marca y tamaño coincidan (familia 8).
		miniModel, miniVocab, miniVisto = nil, nil, false
		miniRuta = ruta
		return nil, nil
	}
	miniRuta, miniMarca, miniTamano, miniVisto = ruta, info.ModTime(), info.Size(), true
	miniModel, miniVocab = modelo, vocab
	return miniModel, miniVocab
}

// olvidarMini borra lo cargado: las pruebas parten de cero.
func olvidarMini() {
	miniMu.Lock()
	defer miniMu.Unlock()
	miniModel, miniVocab, miniVisto = nil, nil, false
	miniRuta, miniMarca, miniTamano = "", time.Time{}, 0
}

func cargarMini(ruta string) (*modeloIntencion, map[string]bool) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil, nil
	}
	var m modeloIntencion
	if json.Unmarshal(b, &m) != nil || len(m.Clases) == 0 {
		return nil, nil
	}
	// Log-priors/probs son logaritmos de probabilidades:
	// finitos, no positivos y sin magnitudes absurdas.
	logValido := func(v float64) bool {
		return !math.IsNaN(v) && !math.IsInf(v, 0) && v <= 0 && v >= -1e6
	}
	for _, c := range m.Clases {
		if !logValido(m.LogPrior[c]) || !logValido(m.Default[c]) {
			return nil, nil
		}
		for _, v := range m.LogProb[c] {
			if !logValido(v) {
				return nil, nil
			}
		}
	}
	vocab := map[string]bool{}
	for _, probs := range m.LogProb {
		for t := range probs {
			vocab[t] = true
		}
	}
	return &m, vocab
}

func sinAcentos(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		}
		if unicode.IsPrint(r) {
			b.WriteRune(r)
		} else {
			// Un salto de línea separa palabras, no las pega
			// (bajas familia 4).
			b.WriteRune(' ')
		}
	}
	return b.String()
}

func rasgosIntencion(texto string) []string {
	s := sinAcentos(texto)
	toks := reToken.FindAllString(s, -1)
	feats := append([]string{}, toks...)
	for i := 0; i+1 < len(toks); i++ {
		feats = append(feats, toks[i]+" "+toks[i+1])
	}
	if strings.Contains(s, "?") {
		feats = append(feats, "__pregunta")
	}
	if len(toks) > 0 {
		feats = append(feats, "__ini_"+toks[0])
	}
	if len(toks) >= 8 {
		feats = append(feats, "__larga")
	}
	return feats
}

// ClasificarIntencionMini devuelve clase y confianza del mini
// entrenado; ok=false si el modelo no está (la sombra sigue
// con reglas y nada cambia).
func ClasificarIntencionMini(texto string) (clase string, confianza float32, ok bool) {
	modelo, vocab := modeloMini()
	if modelo == nil {
		return "", 0, false
	}
	feats := rasgosIntencion(texto)
	scores := map[string]float64{}
	best, bestScore := "", math.Inf(-1)
	for _, c := range modelo.Clases {
		sc := modelo.LogPrior[c]
		for _, t := range feats {
			if !vocab[t] {
				continue
			}
			if v, existe := modelo.LogProb[c][t]; existe {
				sc += v
			} else {
				sc += modelo.Default[c]
			}
		}
		scores[c] = sc
		if sc > bestScore {
			best, bestScore = c, sc
		}
	}
	z := 0.0
	for _, sc := range scores {
		z += math.Exp(sc - bestScore)
	}
	conf := 1.0 / z
	if best == "" || math.IsNaN(conf) || math.IsInf(conf, 0) || conf < 0 || conf > 1 {
		return "", 0, false
	}
	return best, float32(conf), true
}
