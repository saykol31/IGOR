// ============================================================
// EL CEREBRO PRIMITIVO — REBANADA 2, PELDAÑO 3: EL
// TRANSFORMER.
//
// La escalera de Karpathy se cierra: el MLP promediaba, la
// atención miraba con una sola cabeza, y aquí la red toma
// la forma completa del espejo (MiniMind, alineada con
// Qwen3) que la especificación (§1) fija: embedding de
// tokens con posiciones por RoPE, N bloques pre-norma de
// RMSNorm, atención con cabezas agrupadas (GQA) y MLP con
// SwiGLU, la representación del ÚLTIMO token y una cabeza
// lineal de clasificación. El contrato no se mueve: el
// modelo dice la clase, los dos bits salen de LA TABLA de
// Esequiel (primitivo.go), y la duda sube a anomalía con
// las mismas dos reglas de siempre.
//
// El tamaño vive en ConfigTransformer y lo fija el examen:
// el menor que lo pase entero. La retropropagación está
// escrita a mano, tensor por tensor — RoPE, GQA, RMSNorm y
// SwiGLU incluidos — y el entrenamiento es AdamW con
// entropía cruzada, en lote completo y con semilla fija:
// el mismo corpus cría el mismo cerebro, en cualquier
// máquina. Go estándar, sin cgo, sin red, sin disco.
// Clasificar es función pura tras el entrenamiento.
// ============================================================

package brain

import (
	"math"
	"math/rand"
	"sort"
)

// Los tamaños del peldaño: el menor que pase el examen. La
// forma es la del espejo; el tamaño, no — el espejo tiene
// 64M porque conversa en dos idiomas y el primitivo
// clasifica un dominio cerrado.
const (
	epocasTrans = 200
	tasaTrans   = 0.02
	// La semilla es la fecha de la tabla de Esequiel: el
	// azar inicial también queda escrito y es el mismo
	// siempre.
	semillaTrans = 20261208
	// El épsilon de la RMSNorm: el suelo que evita dividir
	// entre cero cuando un token llega en silencio.
	epsNormTrans = 1e-5
)

// ConfigTransformer declara la forma del transformer: las
// dimensiones viven aquí y no en el código, como manda la
// especificación — cambiar de tamaño es cambiar valores.
type ConfigTransformer struct {
	Capas        int // bloques apilados
	Oculto       int // ancho del modelo en cada token
	Cabezas      int // cabezas de consulta (Q)
	CabezasKV    int // cabezas de llave y valor (GQA: menos que las de consulta)
	Intermedio   int // ancho oculto del MLP SwiGLU
	SecuenciaMax int // tokens máximos por acontecimiento
}

// ConfigTransformerMinima es la forma más chica con la que
// se construye el peldaño: dos bloques, 64 de ancho, cuatro
// cabezas de consulta sobre dos de llave y valor. Si el
// examen la pasa entera, ella es el tamaño — la ley de
// recursos aplicada al cerebro.
func ConfigTransformerMinima() ConfigTransformer {
	return ConfigTransformer{
		Capas:        2,
		Oculto:       64,
		Cabezas:      4,
		CabezasKV:    2,
		Intermedio:   128,
		SecuenciaMax: 128,
	}
}

// capaTrans guarda los pesos de un bloque: las dos normas,
// las cuatro proyecciones de la atención agrupada y las
// tres del MLP SwiGLU. Todo en row-major, como los demás
// peldaños.
type capaTrans struct {
	g1      []float64 // [Oculto] ganancia de la RMSNorm de la atención
	wq      []float64 // [Oculto][Oculto] consultas
	wk      []float64 // [Oculto][CabezasKV*dimCabeza] llaves
	wv      []float64 // [Oculto][CabezasKV*dimCabeza] valores
	wo      []float64 // [Oculto][Oculto] salida de la atención
	g2      []float64 // [Oculto] ganancia de la RMSNorm del MLP
	wPuerta []float64 // [Oculto][Intermedio] puerta del SwiGLU
	wArriba []float64 // [Oculto][Intermedio] subida del SwiGLU
	wAbajo  []float64 // [Intermedio][Oculto] bajada del SwiGLU
}

