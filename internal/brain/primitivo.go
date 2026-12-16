// ============================================================
// EL CEREBRO PRIMITIVO — REBANADA 1: EL CONTRATO Y EL ESPEJO.
//
// El primitivo hace UNA cosa: clasificar el acontecimiento y
// devolver un veredicto. No genera texto, no conversa, no fija
// umbrales, no redacta avisos, no reinicia servicios, no
// escribe memoria y no llama a Qwen. Clasifica, y la casa
// actúa con su veredicto.
//
// El modelo dice la CLASE; los dos bits (avisa, motor) salen
// de LA TABLA de Esequiel, escrita en este archivo, visible y
// corregible por él. Un error del primitivo es un error de
// clasificación, nunca un cambio de política.
//
// Rebanada 1: el clasificador es de conteo (bigramas), el
// primer peldaño de la escalera de Karpathy con MiniMind de
// espejo. La arquitectura crece peldaño a peldaño sin cambiar
// este contrato.
// ============================================================

package brain

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// ============================================================
// EL EVENTO Y EL VEREDICTO.
// ============================================================

// Evento es un acontecimiento de la casa: lo publica un
// recolector, la ventana o una orden de Esequiel. Entra como
// estructura, no como texto suelto.
type Evento struct {
	Tipo   string            // "disco", "correo", "servicio", "orden", ...
	Origen string            // quién lo publica: "recolector-disco", "poste", ...
	Texto  string            // la frase o el parte, tal cual
	Campos map[string]string // valor, umbral, nodo, servicio, ...
}

// Veredicto es la salida del primitivo: la clase que vio y
// los dos bits que la tabla de Esequiel asigna a esa clase.
type Veredicto struct {
	Clase     string
	Avisa     bool
	Motor     bool
	Confianza float32
}

// Las clases del dominio cerrado de la casa. Las seis
// primeras son la tabla de Esequiel (2026-12-08); la clase
// medula nace del corpus semilla: lo que la médula sabe o
// hace por sus reglas se avisa y no despierta al motor.
const (
	ClaseNormal        = "normal"
	ClaseCorreo        = "correo"
	ClaseDiscoLimite   = "disco-limite"
	ClaseServicioCaido = "servicio-caido"
	ClaseAnomalia      = "anomalia"
	ClaseMotorCaido    = "motor-caido"
	ClaseMedula        = "medula"
)

// FilaTabla es el enrutado de una clase: los dos bits.
type FilaTabla struct {
	Avisa bool
	Motor bool
}

// laTabla es la tabla de Esequiel en código (2026-12-08).
// Privada (medias repasada 2026-12-15): la política no se
// muta desde fuera; quien la consulta recibe una copia o
// la fila, nunca el mapa vivo:
//
//	normal          no / no  el silencio de la salud
//	correo          no / no  clasifica en casa, sin avisar
//	disco-limite    sí / no  avisa
//	servicio-caido  sí / no  avisa y ACTIVA la recuperación
//	                         medular (la ejecuta la médula)
//	anomalia        sí / sí  despierta a Qwen
//	motor-caido     sí / no  no hay a quién despertar: pide
//	                         la recuperación del motor
//	medula          sí / no  la médula lo sabe o lo hace
var laTabla = map[string]FilaTabla{
	ClaseNormal:        {Avisa: false, Motor: false},
	ClaseCorreo:        {Avisa: false, Motor: false},
	ClaseDiscoLimite:   {Avisa: true, Motor: false},
	ClaseServicioCaido: {Avisa: true, Motor: false},
	ClaseAnomalia:      {Avisa: true, Motor: true},
	ClaseMotorCaido:    {Avisa: true, Motor: false},
	ClaseMedula:        {Avisa: true, Motor: false},
}

// FilaDeClase rinde la fila de la tabla para una clase.
func FilaDeClase(clase string) (FilaTabla, bool) {
	fila, ok := laTabla[clase]
	return fila, ok
}

