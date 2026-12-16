// ============================================================
// EL CEREBRO PRIMITIVO — REBANADA 2, PELDAÑO 1: EL MLP.
//
// La escalera de Karpathy sube un peldaño: donde la rebanada
// 1 contaba bigramas, aquí una red chica APRENDE los pesos de
// esos mismos bigramas. El contrato no se mueve: el modelo
// dice la clase, los dos bits salen de LA TABLA de Esequiel
// (primitivo.go), y la duda sube a anomalía con las mismas
// dos reglas de la rebanada 1.
//
// La red es una bolsa neuronal de bigramas: embedding por
// bigrama, promedio de los bigramas conocidos del evento,
// una capa oculta con tanh y una cabeza lineal con softmax.
// Entrena con AdamW y entropía cruzada, en lote completo,
// con semilla fija: el mismo corpus cría el mismo cerebro,
// en cualquier máquina. Go estándar, sin cgo, sin red, sin
// disco. Clasificar es función pura tras el entrenamiento.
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
	dimEmbMLP  = 32
	ocultasMLP = 64
	epocasMLP  = 400
	tasaMLP    = 0.02
	// La semilla es la fecha de la tabla de Esequiel: el
	// azar inicial también queda escrito y es el mismo
	// siempre.
	semillaMLP     = 20261208
	decaimientoMLP = 0.001
)

// ClasificadorMLP es el segundo clasificador del primitivo:
// misma entrada, mismo veredicto, otro motor. Convive con el
// de conteo de la rebanada 1; cada peldaño se sella contra
// el anterior con el mismo examen.
type ClasificadorMLP struct {
	// La forma nace en el constructor y no se muta desde
	// fuera (medias repasada 2026-12-15): un umbral NaN a
	// mano o unas dimensiones cambiadas tras entrenar
	// rompían el clasificador sin decirlo.
	umbral  float32 // bajo esta confianza, la duda sube a anomalía
	dimEmb  int     // dimensión del embedding por bigrama
	ocultas int     // unidades de la capa oculta
	epocas  int     // vueltas de lote completo al entrenar
	tasa    float64 // tasa de aprendizaje de AdamW

	vocab       map[string]int
	bigramas    map[[2]int]int // bigrama de tokens -> id de embedding
	clases      []string       // clases vistas, en orden alfabético
	indiceClase map[string]int
	emb         []float64 // [bigramas][dimEmb], row-major
	w1          []float64 // [dimEmb][ocultas], row-major
	b1          []float64 // [ocultas]
	w2          []float64 // [ocultas][clases], row-major
	b2          []float64 // [clases]
	listo       bool      // vocabulario y pesos creados
	entrenado   bool      // AdamW ya corrió
}

// NuevoClasificadorMLP crea el clasificador con los tamaños
// del peldaño. Sin entrenar, todo lo que vea será anomalía.
func NuevoClasificadorMLP(umbral float32) *ClasificadorMLP {
	return &ClasificadorMLP{
		umbral:  umbralPorDefecto(umbral),
		dimEmb:  dimEmbMLP,
		ocultas: ocultasMLP,
		epocas:  epocasMLP,
		tasa:    tasaMLP,
	}
}

// bigramasDe devuelve los ids de embedding de los bigramas
// CONOCIDOS del evento, en orden y con repeticiones: es la
// misma tubería de la rebanada 1 (serializar, tokenizar,
// ids) y al final se queda solo con lo que el corpus enseñó.
// Umbral rinde el umbral de duda con el que nació.
func (c *ClasificadorMLP) Umbral() float32 { return c.umbral }

func (c *ClasificadorMLP) bigramasDe(ev Evento) []int {
	ids := IDs(c.vocab, Tokenizar(Serializar(ev)))
	var res []int
	for i := 0; i+1 < len(ids); i++ {
		if id, ok := c.bigramas[[2]int{ids[i], ids[i+1]}]; ok {
			res = append(res, id)
		}
	}
	return res
}

// preparar construye el vocabulario de tokens, el de
// bigramas y la lista de clases, y siembra los pesos con el
// azar fijo de la semilla. Determinista: el mismo corpus da
// los mismos ids y los mismos pesos iniciales.
func (c *ClasificadorMLP) preparar(ejemplos []Ejemplo) {
	c.vocab, c.clases, c.indiceClase = vocabularioYClases(ejemplos)
	c.bigramas = map[[2]int]int{}
	for _, ej := range ejemplos {
		ids := IDs(c.vocab, Tokenizar(Serializar(ej.Evento)))
		for i := 0; i+1 < len(ids); i++ {
			bg := [2]int{ids[i], ids[i+1]}
			if _, ok := c.bigramas[bg]; !ok {
				c.bigramas[bg] = len(c.bigramas)
			}
		}
	}
	rng := rand.New(rand.NewSource(semillaMLP))
	c.emb = make([]float64, len(c.bigramas)*c.dimEmb)
	for i := range c.emb {
		c.emb[i] = rng.NormFloat64() * 0.1
	}
	esc1 := math.Sqrt(2.0 / float64(c.dimEmb+c.ocultas))
	c.w1 = make([]float64, c.dimEmb*c.ocultas)
	for i := range c.w1 {
		c.w1[i] = rng.NormFloat64() * esc1
	}
	c.b1 = make([]float64, c.ocultas)
	esc2 := math.Sqrt(2.0 / float64(c.ocultas+len(c.clases)))
	c.w2 = make([]float64, c.ocultas*len(c.clases))
	for i := range c.w2 {
		c.w2[i] = rng.NormFloat64() * esc2
	}
	c.b2 = make([]float64, len(c.clases))
	c.listo = true
	c.entrenado = false
}