// ClasificadorTransformer es el cuarto clasificador del
// primitivo: misma entrada, mismo veredicto, la forma
// completa del espejo por motor. Convive con el de conteo,
// el MLP y la atención; cada peldaño se sella contra los
// anteriores con el mismo examen.
type ClasificadorTransformer struct {
	Umbral float32           // bajo esta confianza, la duda sube a anomalía
	Config ConfigTransformer // la forma del modelo
	Epocas int               // vueltas de lote completo al entrenar
	Tasa   float64           // tasa de aprendizaje de AdamW

	vocab       map[string]int
	clases      []string // clases vistas, en orden alfabético
	indiceClase map[string]int
	emb         []float64 // [vocab][Oculto], row-major
	capas       []capaTrans
	gFinal      []float64 // [Oculto] ganancia de la RMSNorm final
	wc          []float64 // [Oculto][clases], row-major
	bc          []float64 // [clases]
	cosRope     []float64 // [SecuenciaMax][dimCabeza/2] cosenos de RoPE
	sinRope     []float64 // [SecuenciaMax][dimCabeza/2] senos de RoPE
	listo       bool      // vocabulario y pesos creados
	entrenado   bool      // AdamW ya corrió
}

// NuevoClasificadorTransformer crea el clasificador con la
// configuración mínima. Sin entrenar, todo lo que vea será
// anomalía.
func NuevoClasificadorTransformer(umbral float32) *ClasificadorTransformer {
	return NuevoClasificadorTransformerConConfig(umbral, ConfigTransformerMinima())
}

// NuevoClasificadorTransformerConConfig crea el clasificador
// con una forma dada. Una forma imposible — cabezas que no
// reparten el ancho o grupos que no cierran — cae a la
// mínima: el primitivo prefiere existir chico a no existir.
func NuevoClasificadorTransformerConConfig(umbral float32, cfg ConfigTransformer) *ClasificadorTransformer {
	if umbral <= 0 {
		umbral = 0.5
	}
	if cfg.Cabezas <= 0 || cfg.CabezasKV <= 0 || cfg.Cabezas%cfg.CabezasKV != 0 ||
		cfg.Oculto%cfg.Cabezas != 0 || cfg.Capas <= 0 || cfg.Intermedio <= 0 || cfg.SecuenciaMax <= 0 {
		cfg = ConfigTransformerMinima()
	}
	return &ClasificadorTransformer{
		Umbral: umbral,
		Config: cfg,
		Epocas: epocasTrans,
		Tasa:   tasaTrans,
	}
}

// dimCabeza es el ancho de cada cabeza: el modelo repartido
// entre las cabezas de consulta.
func (c *ClasificadorTransformer) dimCabeza() int {
	return c.Config.Oculto / c.Config.Cabezas
}

// dimKV es el ancho total de llaves y valores: las cabezas
// compartidas por su dimensión.
func (c *ClasificadorTransformer) dimKV() int {
	return c.Config.CabezasKV * c.dimCabeza()
}

// tokensDe devuelve los ids de la secuencia del evento: la
// misma tubería de la rebanada 1 (serializar, tokenizar,
// ids), cortada a la secuencia máxima por la cabeza, para
// que el último token sea siempre el de cierre.
func (c *ClasificadorTransformer) tokensDe(ev Evento) []int {
	ids := IDs(c.vocab, Tokenizar(Serializar(ev)))
	if len(ids) > c.Config.SecuenciaMax {
		ids = ids[len(ids)-c.Config.SecuenciaMax:]
	}
	return ids
}

