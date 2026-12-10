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
	"sort"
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
	Umbral  float32 // bajo esta confianza, la duda sube a anomalía
	DimEmb  int     // dimensión del embedding por bigrama
	Ocultas int     // unidades de la capa oculta
	Epocas  int     // vueltas de lote completo al entrenar
	Tasa    float64 // tasa de aprendizaje de AdamW

	vocab       map[string]int
	bigramas    map[[2]int]int // bigrama de tokens -> id de embedding
	clases      []string       // clases vistas, en orden alfabético
	indiceClase map[string]int
	emb         []float64 // [bigramas][DimEmb], row-major
	w1          []float64 // [DimEmb][Ocultas], row-major
	b1          []float64 // [Ocultas]
	w2          []float64 // [Ocultas][clases], row-major
	b2          []float64 // [clases]
	listo       bool      // vocabulario y pesos creados
	entrenado   bool      // AdamW ya corrió
}

// NuevoClasificadorMLP crea el clasificador con los tamaños
// del peldaño. Sin entrenar, todo lo que vea será anomalía.
func NuevoClasificadorMLP(umbral float32) *ClasificadorMLP {
	if umbral <= 0 {
		umbral = 0.5
	}
	return &ClasificadorMLP{
		Umbral:  umbral,
		DimEmb:  dimEmbMLP,
		Ocultas: ocultasMLP,
		Epocas:  epocasMLP,
		Tasa:    tasaMLP,
	}
}

