// ============================================================
// LA CÁSCARA COMÚN DEL PRIMITIVO — REBANADA HELPERS 2.
//
// MLP, atención y transformer son tres motores con el mismo
// contrato: umbral por defecto, vocabulario y clases del
// corpus, aprender solo con ejemplos, la duda que sube a
// anomalía y el veredicto que sale de LA TABLA. Eso vive
// aquí una sola vez. La matemática de cada peldaño —
// adelante, gradientes, AdamW — no se toca: cada archivo
// conserva la suya y pasa sus probabilidades a la cáscara.
// ============================================================

package brain

import (
	"math"
	"sort"
)

// umbralPorDefecto: sin umbral declarado, la mitad. Bajo esa
// confianza la duda sube a anomalía en los tres peldaños.
func umbralPorDefecto(umbral float32) float32 {
	// NaN/Inf o fuera de (0,1] no es un umbral: la duda
	// no puede quedar desactivada por un número roto.
	if math.IsNaN(float64(umbral)) || math.IsInf(float64(umbral), 0) || umbral <= 0 || umbral > 1 {
		return 0.5
	}
	return umbral
}

// finito64: ni NaN ni infinito entran como dato.
func finito64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// vocabularioYClases construye del corpus el vocabulario de
// tokens, la lista de clases en orden alfabético y su
// índice. Determinista: el mismo corpus da lo mismo.
func vocabularioYClases(ejemplos []Ejemplo) (map[string]int, []string, map[string]int) {
	corpus := make([]string, 0, len(ejemplos))
	for _, ej := range ejemplos {
		corpus = append(corpus, Serializar(ej.Evento))
	}
	vocab := NuevoVocabulario(corpus)
	vistas := map[string]bool{}
	var clases []string
	for _, ej := range ejemplos {
		if !vistas[ej.Clase] {
			vistas[ej.Clase] = true
			clases = append(clases, ej.Clase)
		}
	}
	sort.Strings(clases)
	indiceClase := map[string]int{}
	for i, cl := range clases {
		indiceClase[cl] = i
	}
	return vocab, clases, indiceClase
}

// tokensCortados es la tubería de la rebanada 1 (serializar,
// tokenizar, ids) cortada a la secuencia máxima conservando
// el SOBRE (tipo, origen, campos) al principio y la cola
// del texto con su cierre: cortar por la cabeza perdía de
// qué hecho se hablaba.
func tokensCortados(vocab map[string]int, ev Evento, maxSec int) []int {
	ids := IDs(vocab, Tokenizar(Serializar(ev)))
	if maxSec <= 0 || len(ids) <= maxSec {
		return ids
	}
	sobre := IDs(vocab, Tokenizar(Serializar(Evento{Tipo: ev.Tipo, Origen: ev.Origen, Campos: ev.Campos})))
	sobre = sobre[:len(sobre)-1] // sin <fin>: el cierre va al final
	if len(sobre) >= maxSec {
		return append(sobre[:maxSec-1], vocab[TokenFin])
	}
	cola := ids[len(ids)-(maxSec-len(sobre)):]
	return append(sobre, cola...)
}

// aprenderCascara es la guarda común de Aprender: sin
// ejemplos no se aprende nada; con ejemplos, preparar y
// entrenar, en ese orden. Aprender de nuevo es criar de
// nuevo, desde la misma semilla de cada peldaño.
func aprenderCascara(ejemplos []Ejemplo, preparar, entrenar func()) {
	if len(ejemplos) == 0 {
		return
	}
	preparar()
	entrenar()
}

// perdidaSuma suma la entropía cruzada de los ejemplos que
// el peldaño puede mirar (probsDe dice si puede y con qué
// probabilidades) y cuenta cuántos usó. El divisor lo pone
// cada peldaño, porque no todos dividen igual.
func perdidaSuma(ejemplos []Ejemplo, indiceClase map[string]int, probsDe func(Ejemplo) ([]float64, bool)) (float64, int) {
	total := 0.0
	usados := 0
	for _, ej := range ejemplos {
		probs, ok := probsDe(ej)
		if !ok {
			continue
		}
		idx, conocida := indiceClase[ej.Clase]
		if !conocida || idx >= len(probs) {
			// Clase que el peldaño no conoce: pérdida
			// máxima, no la de la clase cero disfrazada.
			total += -math.Log(1e-12)
			usados++
			continue
		}
		p := probs[idx]
		if !finito64(p) || p < 1e-12 {
			p = 1e-12
		}
		if p > 1 {
			p = 1
		}
		total += -math.Log(p)
		usados++
	}
	return total, usados
}

// veredictoAnomalia: la duda sube y lo mira el motor, con
// los bits que LA TABLA manda para la anomalía.
func veredictoAnomalia(conf float32) Veredicto {
	f := laTabla[ClaseAnomalia]
	return Veredicto{Clase: ClaseAnomalia, Avisa: f.Avisa, Motor: f.Motor, Confianza: conf}
}

// clasificarCascara es el veredicto común con las dos reglas
// de la duda de la rebanada 1: sin entrenar, anomalía; el
// contenido desconocido sube; la confianza bajo el umbral
// sube. probsDe trae las probabilidades del peldaño, o
// false si no tiene qué mirar (anomalía con confianza 0).
func clasificarCascara(entrenado bool, vocab map[string]int, ev Evento, umbral float32, clases []string, probsDe func() ([]float64, bool)) Veredicto {
	if !entrenado {
		return veredictoAnomalia(0)
	}
	if fraccion := fraccionDesconocida(vocab, ev.Texto); fraccion > 0.5 {
		return veredictoAnomalia(float32(1 - fraccion))
	}
	probs, ok := probsDe()
	if !ok {
		return veredictoAnomalia(0)
	}
	ganadora := 0
	for cl := 1; cl < len(probs); cl++ {
		if probs[cl] > probs[ganadora] {
			ganadora = cl
		}
	}
	confianza := float32(probs[ganadora])
	// El umbral se normaliza al usarlo: un NaN que llegue
	// por cualquier vía no desactiva la duda (medias
	// repasada 2026-12-15).
	if !finito64(probs[ganadora]) || confianza < umbralPorDefecto(umbral) {
		// Confianza NaN/Inf: la duda sube, con 0 finito.
		return veredictoAnomalia(0)
	}
	clase := clases[ganadora]
	fila, ok := laTabla[clase]
	if !ok {
		return veredictoAnomalia(confianza)
	}
	return Veredicto{Clase: clase, Avisa: fila.Avisa, Motor: fila.Motor, Confianza: confianza}
}