// preparar construye el vocabulario y la lista de clases,
// levanta las tablas de RoPE y siembra los pesos con el
// azar fijo de la semilla. Determinista: el mismo corpus da
// los mismos ids, las mismas tablas y los mismos pesos
// iniciales.
func (c *ClasificadorTransformer) preparar(ejemplos []Ejemplo) {
	corpus := make([]string, 0, len(ejemplos))
	for _, ej := range ejemplos {
		corpus = append(corpus, Serializar(ej.Evento))
	}
	c.vocab = NuevoVocabulario(corpus)
	vistas := map[string]bool{}
	c.clases = nil
	for _, ej := range ejemplos {
		if !vistas[ej.Clase] {
			vistas[ej.Clase] = true
			c.clases = append(c.clases, ej.Clase)
		}
	}
	sort.Strings(c.clases)
	c.indiceClase = map[string]int{}
	for i, cl := range c.clases {
		c.indiceClase[cl] = i
	}
	cfg := c.Config
	D := cfg.Oculto
	dh := c.dimCabeza()
	kvD := c.dimKV()
	// Las tablas de RoPE no se aprenden: son la geometría de
	// las posiciones, cosenos y senos por posición y por par
	// de la cabeza, con la base 10000 de la forma del espejo.
	mitad := dh / 2
	c.cosRope = make([]float64, cfg.SecuenciaMax*mitad)
	c.sinRope = make([]float64, cfg.SecuenciaMax*mitad)
	for t := 0; t < cfg.SecuenciaMax; t++ {
		for p := 0; p < mitad; p++ {
			ang := float64(t) * math.Pow(10000.0, -2*float64(p)/float64(dh))
			c.cosRope[t*mitad+p] = math.Cos(ang)
			c.sinRope[t*mitad+p] = math.Sin(ang)
		}
	}
	rng := rand.New(rand.NewSource(semillaTrans))
	c.emb = make([]float64, len(c.vocab)*D)
	for i := range c.emb {
		c.emb[i] = rng.NormFloat64() * 0.1
	}
	c.capas = make([]capaTrans, cfg.Capas)
	for l := range c.capas {
		cp := &c.capas[l]
		cp.g1 = rellenarUnosTrans(D)
		cp.wq = rellenarAzarTrans(rng, D*D, math.Sqrt(2.0/float64(2*D)))
		cp.wk = rellenarAzarTrans(rng, D*kvD, math.Sqrt(2.0/float64(D+kvD)))
		cp.wv = rellenarAzarTrans(rng, D*kvD, math.Sqrt(2.0/float64(D+kvD)))
		cp.wo = rellenarAzarTrans(rng, D*D, math.Sqrt(2.0/float64(2*D)))
		cp.g2 = rellenarUnosTrans(D)
		cp.wPuerta = rellenarAzarTrans(rng, D*cfg.Intermedio, math.Sqrt(2.0/float64(D+cfg.Intermedio)))
		cp.wArriba = rellenarAzarTrans(rng, D*cfg.Intermedio, math.Sqrt(2.0/float64(D+cfg.Intermedio)))
		cp.wAbajo = rellenarAzarTrans(rng, cfg.Intermedio*D, math.Sqrt(2.0/float64(cfg.Intermedio+D)))
	}
	c.gFinal = rellenarUnosTrans(D)
	c.wc = rellenarAzarTrans(rng, D*len(c.clases), math.Sqrt(2.0/float64(D+len(c.clases))))
	c.bc = make([]float64, len(c.clases))
	c.listo = true
	c.entrenado = false
}

// rellenarUnosTrans crea un tensor de unos: así nacen las
// ganancias de las RMSNorm, que parten de no tocar nada.
func rellenarUnosTrans(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = 1
	}
	return out
}

// rellenarAzarTrans crea un tensor gaussiano escalado,
// sacado del azar fijo que preparar reparte en orden.
func rellenarAzarTrans(rng *rand.Rand, n int, escala float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = rng.NormFloat64() * escala
	}
	return out
}

// ============================================================
// LOS TENSORES, A MANO.
// ============================================================

// linealTrans multiplica la secuencia [T][A] por una matriz
// [A][B] en row-major y devuelve [T][B]: es cada proyección
// del bloque, de las consultas a la bajada del SwiGLU.
func linealTrans(entrada, w []float64, T, A, B int) []float64 {
	salida := make([]float64, T*B)
	for t := 0; t < T; t++ {
		for a := 0; a < A; a++ {
			xa := entrada[t*A+a]
			base := a * B
			for b := 0; b < B; b++ {
				salida[t*B+b] += xa * w[base+b]
			}
		}
	}
	return salida
}

// linealVueltaTrans retropropaga una lineal: acumula el
// gradiente de la matriz en gw y el de la entrada en
// dentrada, que ya trae lo de las demás ramas.
func linealVueltaTrans(entrada, w, dsalida, gw, dentrada []float64, T, A, B int) {
	for t := 0; t < T; t++ {
		for a := 0; a < A; a++ {
			xa := entrada[t*A+a]
			s := 0.0
			base := a * B
			for b := 0; b < B; b++ {
				gw[base+b] += xa * dsalida[t*B+b]
				s += dsalida[t*B+b] * w[base+b]
			}
			dentrada[t*A+a] += s
		}
	}
}

// rmsNormTrans normaliza cada fila de [T][D] por su raíz
// cuadrática media y aplica la ganancia: la norma del
// espejo, sin medias ni sesgos. Devuelve la salida y el
// inverso de cada fila, que la vuelta necesita.
func rmsNormTrans(x, g []float64, T, D int) ([]float64, []float64) {
	out := make([]float64, T*D)
	inv := make([]float64, T)
	for t := 0; t < T; t++ {
		ms := 0.0
		for d := 0; d < D; d++ {
			ms += x[t*D+d] * x[t*D+d]
		}
		inv[t] = 1 / math.Sqrt(ms/float64(D)+epsNormTrans)
		for d := 0; d < D; d++ {
			out[t*D+d] = x[t*D+d] * inv[t] * g[d]
		}
	}
	return out, inv
}