// adelante corre la red sobre los bigramas conocidos de un
// evento y devuelve la salida oculta y las probabilidades
// por clase. La oculta vuelve porque el entrenamiento la
// necesita para retropropagar.
func (c *ClasificadorMLP) adelante(ids []int) ([]float64, []float64) {
	x := make([]float64, c.dimEmb)
	for _, id := range ids {
		base := id * c.dimEmb
		for d := 0; d < c.dimEmb; d++ {
			x[d] += c.emb[base+d]
		}
	}
	n := float64(len(ids))
	for d := range x {
		x[d] /= n
	}
	h := make([]float64, c.ocultas)
	for j := 0; j < c.ocultas; j++ {
		s := c.b1[j]
		for d := 0; d < c.dimEmb; d++ {
			s += x[d] * c.w1[d*c.ocultas+j]
		}
		h[j] = math.Tanh(s)
	}
	nC := len(c.clases)
	logits := make([]float64, nC)
	for k := 0; k < nC; k++ {
		s := c.b2[k]
		for j := 0; j < c.ocultas; j++ {
			s += h[j] * c.w2[j*nC+k]
		}
		logits[k] = s
	}
	return h, softmaxMLP(logits)
}

// perdida es la entropía cruzada media sobre los ejemplos:
// el número que el entrenamiento baja. Sin preparar, es
// infinito — un cerebro que no existe no acierta nada.
func (c *ClasificadorMLP) perdida(ejemplos []Ejemplo) float64 {
	if !c.listo {
		return math.Inf(1)
	}
	total, usados := perdidaSuma(ejemplos, c.indiceClase, func(ej Ejemplo) ([]float64, bool) {
		ids := c.bigramasDe(ej.Evento)
		if len(ids) == 0 {
			return nil, false
		}
		_, probs := c.adelante(ids)
		return probs, true
	})
	if usados == 0 {
		return math.Inf(1)
	}
	return total / float64(usados)
}

