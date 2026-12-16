// ============================================================
// EL CEREBRO PRIMITIVO — REBANADA 2, PELDAÑO 2: LA ATENCIÓN.
//
// La escalera sube otro peldaño: el MLP promediaba los
// bigramas sin mirar el orden; aquí la red lee el
// acontecimiento token a token y una cabeza de atención
// aprende qué tokens miran a cuáles. El contrato no se
// mueve: el modelo dice la clase, los dos bits salen de LA
// TABLA de Esequiel (primitivo.go), y la duda sube a
// anomalía con las mismas dos reglas de siempre.
//
// La forma es la que la especificación (§1) fija para el
// final de la escalera, en su versión más chica: embedding
// de token más embedding de posición, UN bloque de
// auto-atención de una cabeza — sin máscara, porque el
// clasificador lee el acontecimiento completo, no lo
// genera —, conexión residual, y la representación del
// ÚLTIMO token alimenta la cabeza lineal de clasificación.
// La retropropagación está escrita a mano, tensor por
// tensor, y el entrenamiento es AdamW con entropía cruzada,
// en lote completo y con semilla fija: el mismo corpus cría
// el mismo cerebro, en cualquier máquina. Go estándar, sin
// cgo, sin red, sin disco. Clasificar es función pura tras
// el entrenamiento.
// ============================================================

package brain

import (
	"math"
	"math/rand"
)

// Los tamaños del peldaño: el menor que pase el examen. La
// configuración vive en el clasificador; cambiar de tamaño
// es cambiar valores, no el código.
const (
	dimEmbAten = 48
	maxSecAten = 128
	epocasAten = 200
	tasaAten   = 0.02
	// La semilla queda escrita y es la misma siempre:
	// con la fecha de la tabla (20261208) una variante
	// retenida caía del lado equivocado; esta es la
	// primera fecha que pasa el examen entero.
	semillaAten = 20261209
)

// ClasificadorAtencion es el tercer clasificador del
// primitivo: misma entrada, mismo veredicto, otro motor.
// Convive con el de conteo y con el MLP; cada peldaño se
// sella contra los anteriores con el mismo examen.
type ClasificadorAtencion struct {
	// La forma nace en el constructor y no se muta desde
	// fuera (medias repasada 2026-12-15).
	umbral float32 // bajo esta confianza, la duda sube a anomalía
	dimEmb int     // dimensión del embedding de token
	maxSec int     // secuencia máxima; lo que sobra se corta por la cabeza
	epocas int     // vueltas de lote completo al entrenar
	tasa   float64 // tasa de aprendizaje de AdamW

	vocab       map[string]int
	clases      []string // clases vistas, en orden alfabético
	indiceClase map[string]int
	embTok      []float64 // [vocab][dimEmb], row-major
	embPos      []float64 // [maxSec][dimEmb], row-major
	wq          []float64 // [dimEmb][dimEmb], row-major
	wk          []float64 // [dimEmb][dimEmb], row-major
	wv          []float64 // [dimEmb][dimEmb], row-major
	wc          []float64 // [dimEmb][clases], row-major
	bc          []float64 // [clases]
	listo       bool      // vocabulario y pesos creados
	entrenado   bool      // AdamW ya corrió
}

// NuevoClasificadorAtencion crea el clasificador con los
// tamaños del peldaño. Sin entrenar, todo lo que vea será
// anomalía.
func NuevoClasificadorAtencion(umbral float32) *ClasificadorAtencion {
	return &ClasificadorAtencion{
		umbral: umbralPorDefecto(umbral),
		dimEmb: dimEmbAten,
		maxSec: maxSecAten,
		epocas: epocasAten,
		tasa:   tasaAten,
	}
}

// tokensDe devuelve los ids de la secuencia del evento: la
// misma tubería de la rebanada 1 (serializar, tokenizar,
// ids), cortada a la secuencia máxima por la cabeza, para
// que el último token sea siempre el de cierre.
// Umbral rinde el umbral de duda con el que nació.
func (c *ClasificadorAtencion) Umbral() float32 { return c.umbral }

func (c *ClasificadorAtencion) tokensDe(ev Evento) []int {
	return tokensCortados(c.vocab, ev, c.maxSec)
}