// rmsNormVueltaTrans retropropaga la RMSNorm: la ganancia
// recibe su parte en dg y la entrada sale con la corrección
// de la norma — cada componente paga por lo que la fila
// entera pesó.
func rmsNormVueltaTrans(dout, x, g, inv []float64, T, D int, dg []float64) []float64 {
	dx := make([]float64, T*D)
	for t := 0; t < T; t++ {
		dot := 0.0
		for d := 0; d < D; d++ {
			dot += dout[t*D+d] * g[d] * x[t*D+d]
			dg[d] += dout[t*D+d] * x[t*D+d] * inv[t]
		}
		coef := inv[t] * inv[t] * dot / float64(D)
		for d := 0; d < D; d++ {
			dx[t*D+d] = inv[t] * (dout[t*D+d]*g[d] - x[t*D+d]*coef)
		}
	}
	return dx
}

// aplicarRopeTrans gira las consultas o las llaves por la
// posición: cada par de la cabeza rota por su ángulo, y la
// posición deja de ser una tabla para ser geometría — lo
// que dos tokens se dicen depende de su distancia, no de
// su número de fila.
func aplicarRopeTrans(x []float64, T, cabezas, dh int, cosT, sinT []float64) {
	mitad := dh / 2
	ancho := cabezas * dh
	for t := 0; t < T; t++ {
		for j := 0; j < cabezas; j++ {
			base := t*ancho + j*dh
			for p := 0; p < mitad; p++ {
				co := cosT[t*mitad+p]
				si := sinT[t*mitad+p]
				a0 := x[base+2*p]
				a1 := x[base+2*p+1]
				x[base+2*p] = a0*co - a1*si
				x[base+2*p+1] = a0*si + a1*co
			}
		}
	}
}

// aplicarRopeVueltaTrans deshace el giro: la rotación es
// ortogonal, así que su vuelta es el giro contrario.
func aplicarRopeVueltaTrans(x []float64, T, cabezas, dh int, cosT, sinT []float64) {
	mitad := dh / 2
	ancho := cabezas * dh
	for t := 0; t < T; t++ {
		for j := 0; j < cabezas; j++ {
			base := t*ancho + j*dh
			for p := 0; p < mitad; p++ {
				co := cosT[t*mitad+p]
				si := sinT[t*mitad+p]
				a0 := x[base+2*p]
				a1 := x[base+2*p+1]
				x[base+2*p] = a0*co + a1*si
				x[base+2*p+1] = -a0*si + a1*co
			}
		}
	}
}

// sigmoideTrans es la puerta logística del SwiGLU.
func sigmoideTrans(z float64) float64 {
	return 1 / (1 + math.Exp(-z))
}

// siluTrans es la activación del SwiGLU: el valor por su
// propia puerta.
func siluTrans(z float64) float64 {
	return z * sigmoideTrans(z)
}

// ============================================================
// EL ADELANTE: DEL EVENTO A LAS PROBABILIDADES.
// ============================================================

// cacheCapaTrans guarda lo que la vuelta de un bloque
// necesita: las entradas de cada pieza y los pesos de la
// atención. Sin esto, retropropagar sería recalcular.
type cacheCapaTrans struct {
	xIn    []float64 // [T][Oculto] entrada del bloque
	inv1   []float64 // [T] inversos de la RMSNorm de la atención
	h1     []float64 // [T][Oculto] la entrada normalizada
	q      []float64 // [T][Oculto] consultas ya giradas por RoPE
	k      []float64 // [T][dimKV] llaves ya giradas por RoPE
	v      []float64 // [T][dimKV] valores
	a      []float64 // [Cabezas][T][T] pesos de atención
	conc   []float64 // [T][Oculto] cabezas concatenadas, antes de Wo
	x1     []float64 // [T][Oculto] tras el primer residual
	inv2   []float64 // [T] inversos de la RMSNorm del MLP
	h2     []float64 // [T][Oculto] la entrada normalizada al MLP
	puerta []float64 // [T][Intermedio] pre-activación de la puerta
	arriba []float64 // [T][Intermedio] proyección de arriba
	medio  []float64 // [T][Intermedio] silu(puerta) por arriba
}