// entrenar corre AdamW en lote completo: cada época mira el
// corpus entero, promedia los gradientes y da un paso. La
// retropropagación está escrita a mano, tensor por tensor.
func (c *ClasificadorMLP) entrenar(ejemplos []Ejemplo, epocas int) {
	type dato struct {
		ids   []int
		clase int
	}
	datos := make([]dato, 0, len(ejemplos))
	for _, ej := range ejemplos {
		ids := c.bigramasDe(ej.Evento)
		if len(ids) == 0 {
			continue
		}
		datos = append(datos, dato{ids, c.indiceClase[ej.Clase]})
	}
	if len(datos) == 0 {
		return
	}
	nC := len(c.clases)
	gEmb := make([]float64, len(c.emb))
	mEmb := make([]float64, len(c.emb))
	vEmb := make([]float64, len(c.emb))
	gW1 := make([]float64, len(c.w1))
	mW1 := make([]float64, len(c.w1))
	vW1 := make([]float64, len(c.w1))
	gB1 := make([]float64, len(c.b1))
	mB1 := make([]float64, len(c.b1))
	vB1 := make([]float64, len(c.b1))
	gW2 := make([]float64, len(c.w2))
	mW2 := make([]float64, len(c.w2))
	vW2 := make([]float64, len(c.w2))
	gB2 := make([]float64, len(c.b2))
	mB2 := make([]float64, len(c.b2))
	vB2 := make([]float64, len(c.b2))
	for epoca := 1; epoca <= epocas; epoca++ {
		for i := range gEmb {
			gEmb[i] = 0
		}
		for i := range gW1 {
			gW1[i] = 0
		}
		for i := range gB1 {
			gB1[i] = 0
		}
		for i := range gW2 {
			gW2[i] = 0
		}
		for i := range gB2 {
			gB2[i] = 0
		}
		for _, d := range datos {
			// Adelante, guardando lo que la vuelta necesita.
			x := make([]float64, c.dimEmb)
			for _, id := range d.ids {
				base := id * c.dimEmb
				for dd := 0; dd < c.dimEmb; dd++ {
					x[dd] += c.emb[base+dd]
				}
			}
			inv := 1.0 / float64(len(d.ids))
			for dd := range x {
				x[dd] *= inv
			}
			h := make([]float64, c.ocultas)
			for j := 0; j < c.ocultas; j++ {
				s := c.b1[j]
				for dd := 0; dd < c.dimEmb; dd++ {
					s += x[dd] * c.w1[dd*c.ocultas+j]
				}
				h[j] = math.Tanh(s)
			}
			logits := make([]float64, nC)
			for k := 0; k < nC; k++ {
				s := c.b2[k]
				for j := 0; j < c.ocultas; j++ {
					s += h[j] * c.w2[j*nC+k]
				}
				logits[k] = s
			}
			probs := softmaxMLP(logits)
			// Vuelta: el gradiente de la entropía cruzada con
			// softmax es probabilidad menos la verdad.
			dl := make([]float64, nC)
			copy(dl, probs)
			dl[d.clase] -= 1
			for j := 0; j < c.ocultas; j++ {
				for k := 0; k < nC; k++ {
					gW2[j*nC+k] += h[j] * dl[k]
				}
			}
			for k := 0; k < nC; k++ {
				gB2[k] += dl[k]
			}
			dhpre := make([]float64, c.ocultas)
			for j := 0; j < c.ocultas; j++ {
				dh := 0.0
				for k := 0; k < nC; k++ {
					dh += dl[k] * c.w2[j*nC+k]
				}
				dhpre[j] = dh * (1 - h[j]*h[j])
				gB1[j] += dhpre[j]
			}
			for dd := 0; dd < c.dimEmb; dd++ {
				for j := 0; j < c.ocultas; j++ {
					gW1[dd*c.ocultas+j] += x[dd] * dhpre[j]
				}
			}
			// El promedio reparte su gradiente entre los
			// bigramas que lo formaron, una parte por
			// aparición.
			for dd := 0; dd < c.dimEmb; dd++ {
				dx := 0.0
				for j := 0; j < c.ocultas; j++ {
					dx += dhpre[j] * c.w1[dd*c.ocultas+j]
				}
				dx *= inv
				for _, id := range d.ids {
					gEmb[id*c.dimEmb+dd] += dx
				}
			}
		}
		invN := 1.0 / float64(len(datos))
		for i := range gEmb {
			gEmb[i] *= invN
		}
		for i := range gW1 {
			gW1[i] *= invN
		}
		for i := range gB1 {
			gB1[i] *= invN
		}
		for i := range gW2 {
			gW2[i] *= invN
		}
		for i := range gB2 {
			gB2[i] *= invN
		}
		adamwMLP(c.emb, gEmb, mEmb, vEmb, epoca, c.tasa)
		adamwMLP(c.w1, gW1, mW1, vW1, epoca, c.tasa)
		adamwMLP(c.b1, gB1, mB1, vB1, epoca, c.tasa)
		adamwMLP(c.w2, gW2, mW2, vW2, epoca, c.tasa)
		adamwMLP(c.b2, gB2, mB2, vB2, epoca, c.tasa)
	}
	if epocas > 0 {
		c.entrenado = true
	}
}

// Aprender enseña al clasificador con los ejemplos dados:
// prepara el vocabulario y los pesos, y entrena. Aprender
// de nuevo es criar de nuevo, desde la misma semilla.
func (c *ClasificadorMLP) Aprender(ejemplos []Ejemplo) {
	aprenderCascara(ejemplos,
		func() { c.preparar(ejemplos) },
		func() { c.entrenar(ejemplos, c.epocas) })
}

// Clasificar mira el acontecimiento y devuelve el veredicto,
// con las mismas dos reglas de la duda de la rebanada 1: el
// contenido desconocido sube, y la confianza bajo el umbral
// sube. Lo que la red no sabe, lo mira el motor.
func (c *ClasificadorMLP) Clasificar(ev Evento) Veredicto {
	return clasificarCascara(c.entrenado, c.vocab, ev, c.umbral, c.clases, func() ([]float64, bool) {
		ids := c.bigramasDe(ev)
		if len(ids) == 0 {
			return nil, false
		}
		_, probs := c.adelante(ids)
		return probs, true
	})
}

// softmaxMLP convierte logits en probabilidades, restando
// el máximo para que la exponencial no se desborde.
func softmaxMLP(logits []float64) []float64 {
	maximo := math.Inf(-1)
	for _, l := range logits {
		if l > maximo {
			maximo = l
		}
	}
	probs := make([]float64, len(logits))
	suma := 0.0
	for i, l := range logits {
		probs[i] = math.Exp(l - maximo)
		suma += probs[i]
	}
	for i := range probs {
		probs[i] /= suma
	}
	return probs
}

// adamwMLP da un paso de AdamW sobre un tensor plano: el
// momento y la velocidad viajan en m y v, y el decaimiento
// de pesos va desacoplado del gradiente, como manda el
// método.
func adamwMLP(p, g, m, v []float64, t int, tasa float64) {
	const beta1 = 0.9
	const beta2 = 0.999
	const eps = 1e-8
	corr1 := 1 - math.Pow(beta1, float64(t))
	corr2 := 1 - math.Pow(beta2, float64(t))
	for i := range p {
		m[i] = beta1*m[i] + (1-beta1)*g[i]
		v[i] = beta2*v[i] + (1-beta2)*g[i]*g[i]
		mSombrero := m[i] / corr1
		vSombrero := v[i] / corr2
		p[i] -= tasa * (mSombrero/(math.Sqrt(vSombrero)+eps) + decaimientoMLP*p[i])
	}
}