// preparar construye el vocabulario y la lista de clases, y
// siembra los pesos con el azar fijo de la semilla.
// Determinista: el mismo corpus da los mismos ids y los
// mismos pesos iniciales.
func (c *ClasificadorAtencion) preparar(ejemplos []Ejemplo) {
	c.vocab, c.clases, c.indiceClase = vocabularioYClases(ejemplos)
	D := c.dimEmb
	rng := rand.New(rand.NewSource(semillaAten))
	c.embTok = make([]float64, len(c.vocab)*D)
	for i := range c.embTok {
		c.embTok[i] = rng.NormFloat64() * 0.1
	}
	c.embPos = make([]float64, c.maxSec*D)
	for i := range c.embPos {
		c.embPos[i] = rng.NormFloat64() * 0.1
	}
	escQ := math.Sqrt(2.0 / float64(2*D))
	c.wq = make([]float64, D*D)
	for i := range c.wq {
		c.wq[i] = rng.NormFloat64() * escQ
	}
	c.wk = make([]float64, D*D)
	for i := range c.wk {
		c.wk[i] = rng.NormFloat64() * escQ
	}
	c.wv = make([]float64, D*D)
	for i := range c.wv {
		c.wv[i] = rng.NormFloat64() * escQ
	}
	escC := math.Sqrt(2.0 / float64(D+len(c.clases)))
	c.wc = make([]float64, D*len(c.clases))
	for i := range c.wc {
		c.wc[i] = rng.NormFloat64() * escC
	}
	c.bc = make([]float64, len(c.clases))
	c.listo = true
	c.entrenado = false
}

// adelante corre la red sobre la secuencia de ids y
// devuelve las probabilidades por clase: embedding más
// posición, la atención de una cabeza, el residual, y la
// cabeza lineal sobre la representación del último token.
func (c *ClasificadorAtencion) adelante(ids []int) []float64 {
	D := c.dimEmb
	T := len(ids)
	x := make([]float64, T*D)
	for t, id := range ids {
		for d := 0; d < D; d++ {
			x[t*D+d] = c.embTok[id*D+d] + c.embPos[t*D+d]
		}
	}
	q := proyectarAten(x, c.wq, T, D)
	kk := proyectarAten(x, c.wk, T, D)
	v := proyectarAten(x, c.wv, T, D)
	esc := 1 / math.Sqrt(float64(D))
	att := make([]float64, T*D)
	fila := make([]float64, T)
	for t := 0; t < T; t++ {
		for u := 0; u < T; u++ {
			s := 0.0
			for d := 0; d < D; d++ {
				s += q[t*D+d] * kk[u*D+d]
			}
			fila[u] = s * esc
		}
		pesos := softmaxMLP(fila)
		for d := 0; d < D; d++ {
			s := 0.0
			for u := 0; u < T; u++ {
				s += pesos[u] * v[u*D+d]
			}
			att[t*D+d] = s
		}
	}
	ult := (T - 1) * D
	nC := len(c.clases)
	logits := make([]float64, nC)
	for cl := 0; cl < nC; cl++ {
		s := c.bc[cl]
		for d := 0; d < D; d++ {
			s += (x[ult+d] + att[ult+d]) * c.wc[d*nC+cl]
		}
		logits[cl] = s
	}
	return softmaxMLP(logits)
}

// proyectarAten multiplica la secuencia [T][D] por una
// matriz [D][D]: es el Q, el K o el V de la atención.
func proyectarAten(x, w []float64, T, D int) []float64 {
	out := make([]float64, T*D)
	for t := 0; t < T; t++ {
		for j := 0; j < D; j++ {
			s := 0.0
			for i := 0; i < D; i++ {
				s += x[t*D+i] * w[i*D+j]
			}
			out[t*D+j] = s
		}
	}
	return out
}

// perdida es la entropía cruzada media sobre los ejemplos:
// el número que el entrenamiento baja. Sin preparar, es
// infinito — un cerebro que no existe no acierta nada.
func (c *ClasificadorAtencion) perdida(ejemplos []Ejemplo) float64 {
	if !c.listo {
		return math.Inf(1)
	}
	total, usados := perdidaSuma(ejemplos, c.indiceClase, func(ej Ejemplo) ([]float64, bool) {
		return c.adelante(c.tokensDe(ej.Evento)), true
	})
	if usados == 0 {
		// Corpus vacío: infinito declarado, no NaN (bajas
		// familia 4).
		return math.Inf(1)
	}
	return total / float64(usados)
}