// cacheTrans guarda lo que la vuelta de un acontecimiento
// entero necesita: las capas y la representación final.
type cacheTrans struct {
	ids   []int
	x     []float64 // [T][Oculto] salida de la última capa
	capas []cacheCapaTrans
	invF  float64   // inverso de la RMSNorm final, último token
	rep   []float64 // [Oculto] representación del último token
}

// atencionTrans corre la atención agrupada: cada cabeza de
// consulta mira por la cabeza de llave y valor que le toca
// en su grupo, sin máscara — el clasificador lee el
// acontecimiento completo. Devuelve los pesos por cabeza y
// las cabezas concatenadas.
func atencionTrans(q, kk, v []float64, T int, cfg ConfigTransformer) ([]float64, []float64) {
	D := cfg.Oculto
	dh := D / cfg.Cabezas
	kvD := cfg.CabezasKV * dh
	grupo := cfg.Cabezas / cfg.CabezasKV
	esc := 1 / math.Sqrt(float64(dh))
	a := make([]float64, cfg.Cabezas*T*T)
	conc := make([]float64, T*D)
	fila := make([]float64, T)
	for j := 0; j < cfg.Cabezas; j++ {
		kv := j / grupo
		for t := 0; t < T; t++ {
			for u := 0; u < T; u++ {
				s := 0.0
				for d := 0; d < dh; d++ {
					s += q[t*D+j*dh+d] * kk[u*kvD+kv*dh+d]
				}
				fila[u] = s * esc
			}
			pesos := softmaxMLP(fila)
			copy(a[(j*T+t)*T:(j*T+t+1)*T], pesos)
			for d := 0; d < dh; d++ {
				s := 0.0
				for u := 0; u < T; u++ {
					s += pesos[u] * v[u*kvD+kv*dh+d]
				}
				conc[t*D+j*dh+d] = s
			}
		}
	}
	return a, conc
}

// adelanteCache corre la red entera sobre la secuencia y
// devuelve las probabilidades por clase y la memoria de la
// corrida, que el entrenamiento usa para volver.
func (c *ClasificadorTransformer) adelanteCache(ids []int) ([]float64, *cacheTrans) {
	cfg := c.Config
	D := cfg.Oculto
	I := cfg.Intermedio
	T := len(ids)
	cache := &cacheTrans{ids: ids, capas: make([]cacheCapaTrans, cfg.Capas)}
	x := make([]float64, T*D)
	for t, id := range ids {
		copy(x[t*D:(t+1)*D], c.emb[id*D:(id+1)*D])
	}
	for l := 0; l < cfg.Capas; l++ {
		cp := &c.capas[l]
		cc := &cache.capas[l]
		cc.xIn = x
		// Atención: norma, proyecciones, RoPE, mezcla, Wo.
		h1, inv1 := rmsNormTrans(x, cp.g1, T, D)
		cc.h1, cc.inv1 = h1, inv1
		q := linealTrans(h1, cp.wq, T, D, D)
		kk := linealTrans(h1, cp.wk, T, D, c.dimKV())
		v := linealTrans(h1, cp.wv, T, D, c.dimKV())
		aplicarRopeTrans(q, T, cfg.Cabezas, c.dimCabeza(), c.cosRope, c.sinRope)
		aplicarRopeTrans(kk, T, cfg.CabezasKV, c.dimCabeza(), c.cosRope, c.sinRope)
		cc.q, cc.k, cc.v = q, kk, v
		a, conc := atencionTrans(q, kk, v, T, cfg)
		cc.a, cc.conc = a, conc
		att := linealTrans(conc, cp.wo, T, D, D)
		x1 := make([]float64, T*D)
		for i := range x {
			x1[i] = x[i] + att[i]
		}
		cc.x1 = x1
		// MLP SwiGLU: norma, puerta y subida, bajada.
		h2, inv2 := rmsNormTrans(x1, cp.g2, T, D)
		cc.h2, cc.inv2 = h2, inv2
		puerta := linealTrans(h2, cp.wPuerta, T, D, I)
		arriba := linealTrans(h2, cp.wArriba, T, D, I)
		medio := make([]float64, T*I)
		for i := range puerta {
			medio[i] = siluTrans(puerta[i]) * arriba[i]
		}
		cc.puerta, cc.arriba, cc.medio = puerta, arriba, medio
		salida := linealTrans(medio, cp.wAbajo, T, I, D)
		x = make([]float64, T*D)
		for i := range x1 {
			x[i] = x1[i] + salida[i]
		}
	}
	cache.x = x
	// La norma final mira solo el último token: su
	// representación es la que la cabeza clasifica.
	rep, inv := rmsNormTrans(x[(T-1)*D:], c.gFinal, 1, D)
	cache.rep = rep
	cache.invF = inv[0]
	nC := len(c.clases)
	logits := make([]float64, nC)
	for cl := 0; cl < nC; cl++ {
		s := c.bc[cl]
		for d := 0; d < D; d++ {
			s += rep[d] * c.wc[d*nC+cl]
		}
		logits[cl] = s
	}
	return softmaxMLP(logits), cache
}