// bigramasDe devuelve los ids de embedding de los bigramas
// CONOCIDOS del evento, en orden y con repeticiones: es la
// misma tubería de la rebanada 1 (serializar, tokenizar,
// ids) y al final se queda solo con lo que el corpus enseñó.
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
	corpus := make([]string, 0, len(ejemplos))
	for _, ej := range ejemplos {
		corpus = append(corpus, Serializar(ej.Evento))
	}
	c.vocab = NuevoVocabulario(corpus)
	c.bigramas = map[[2]int]int{}
	vistas := map[string]bool{}
	c.clases = nil
	for _, ej := range ejemplos {
		if !vistas[ej.Clase] {
			vistas[ej.Clase] = true
			c.clases = append(c.clases, ej.Clase)
		}
		ids := IDs(c.vocab, Tokenizar(Serializar(ej.Evento)))
		for i := 0; i+1 < len(ids); i++ {
			bg := [2]int{ids[i], ids[i+1]}
			if _, ok := c.bigramas[bg]; !ok {
				c.bigramas[bg] = len(c.bigramas)
			}
		}
	}
	sort.Strings(c.clases)
	c.indiceClase = map[string]int{}
	for i, cl := range c.clases {
		c.indiceClase[cl] = i
	}
	rng := rand.New(rand.NewSource(semillaMLP))
	c.emb = make([]float64, len(c.bigramas)*c.DimEmb)
	for i := range c.emb {
		c.emb[i] = rng.NormFloat64() * 0.1
	}
	esc1 := math.Sqrt(2.0 / float64(c.DimEmb+c.Ocultas))
	c.w1 = make([]float64, c.DimEmb*c.Ocultas)
	for i := range c.w1 {
		c.w1[i] = rng.NormFloat64() * esc1
	}
	c.b1 = make([]float64, c.Ocultas)
	esc2 := math.Sqrt(2.0 / float64(c.Ocultas+len(c.clases)))
	c.w2 = make([]float64, c.Ocultas*len(c.clases))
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
	x := make([]float64, c.DimEmb)
	for _, id := range ids {
		base := id * c.DimEmb
		for d := 0; d < c.DimEmb; d++ {
			x[d] += c.emb[base+d]
		}
	}
	n := float64(len(ids))
	for d := range x {
		x[d] /= n
	}
	h := make([]float64, c.Ocultas)
	for j := 0; j < c.Ocultas; j++ {
		s := c.b1[j]
		for d := 0; d < c.DimEmb; d++ {
			s += x[d] * c.w1[d*c.Ocultas+j]
		}
		h[j] = math.Tanh(s)
	}
	nC := len(c.clases)
	logits := make([]float64, nC)
	for k := 0; k < nC; k++ {
		s := c.b2[k]
		for j := 0; j < c.Ocultas; j++ {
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
	total := 0.0
	usados := 0
	for _, ej := range ejemplos {
		ids := c.bigramasDe(ej.Evento)
		if len(ids) == 0 {
			continue
		}
		_, probs := c.adelante(ids)
		p := probs[c.indiceClase[ej.Clase]]
		if p < 1e-12 {
			p = 1e-12
		}
		total += -math.Log(p)
		usados++
	}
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
			x := make([]float64, c.DimEmb)
			for _, id := range d.ids {
				base := id * c.DimEmb
				for dd := 0; dd < c.DimEmb; dd++ {
					x[dd] += c.emb[base+dd]
				}
			}
			inv := 1.0 / float64(len(d.ids))
			for dd := range x {
				x[dd] *= inv
			}
			h := make([]float64, c.Ocultas)
			for j := 0; j < c.Ocultas; j++ {
				s := c.b1[j]
				for dd := 0; dd < c.DimEmb; dd++ {
					s += x[dd] * c.w1[dd*c.Ocultas+j]
				}
				h[j] = math.Tanh(s)
			}
			logits := make([]float64, nC)
			for k := 0; k < nC; k++ {
				s := c.b2[k]
				for j := 0; j < c.Ocultas; j++ {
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
			for j := 0; j < c.Ocultas; j++ {
				for k := 0; k < nC; k++ {
					gW2[j*nC+k] += h[j] * dl[k]
				}
			}
			for k := 0; k < nC; k++ {
				gB2[k] += dl[k]
			}
			dhpre := make([]float64, c.Ocultas)
			for j := 0; j < c.Ocultas; j++ {
				dh := 0.0
				for k := 0; k < nC; k++ {
					dh += dl[k] * c.w2[j*nC+k]
				}
				dhpre[j] = dh * (1 - h[j]*h[j])
				gB1[j] += dhpre[j]
			}
			for dd := 0; dd < c.DimEmb; dd++ {
				for j := 0; j < c.Ocultas; j++ {
					gW1[dd*c.Ocultas+j] += x[dd] * dhpre[j]
				}
			}
			// El promedio reparte su gradiente entre los
			// bigramas que lo formaron, una parte por
			// aparición.
			for dd := 0; dd < c.DimEmb; dd++ {
				dx := 0.0
				for j := 0; j < c.Ocultas; j++ {
					dx += dhpre[j] * c.w1[dd*c.Ocultas+j]
				}
				dx *= inv
				for _, id := range d.ids {
					gEmb[id*c.DimEmb+dd] += dx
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
		adamwMLP(c.emb, gEmb, mEmb, vEmb, epoca, c.Tasa)
		adamwMLP(c.w1, gW1, mW1, vW1, epoca, c.Tasa)
		adamwMLP(c.b1, gB1, mB1, vB1, epoca, c.Tasa)
		adamwMLP(c.w2, gW2, mW2, vW2, epoca, c.Tasa)
		adamwMLP(c.b2, gB2, mB2, vB2, epoca, c.Tasa)
	}
	c.entrenado = true
}

// Aprender enseña al clasificador con los ejemplos dados:
// prepara el vocabulario y los pesos, y entrena. Aprender
// de nuevo es criar de nuevo, desde la misma semilla.
func (c *ClasificadorMLP) Aprender(ejemplos []Ejemplo) {
	if len(ejemplos) == 0 {
		return
	}
	c.preparar(ejemplos)
	c.entrenar(ejemplos, c.Epocas)
}

// Clasificar mira el acontecimiento y devuelve el veredicto,
// con las mismas dos reglas de la duda de la rebanada 1: el
// contenido desconocido sube, y la confianza bajo el umbral
// sube. Lo que la red no sabe, lo mira el motor.
func (c *ClasificadorMLP) Clasificar(ev Evento) Veredicto {
	veredictoAnomalia := func(conf float32) Veredicto {
		f := LaTabla[ClaseAnomalia]
		return Veredicto{Clase: ClaseAnomalia, Avisa: f.Avisa, Motor: f.Motor, Confianza: conf}
	}
	if !c.entrenado {
		return veredictoAnomalia(0)
	}
	if fraccion := fraccionDesconocida(c.vocab, ev.Texto); fraccion > 0.5 {
		return veredictoAnomalia(float32(1 - fraccion))
	}
	ids := c.bigramasDe(ev)
	if len(ids) == 0 {
		return veredictoAnomalia(0)
	}
	_, probs := c.adelante(ids)
	ganadora := 0
	for k := 1; k < len(probs); k++ {
		if probs[k] > probs[ganadora] {
			ganadora = k
		}
	}
	confianza := float32(probs[ganadora])
	if confianza < c.Umbral {
		return veredictoAnomalia(confianza)
	}
	clase := c.clases[ganadora]
	fila, ok := LaTabla[clase]
	if !ok {
		return veredictoAnomalia(confianza)
	}
	return Veredicto{Clase: clase, Avisa: fila.Avisa, Motor: fila.Motor, Confianza: confianza}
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