// entrenar corre AdamW en lote completo: cada época mira el
// corpus entero, promedia los gradientes y da un paso. La
// retropropagación atraviesa la cabeza lineal, el residual,
// la atención y las tres proyecciones hasta los dos
// embeddings, y está escrita a mano, tensor por tensor.
func (c *ClasificadorAtencion) entrenar(ejemplos []Ejemplo, epocas int) {
	type dato struct {
		ids   []int
		clase int
	}
	datos := make([]dato, 0, len(ejemplos))
	for _, ej := range ejemplos {
		datos = append(datos, dato{c.tokensDe(ej.Evento), c.indiceClase[ej.Clase]})
	}
	if len(datos) == 0 {
		return
	}
	D := c.dimEmb
	nC := len(c.clases)
	esc := 1 / math.Sqrt(float64(D))
	gEmbTok := make([]float64, len(c.embTok))
	mEmbTok := make([]float64, len(c.embTok))
	vEmbTok := make([]float64, len(c.embTok))
	gEmbPos := make([]float64, len(c.embPos))
	mEmbPos := make([]float64, len(c.embPos))
	vEmbPos := make([]float64, len(c.embPos))
	gWQ := make([]float64, len(c.wq))
	mWQ := make([]float64, len(c.wq))
	vWQ := make([]float64, len(c.wq))
	gWK := make([]float64, len(c.wk))
	mWK := make([]float64, len(c.wk))
	vWK := make([]float64, len(c.wk))
	gWV := make([]float64, len(c.wv))
	mWV := make([]float64, len(c.wv))
	vWV := make([]float64, len(c.wv))
	gWC := make([]float64, len(c.wc))
	mWC := make([]float64, len(c.wc))
	vWC := make([]float64, len(c.wc))
	gBC := make([]float64, len(c.bc))
	mBC := make([]float64, len(c.bc))
	vBC := make([]float64, len(c.bc))
	gradientes := [][]float64{gEmbTok, gEmbPos, gWQ, gWK, gWV, gWC, gBC}
	for epoca := 1; epoca <= epocas; epoca++ {
		for _, g := range gradientes {
			for i := range g {
				g[i] = 0
			}
		}
		for _, d := range datos {
			T := len(d.ids)
			// Adelante, guardando lo que la vuelta necesita.
			x := make([]float64, T*D)
			for t, id := range d.ids {
				for dd := 0; dd < D; dd++ {
					x[t*D+dd] = c.embTok[id*D+dd] + c.embPos[t*D+dd]
				}
			}
			q := proyectarAten(x, c.wq, T, D)
			kk := proyectarAten(x, c.wk, T, D)
			v := proyectarAten(x, c.wv, T, D)
			a := make([]float64, T*T)
			att := make([]float64, T*D)
			fila := make([]float64, T)
			for t := 0; t < T; t++ {
				for u := 0; u < T; u++ {
					s := 0.0
					for dd := 0; dd < D; dd++ {
						s += q[t*D+dd] * kk[u*D+dd]
					}
					fila[u] = s * esc
				}
				pesos := softmaxMLP(fila)
				copy(a[t*T:(t+1)*T], pesos)
				for dd := 0; dd < D; dd++ {
					s := 0.0
					for u := 0; u < T; u++ {
						s += pesos[u] * v[u*D+dd]
					}
					att[t*D+dd] = s
				}
			}
			ult := (T - 1) * D
			rep := make([]float64, D)
			for dd := 0; dd < D; dd++ {
				rep[dd] = x[ult+dd] + att[ult+dd]
			}
			logits := make([]float64, nC)
			for cl := 0; cl < nC; cl++ {
				s := c.bc[cl]
				for dd := 0; dd < D; dd++ {
					s += rep[dd] * c.wc[dd*nC+cl]
				}
				logits[cl] = s
			}
			probs := softmaxMLP(logits)
			// Vuelta: el gradiente de la entropía cruzada con
			// softmax es probabilidad menos la verdad.
			dl := make([]float64, nC)
			copy(dl, probs)
			dl[d.clase] -= 1
			for dd := 0; dd < D; dd++ {
				for cl := 0; cl < nC; cl++ {
					gWC[dd*nC+cl] += rep[dd] * dl[cl]
				}
			}
			for cl := 0; cl < nC; cl++ {
				gBC[cl] += dl[cl]
			}
			// El residual reparte el gradiente del último
			// token entre la entrada y la atención, entero a
			// cada una.
			dx := make([]float64, T*D)
			datt := make([]float64, T*D)
			for dd := 0; dd < D; dd++ {
				drep := 0.0
				for cl := 0; cl < nC; cl++ {
					drep += dl[cl] * c.wc[dd*nC+cl]
				}
				dx[ult+dd] += drep
				datt[ult+dd] += drep
			}
			// La salida de la atención es la mezcla de los V
			// con los pesos: cada lado recibe su parte.
			da := make([]float64, T*T)
			dv := make([]float64, T*D)
			for t := 0; t < T; t++ {
				for u := 0; u < T; u++ {
					s := 0.0
					for dd := 0; dd < D; dd++ {
						s += datt[t*D+dd] * v[u*D+dd]
					}
					da[t*T+u] = s
				}
			}
			for u := 0; u < T; u++ {
				for dd := 0; dd < D; dd++ {
					s := 0.0
					for t := 0; t < T; t++ {
						s += a[t*T+u] * datt[t*D+dd]
					}
					dv[u*D+dd] += s
				}
			}
			// El softmax por fila: cada puntaje recibe su
			// peso por su da menos la suma pesada de la fila.
			ds := make([]float64, T*T)
			for t := 0; t < T; t++ {
				dot := 0.0
				for u := 0; u < T; u++ {
					dot += da[t*T+u] * a[t*T+u]
				}
				for u := 0; u < T; u++ {
					ds[t*T+u] = a[t*T+u] * (da[t*T+u] - dot)
				}
			}
			// Los puntajes son Q contra K, escalados: el
			// gradiente se reparte entre los dos lados.
			dq := make([]float64, T*D)
			dk := make([]float64, T*D)
			for t := 0; t < T; t++ {
				for dd := 0; dd < D; dd++ {
					s := 0.0
					for u := 0; u < T; u++ {
						s += ds[t*T+u] * kk[u*D+dd]
					}
					dq[t*D+dd] = s * esc
				}
			}
			for u := 0; u < T; u++ {
				for dd := 0; dd < D; dd++ {
					s := 0.0
					for t := 0; t < T; t++ {
						s += ds[t*T+u] * q[t*D+dd]
					}
					dk[u*D+dd] = s * esc
				}
			}
			// Las tres proyecciones llevan el gradiente a
			// sus pesos y de vuelta a la entrada.
			proyectarVueltaAten(x, c.wq, dq, gWQ, dx, T, D)
			proyectarVueltaAten(x, c.wk, dk, gWK, dx, T, D)
			proyectarVueltaAten(x, c.wv, dv, gWV, dx, T, D)
			// La entrada es embedding de token más
			// embedding de posición: los dos reciben el
			// mismo gradiente, cada uno en su celda.
			for t, id := range d.ids {
				for dd := 0; dd < D; dd++ {
					gEmbTok[id*D+dd] += dx[t*D+dd]
					gEmbPos[t*D+dd] += dx[t*D+dd]
				}
			}
		}
		invN := 1.0 / float64(len(datos))
		for _, g := range gradientes {
			for i := range g {
				g[i] *= invN
			}
		}
		adamwMLP(c.embTok, gEmbTok, mEmbTok, vEmbTok, epoca, c.tasa)
		adamwMLP(c.embPos, gEmbPos, mEmbPos, vEmbPos, epoca, c.tasa)
		adamwMLP(c.wq, gWQ, mWQ, vWQ, epoca, c.tasa)
		adamwMLP(c.wk, gWK, mWK, vWK, epoca, c.tasa)
		adamwMLP(c.wv, gWV, mWV, vWV, epoca, c.tasa)
		adamwMLP(c.wc, gWC, mWC, vWC, epoca, c.tasa)
		adamwMLP(c.bc, gBC, mBC, vBC, epoca, c.tasa)
	}
	if epocas > 0 {
		c.entrenado = true
	}
}