// adelante corre la red sobre la secuencia de ids y
// devuelve las probabilidades por clase, sin guardar la
// memoria de la corrida: es el camino de Clasificar.
func (c *ClasificadorTransformer) adelante(ids []int) []float64 {
	probs, _ := c.adelanteCache(ids)
	return probs
}

// ============================================================
// LA VUELTA: LA RETROPROPAGACIÓN, TENSOR POR TENSOR.
// ============================================================

// gradientesTrans es el espejo de los pesos para los
// gradientes: la misma forma, en cero al nacer.
type gradientesTrans struct {
	emb    []float64
	capas  []capaTrans
	gFinal []float64
	wc     []float64
	bc     []float64
}

// nuevosGradientesTrans crea los gradientes con la forma de
// los pesos del clasificador, todos en cero.
func (c *ClasificadorTransformer) nuevosGradientesTrans() *gradientesTrans {
	g := &gradientesTrans{
		emb:    make([]float64, len(c.emb)),
		gFinal: make([]float64, len(c.gFinal)),
		wc:     make([]float64, len(c.wc)),
		bc:     make([]float64, len(c.bc)),
		capas:  make([]capaTrans, len(c.capas)),
	}
	for l := range c.capas {
		cp := &c.capas[l]
		gp := &g.capas[l]
		gp.g1 = make([]float64, len(cp.g1))
		gp.wq = make([]float64, len(cp.wq))
		gp.wk = make([]float64, len(cp.wk))
		gp.wv = make([]float64, len(cp.wv))
		gp.wo = make([]float64, len(cp.wo))
		gp.g2 = make([]float64, len(cp.g2))
		gp.wPuerta = make([]float64, len(cp.wPuerta))
		gp.wArriba = make([]float64, len(cp.wArriba))
		gp.wAbajo = make([]float64, len(cp.wAbajo))
	}
	return g
}

// tensores junta los pesos en un orden fijo: el registro
// que el entrenamiento recorre para dar los pasos de
// AdamW. El mismo orden sirve para parámetros, gradientes
// y momentos — por eso es un solo método con dos lecturas.
func (c *ClasificadorTransformer) tensores() [][]float64 {
	out := make([][]float64, 0, 4+9*len(c.capas))
	out = append(out, c.emb)
	for l := range c.capas {
		cp := &c.capas[l]
		out = append(out, cp.g1, cp.wq, cp.wk, cp.wv, cp.wo, cp.g2, cp.wPuerta, cp.wArriba, cp.wAbajo)
	}
	out = append(out, c.gFinal, c.wc, c.bc)
	return out
}

// tensores junta los gradientes en el mismo orden fijo que
// los pesos de tensores.
func (g *gradientesTrans) tensores() [][]float64 {
	out := make([][]float64, 0, 4+9*len(g.capas))
	out = append(out, g.emb)
	for l := range g.capas {
		gp := &g.capas[l]
		out = append(out, gp.g1, gp.wq, gp.wk, gp.wv, gp.wo, gp.g2, gp.wPuerta, gp.wArriba, gp.wAbajo)
	}
	out = append(out, g.gFinal, g.wc, g.bc)
	return out
}

// reiniciar pone todos los gradientes en cero: cada época
// empieza su cuenta desde el silencio.
func (g *gradientesTrans) reiniciar() {
	for _, t := range g.tensores() {
		for i := range t {
			t[i] = 0
		}
	}
}