// TablaDeLaCasa rinde una copia de la tabla: mutarla no
// cambia la política.
func TablaDeLaCasa() map[string]FilaTabla {
	copia := make(map[string]FilaTabla, len(laTabla))
	for clase, fila := range laTabla {
		copia[clase] = fila
	}
	return copia
}

// ============================================================
// LA SERIALIZACIÓN CANÓNICA.
// ============================================================

// Serializar escribe el evento en UNA sola forma fija:
// tipo, origen, campos en orden alfabético y texto. El
// mismo hecho jamás llega con dos escrituras distintas;
// el formato es parte del contrato.
func Serializar(ev Evento) string {
	var b strings.Builder
	// Cada valor va entrecomillado con escape (bajas familia 4):
	// un marcador plantado dentro de un campo no puede fingir
	// otra frontera ni colisionar con otro evento.
	b.WriteString("<tipo> ")
	b.WriteString(strconv.Quote(ev.Tipo))
	b.WriteString(" <origen> ")
	b.WriteString(strconv.Quote(ev.Origen))
	claves := make([]string, 0, len(ev.Campos))
	for k := range ev.Campos {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		b.WriteString(" <campo> ")
		b.WriteString(strconv.Quote(k))
		b.WriteString("=")
		b.WriteString(strconv.Quote(ev.Campos[k]))
	}
	b.WriteString(" <texto> ")
	b.WriteString(strconv.Quote(ev.Texto))
	return b.String()
}

// ============================================================
// EL TOKENIZADOR (REBANADA 1: POR PALABRAS).
// ============================================================

// Tokens especiales: ocupan los primeros ids siempre.
const (
	TokenPad = "<pad>"
	TokenUnk = "<unk>"
	TokenIni = "<ini>"
	TokenFin = "<fin>"
)

// Tokenizar parte el texto en tokens de palabra. Los números
// van dígito a dígito — «77 %» y «95 %» comparten estructura
// para generalizar magnitudes en vez de memorizar cifras —
// y las unidades (%, °c) son tokens propios. Determinista:
// misma entrada, mismos tokens, en cualquier máquina.
func Tokenizar(texto string) []string {
	// Acentos normalizados (bajas familia 4): «camión» y
	// «camion» son la misma palabra para el primitivo; la ñ
	// se conserva, es otra letra.
	texto = sinAcentos(texto)
	var tokens []string
	var palabra strings.Builder
	vaciar := func() {
		if palabra.Len() > 0 {
			tokens = append(tokens, palabra.String())
			palabra.Reset()
		}
	}
	rs := []rune(texto)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case unicode.IsLetter(r):
			palabra.WriteRune(r)
		case unicode.IsDigit(r):
			vaciar()
			tokens = append(tokens, string(r))
		case r == '-' && i+1 < len(rs) && unicode.IsDigit(rs[i+1]):
			// El signo es dato: -5 no es 5.
			vaciar()
			tokens = append(tokens, "-")
		case (r == ',' || r == '.') && i > 0 && i+1 < len(rs) &&
			unicode.IsDigit(rs[i-1]) && unicode.IsDigit(rs[i+1]):
			// El decimal es dato: 1,5 no es 15.
			vaciar()
			tokens = append(tokens, ",")
		case r == 0x25:
			vaciar()
			tokens = append(tokens, "%")
		case r == 0xB0:
			vaciar()
			if i+1 < len(rs) && (rs[i+1] == 0x63 || rs[i+1] == 0x43) {
				tokens = append(tokens, "°c")
				i++
			}
		default:
			vaciar()
		}
	}
	vaciar()
	return tokens
}

// IDs convierte tokens a ids con el vocabulario dado; lo
// desconocido cae en <unk> y baja la confianza — y la duda,
// ya está dicho, sube. La secuencia nace con <ini> y cierra
// con <fin>.
func IDs(vocab map[string]int, tokens []string) []int {
	ids := make([]int, 0, len(tokens)+2)
	ids = append(ids, vocab[TokenIni])
	for _, t := range tokens {
		if id, ok := vocab[t]; ok {
			ids = append(ids, id)
		} else {
			ids = append(ids, vocab[TokenUnk])
		}
	}
	ids = append(ids, vocab[TokenFin])
	return ids
}