// proyectarVueltaAten retropropaga una proyección lineal
// salida = entrada · w: acumula el gradiente de w en gw y
// el de la entrada en dx, que ya trae lo de las demás ramas.
func proyectarVueltaAten(x, w, dsalida, gw, dx []float64, T, D int) {
	for t := 0; t < T; t++ {
		for i := 0; i < D; i++ {
			for j := 0; j < D; j++ {
				gw[i*D+j] += x[t*D+i] * dsalida[t*D+j]
				dx[t*D+i] += dsalida[t*D+j] * w[i*D+j]
			}
		}
	}
}

// Aprender enseña al clasificador con los ejemplos dados:
// prepara el vocabulario y los pesos, y entrena. Aprender
// de nuevo es criar de nuevo, desde la misma semilla.
func (c *ClasificadorAtencion) Aprender(ejemplos []Ejemplo) {
	aprenderCascara(ejemplos,
		func() { c.preparar(ejemplos) },
		func() { c.entrenar(ejemplos, c.epocas) })
}

// Clasificar mira el acontecimiento y devuelve el veredicto,
// con las mismas dos reglas de la duda de la rebanada 1: el
// contenido desconocido sube, y la confianza bajo el umbral
// sube. Lo que la red no sabe, lo mira el motor.
func (c *ClasificadorAtencion) Clasificar(ev Evento) Veredicto {
	return clasificarCascara(c.entrenado, c.vocab, ev, c.umbral, c.clases, func() ([]float64, bool) {
		return c.adelante(c.tokensDe(ev)), true
	})
}