// atencionVueltaTrans retropropaga la atención agrupada:
// de la mezcla concatenada a las consultas, las llaves y
// los valores ya girados. Las llaves y los valores reciben
// lo de TODAS las cabezas de su grupo — lo compartido se
// paga entre varios.
func atencionVueltaTrans(q, kk, v, a, dconc []float64, T int, cfg ConfigTransformer) (dq, dk, dv []float64) {
	D := cfg.Oculto
	dh := D / cfg.Cabezas
	kvD := cfg.CabezasKV * dh
	grupo := cfg.Cabezas / cfg.CabezasKV
	esc := 1 / math.Sqrt(float64(dh))
	dq = make([]float64, T*D)
	dk = make([]float64, T*kvD)
	dv = make([]float64, T*kvD)
	da := make([]float64, T*T)
	for j := 0; j < cfg.Cabezas; j++ {
		kv := j / grupo
		// La mezcla reparte: da sale de dconc contra los
		// valores, y los valores reciben por los pesos.
		for t := 0; t < T; t++ {
			for u := 0; u < T; u++ {
				s := 0.0
				for d := 0; d < dh; d++ {
					s += dconc[t*D+j*dh+d] * v[u*kvD+kv*dh+d]
				}
				da[t*T+u] = s
			}
		}
		for u := 0; u < T; u++ {
			for d := 0; d < dh; d++ {
				s := 0.0
				for t := 0; t < T; t++ {
					s += a[(j*T+t)*T+u] * dconc[t*D+j*dh+d]
				}
				dv[u*kvD+kv*dh+d] += s
			}
		}
		// El softmax por fila y los puntajes escalados:
		// consultas y llaves se reparten cada puntaje.
		for t := 0; t < T; t++ {
			dot := 0.0
			for u := 0; u < T; u++ {
				dot += da[t*T+u] * a[(j*T+t)*T+u]
			}
			for u := 0; u < T; u++ {
				ds := a[(j*T+t)*T+u] * (da[t*T+u] - dot) * esc
				for d := 0; d < dh; d++ {
					dq[t*D+j*dh+d] += ds * kk[u*kvD+kv*dh+d]
					dk[u*kvD+kv*dh+d] += ds * q[t*D+j*dh+d]
				}
			}
		}
	}
	return dq, dk, dv
}

// vuelta retropropaga un acontecimiento: entra el
// gradiente de los logits y salen los gradientes de todos
// los pesos, acumulados en g. La cabeza, la norma final,
// los bloques de atrás hacia adelante y al final los
// embeddings.
func (c *ClasificadorTransformer) vuelta(cache *cacheTrans, dl []float64, g *gradientesTrans) {
	cfg := c.Config
	D := cfg.Oculto
	I := cfg.Intermedio
	T := len(cache.ids)
	nC := len(c.clases)
	// La cabeza lineal: los pesos reciben la representación
	// por el gradiente, y la representación sale cargada.
	drep := make([]float64, D)
	for d := 0; d < D; d++ {
		for cl := 0; cl < nC; cl++ {
			g.wc[d*nC+cl] += cache.rep[d] * dl[cl]
			drep[d] += dl[cl] * c.wc[d*nC+cl]
		}
	}
	for cl := 0; cl < nC; cl++ {
		g.bc[cl] += dl[cl]
	}
	// La norma final: el gradiente entra solo por el último
	// token; el resto de la fila queda en cero.
	dFinal := make([]float64, T*D)
	dxUlt := rmsNormVueltaTrans(drep, cache.x[(T-1)*D:], c.gFinal, []float64{cache.invF}, 1, D, g.gFinal)
	copy(dFinal[(T-1)*D:], dxUlt)
	dx := dFinal
	for l := cfg.Capas - 1; l >= 0; l-- {
		cp := &c.capas[l]
		gp := &g.capas[l]
		cc := &cache.capas[l]
		// El MLP: el residual copia el gradiente a la
		// entrada del bloque y la rama lo trabaja.
		dx1 := make([]float64, T*D)
		copy(dx1, dx)
		dmedio := make([]float64, T*I)
		linealVueltaTrans(cc.medio, cp.wAbajo, dx, gp.wAbajo, dmedio, T, I, D)
		dpuerta := make([]float64, T*I)
		darriba := make([]float64, T*I)
		for i := range cc.puerta {
			sg := sigmoideTrans(cc.puerta[i])
			sil := cc.puerta[i] * sg
			dsil := dmedio[i] * cc.arriba[i]
			darriba[i] = dmedio[i] * sil
			dpuerta[i] = dsil * sg * (1 + cc.puerta[i]*(1-sg))
		}
		dh2 := make([]float64, T*D)
		linealVueltaTrans(cc.h2, cp.wPuerta, dpuerta, gp.wPuerta, dh2, T, D, I)
		linealVueltaTrans(cc.h2, cp.wArriba, darriba, gp.wArriba, dh2, T, D, I)
		dx1Norma := rmsNormVueltaTrans(dh2, cc.x1, cp.g2, cc.inv2, T, D, gp.g2)
		for i := range dx1 {
			dx1[i] += dx1Norma[i]
		}
		// La atención: el residual copia el gradiente a la
		// entrada y la rama lo trabaja, hasta la norma.
		dxIn := make([]float64, T*D)
		copy(dxIn, dx1)
		dconc := make([]float64, T*D)
		linealVueltaTrans(cc.conc, cp.wo, dx1, gp.wo, dconc, T, D, D)
		dq, dk, dv := atencionVueltaTrans(cc.q, cc.k, cc.v, cc.a, dconc, T, cfg)
		aplicarRopeVueltaTrans(dq, T, cfg.Cabezas, c.dimCabeza(), c.cosRope, c.sinRope)
		aplicarRopeVueltaTrans(dk, T, cfg.CabezasKV, c.dimCabeza(), c.cosRope, c.sinRope)
		dh1 := make([]float64, T*D)
		linealVueltaTrans(cc.h1, cp.wq, dq, gp.wq, dh1, T, D, D)
		linealVueltaTrans(cc.h1, cp.wk, dk, gp.wk, dh1, T, D, c.dimKV())
		linealVueltaTrans(cc.h1, cp.wv, dv, gp.wv, dh1, T, D, c.dimKV())
		dxNorma := rmsNormVueltaTrans(dh1, cc.xIn, cp.g1, cc.inv1, T, D, gp.g1)
		for i := range dxIn {
			dxIn[i] += dxNorma[i]
		}
		dx = dxIn
	}
	// La entrada de la primera capa son los embeddings:
	// cada token cobra el gradiente de su fila.
	for t, id := range cache.ids {
		for d := 0; d < D; d++ {
			g.emb[id*D+d] += dx[t*D+d]
		}
	}
}