// NuevoVocabulario construye el vocabulario cerrado desde
// un corpus de textos ya serializados. Los especiales van
// primero; el resto, en orden alfabético (determinista).
func NuevoVocabulario(corpus []string) map[string]int {
	vistos := map[string]bool{}
	for _, texto := range corpus {
		for _, t := range Tokenizar(texto) {
			vistos[t] = true
		}
	}
	ordenadas := make([]string, 0, len(vistos))
	for t := range vistos {
		ordenadas = append(ordenadas, t)
	}
	sort.Strings(ordenadas)
	vocab := map[string]int{
		TokenPad: 0,
		TokenUnk: 1,
		TokenIni: 2,
		TokenFin: 3,
	}
	for _, t := range ordenadas {
		vocab[t] = len(vocab)
	}
	return vocab
}

// ============================================================
// EL CLASIFICADOR DE CONTEO (BIGRAMAS).
// ============================================================

// Ejemplo es una fila de enseñanza: un evento y la clase
// que Esequiel le puso. La corrección es suya, ficha por
// ficha; lo dudoso va a cuarentena y no se enseña.
type Ejemplo struct {
	Evento Evento
	Clase  string
}

// Primitivo es el clasificador. Se entrena con ejemplos y
// después Clasificar es una función pura y determinista:
// sin estado entre llamadas, sin goroutines, sin red, sin
// disco.
type Primitivo struct {
	umbral    float32 // bajo esta confianza, la duda sube a anomalía
	vocab     map[string]int
	conteos   map[string]map[[2]int]int // clase -> bigrama -> conteo
	totales   map[string]int            // clase -> bigramas totales
	ejemplos  map[string]int            // clase -> ejemplos vistos
	distintos int                       // bigramas distintos en todo el corpus
	corpus    []Ejemplo                 // todo lo aprendido: reaprender suma, no borra
}

// NuevoPrimitivo crea un primitivo sin entrenar: todo lo que
// vea será anomalía hasta que aprenda (la duda sube).
func NuevoPrimitivo(umbral float32) *Primitivo {
	umbral = umbralPorDefecto(umbral)
	return &Primitivo{
		umbral:   umbral,
		conteos:  map[string]map[[2]int]int{},
		totales:  map[string]int{},
		ejemplos: map[string]int{},
	}
}

// Umbral rinde el umbral de duda con el que nació.
func (p *Primitivo) Umbral() float32 { return p.umbral }

// bigramasDe devuelve los bigramas de ids del evento ya
// serializado y tokenizado.
func (p *Primitivo) bigramasDe(ev Evento) [][2]int {
	ids := IDs(p.vocab, Tokenizar(Serializar(ev)))
	var bs [][2]int
	for i := 0; i+1 < len(ids); i++ {
		bs = append(bs, [2]int{ids[i], ids[i+1]})
	}
	return bs
}

// Aprender enseña al primitivo con los ejemplos dados y
// SUMA a lo ya aprendido: el corpus entero se reaprende
// junto, porque el vocabulario nuevo cambia los ids y los
// conteos viejos apuntarían a ids viejos. Sin ejemplos no
// se aprende nada y nada se borra.
func (p *Primitivo) Aprender(ejemplos []Ejemplo) {
	if len(ejemplos) == 0 {
		return
	}
	p.corpus = append(p.corpus, ejemplos...)
	corpus := make([]string, 0, len(p.corpus))
	for _, ej := range p.corpus {
		corpus = append(corpus, Serializar(ej.Evento))
	}
	p.vocab = NuevoVocabulario(corpus)
	p.conteos = map[string]map[[2]int]int{}
	p.totales = map[string]int{}
	p.ejemplos = map[string]int{}
	p.distintos = 0
	vistos := map[[2]int]bool{}
	for _, ej := range p.corpus {
		if p.conteos[ej.Clase] == nil {
			p.conteos[ej.Clase] = map[[2]int]int{}
		}
		for _, bg := range p.bigramasDe(ej.Evento) {
			p.conteos[ej.Clase][bg]++
			p.totales[ej.Clase]++
			if !vistos[bg] {
				vistos[bg] = true
				p.distintos++
			}
		}
		p.ejemplos[ej.Clase]++
	}
}