// perdida es la entropía cruzada media sobre los ejemplos:
// el número que el entrenamiento baja. Sin preparar, es
// infinito — un cerebro que no existe no acierta nada.
func (c *ClasificadorTransformer) perdida(ejemplos []Ejemplo) float64 {
	if !c.listo {
		return math.Inf(1)
	}
	total := 0.0
	for _, ej := range ejemplos {
		probs := c.adelante(c.tokensDe(ej.Evento))
		p := probs[c.indiceClase[ej.Clase]]
		if p < 1e-12 {
			p = 1e-12
		}
		total += -math.Log(p)
	}
	return total / float64(len(ejemplos))
}

// entrenar corre AdamW en lote completo: cada época mira el
// corpus entero, promedia los gradientes y da un paso por
// tensor, recorriendo el registro en su orden fijo.
func (c *ClasificadorTransformer) entrenar(ejemplos []Ejemplo, epocas int) {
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
	g := c.nuevosGradientesTrans()
	parametros := c.tensores()
	gradientes := g.tensores()
	momentos := make([][]float64, len(parametros))
	velocidades := make([][]float64, len(parametros))
	for i, p := range parametros {
		momentos[i] = make([]float64, len(p))
		velocidades[i] = make([]float64, len(p))
	}
	for epoca := 1; epoca <= epocas; epoca++ {
		g.reiniciar()
		for _, d := range datos {
			probs, cache := c.adelanteCache(d.ids)
			// El gradiente de la entropía cruzada con
			// softmax es probabilidad menos la verdad.
			dl := make([]float64, len(c.clases))
			copy(dl, probs)
			dl[d.clase] -= 1
			c.vuelta(cache, dl, g)
		}
		invN := 1.0 / float64(len(datos))
		for _, t := range gradientes {
			for i := range t {
				t[i] *= invN
			}
		}
		for i, p := range parametros {
			adamwMLP(p, gradientes[i], momentos[i], velocidades[i], epoca, c.Tasa)
		}
	}
	c.entrenado = true
}

// Aprender enseña al clasificador con los ejemplos dados:
// prepara el vocabulario y los pesos, y entrena. Aprender
// de nuevo es criar de nuevo, desde la misma semilla.
func (c *ClasificadorTransformer) Aprender(ejemplos []Ejemplo) {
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
func (c *ClasificadorTransformer) Clasificar(ev Evento) Veredicto {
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
	probs := c.adelante(c.tokensDe(ev))
	ganadora := 0
	for cl := 1; cl < len(probs); cl++ {
		if probs[cl] > probs[ganadora] {
			ganadora = cl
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