// Clasificar mira el acontecimiento y devuelve el veredicto.
// Si la clase ganadora no alcanza el umbral de confianza, el
// veredicto es ANOMALÍA: lo que el primitivo no sabe
// clasificar, lo mira el motor.
func (p *Primitivo) Clasificar(ev Evento) Veredicto {
	veredictoAnomalia := func(conf float32) Veredicto {
		f := laTabla[ClaseAnomalia]
		return Veredicto{Clase: ClaseAnomalia, Avisa: f.Avisa, Motor: f.Motor, Confianza: conf}
	}
	if len(p.ejemplos) == 0 {
		return veredictoAnomalia(0)
	}
	// La duda sube también por el contenido: si la mayoría
	// de las palabras del texto son desconocidas, el sobre
	// (tipo y origen) no basta para saber — anomalía.
	if fraccion := fraccionDesconocida(p.vocab, ev.Texto); fraccion > 0.5 {
		return veredictoAnomalia(float32(1 - fraccion))
	}
	bs := p.bigramasDe(ev)
	totalEjemplos := 0
	for _, n := range p.ejemplos {
		totalEjemplos += n
	}
	v := float64(p.distintos) + 1
	puntajes := map[string]float64{}
	conocido := false
	clases := make([]string, 0, len(p.ejemplos))
	for clase := range p.ejemplos {
		clases = append(clases, clase)
	}
	sort.Strings(clases)
	for _, clase := range clases {
		// Prior: la frecuencia de la clase en el corpus.
		s := math.Log(float64(p.ejemplos[clase]) / float64(totalEjemplos))
		den := float64(p.totales[clase]) + v
		for _, bg := range bs {
			c := p.conteos[clase][bg]
			if c > 0 {
				conocido = true
			}
			s += math.Log((float64(c) + 1) / den)
		}
		puntajes[clase] = s
	}
	if !conocido {
		return veredictoAnomalia(0)
	}
	// Softmax: la confianza es la probabilidad de la ganadora.
	maximo := math.Inf(-1)
	for _, s := range puntajes {
		if s > maximo {
			maximo = s
		}
	}
	suma := 0.0
	ganadora := ""
	mejor := math.Inf(-1)
	probs := map[string]float64{}
	// Orden alfabético fijo: en empate exacto gana la
	// primera clase, no la que el mapa entregue.
	for _, clase := range clases {
		s := puntajes[clase]
		e := math.Exp(s - maximo)
		probs[clase] = e
		suma += e
		if s > mejor {
			mejor = s
			ganadora = clase
		}
	}
	confianza := float32(probs[ganadora] / suma)
	if math.IsNaN(float64(confianza)) || math.IsInf(float64(confianza), 0) {
		return veredictoAnomalia(0)
	}
	if confianza < umbralPorDefecto(p.umbral) {
		return veredictoAnomalia(confianza)
	}
	fila, ok := laTabla[ganadora]
	if !ok {
		return veredictoAnomalia(confianza)
	}
	return Veredicto{Clase: ganadora, Avisa: fila.Avisa, Motor: fila.Motor, Confianza: confianza}
}

// fraccionDesconocida es la parte de las palabras del texto
// que el vocabulario no conoce: 0 si las conoce todas, 1 si
// no conoce ninguna. Un texto vacío no duda (el hecho viene
// en los campos, no en la frase).
func fraccionDesconocida(vocab map[string]int, texto string) float64 {
	tokens := Tokenizar(texto)
	if len(tokens) == 0 {
		return 0
	}
	desconocidos := 0
	for _, t := range tokens {
		if _, ok := vocab[t]; !ok {
			desconocidos++
		}
	}
	return float64(desconocidos) / float64(len(tokens))
}
