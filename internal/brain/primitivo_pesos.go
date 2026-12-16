// ============================================================
// EL CEREBRO PRIMITIVO — REBANADA 3: LOS PESOS EN DISCO
// (EL FORMATO PRIM) Y LA PUERTA DEL BANCO.
//
// La especificación (§3) fija el archivo de pesos: cabecera
// con la magia PRIM, la versión y la configuración; el
// cuerpo con los tensores float32 en un orden fijo y
// declarado; y el cierre con el SHA-256 de todo lo
// anterior. Igor verifica la suma antes de cargar: si no
// cuadra, el primitivo se declara AUSENTE — nunca se carga
// un cerebro a medias ni se finge uno sano.
//
// La adaptación honesta: el transformer entrena en float64
// y el formato guarda float32. El viaje de ida y vuelta
// pierde decimales; lo que lo absuelve no es la fe, es el
// examen — el clasificador cargado pasa la tabla de
// Esequiel entera (primitivo_pesos_test.go).
//
// Entrenar es trabajo del banco (§4), nunca de la casa:
// este archivo también trae la única puerta que el banco
// usa para medir la pérdida de una crianza.
// ============================================================

package brain

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"

	"igor/internal/utilidades"
)

// La identidad del formato: magia y versión. Si la forma
// cambia algún día, la versión lo dice y los archivos
// viejos se rechazan por nombre, no por accidente.
const (
	magiaPRIM   = "PRIM"
	versionPRIM = 1
)

// tamanosTensoresPRIM devuelve el tamaño de cada tensor en
// el orden fijo y declarado de tensores(): primero el
// embedding, después los nueve de cada capa en su orden, y
// al final la ganancia de la norma, la cabeza y su sesgo.
// El orden ES el formato: quien lee deriva cada tamaño de
// la configuración, el vocabulario y las clases, y
// cualquier descuadre es un archivo roto.
func tamanosTensoresPRIM(cfg ConfigTransformer, nVocab, nClases int) []int {
	D := cfg.Oculto
	kvD := cfg.CabezasKV * (cfg.Oculto / cfg.Cabezas)
	I := cfg.Intermedio
	tamanos := make([]int, 0, 4+9*cfg.Capas)
	tamanos = append(tamanos, nVocab*D)
	for l := 0; l < cfg.Capas; l++ {
		tamanos = append(tamanos, D, D*D, D*kvD, D*kvD, D*D, D, D*I, D*I, I*D)
	}
	tamanos = append(tamanos, D, D*nClases, nClases)
	return tamanos
}

// GuardarPRIM escribe los pesos del clasificador en el
// formato PRIM: cabecera, vocabulario por id, clases,
// tensores float32 en el orden declarado y el SHA-256 de
// todo lo anterior como cierre. Un clasificador sin
// entrenar no se guarda: sus pesos son ruido de la semilla
// y el archivo diría una mentira con buena suma.
func (c *ClasificadorTransformer) GuardarPRIM(ruta string) error {
	if umbralPorDefecto(c.umbral) != c.umbral {
		return errors.New("primitivo: umbral no finito o fuera de rango; no se guarda")
	}
	if !c.listo || !c.entrenado {
		return errors.New("primitivo: no hay pesos entrenados que guardar")
	}
	// El vocabulario se escribe ordenado por id: el id es
	// la dirección del token en el embedding.
	porID := make([]string, len(c.vocab))
	for tok, id := range c.vocab {
		if id < 0 || id >= len(c.vocab) || porID[id] != "" {
			return errors.New("primitivo: el vocabulario no es contiguo; no se guarda")
		}
		porID[id] = tok
	}
	if len(porID) < 4 || porID[0] != TokenPad || porID[1] != TokenUnk ||
		porID[2] != TokenIni || porID[3] != TokenFin {
		return errors.New("primitivo: los tokens especiales no abren el vocabulario; no se guarda")
	}
	for _, tok := range porID {
		if len(tok) > 0xFFFF {
			return errors.New("primitivo: un token no cabe en el formato; no se guarda")
		}
	}
	for _, cl := range c.clases {
		if len(cl) > 0xFFFF {
			return errors.New("primitivo: una clase no cabe en el formato; no se guarda")
		}
	}
	tensores := c.tensores()
	tamanos := tamanosTensoresPRIM(c.config, len(porID), len(c.clases))
	if len(tensores) != len(tamanos) {
		return errors.New("primitivo: el registro de tensores no cuadra con la forma")
	}
	var total uint64
	for i, t := range tensores {
		if len(t) != tamanos[i] {
			return fmt.Errorf("primitivo: el tensor %d mide %d y la forma declara %d", i, len(t), tamanos[i])
		}
		for _, v := range t {
			if !finito64(v) || math.IsInf(float64(float32(v)), 0) {
				return errors.New("primitivo: peso no finito; no se guarda")
			}
		}
		total += uint64(len(t))
	}

	var buf bytes.Buffer
	var b2 [2]byte
	var b4 [4]byte
	var b8 [8]byte
	buf.WriteString(magiaPRIM)
	binary.LittleEndian.PutUint16(b2[:], versionPRIM)
	buf.Write(b2[:])
	binary.LittleEndian.PutUint32(b4[:], math.Float32bits(c.umbral))
	buf.Write(b4[:])
	for _, v := range []int{c.config.Capas, c.config.Oculto, c.config.Cabezas,
		c.config.CabezasKV, c.config.Intermedio, c.config.SecuenciaMax} {
		binary.LittleEndian.PutUint32(b4[:], uint32(int32(v)))
		buf.Write(b4[:])
	}
	binary.LittleEndian.PutUint32(b4[:], uint32(len(porID)))
	buf.Write(b4[:])
	for _, tok := range porID {
		binary.LittleEndian.PutUint16(b2[:], uint16(len(tok)))
		buf.Write(b2[:])
		buf.WriteString(tok)
	}
	binary.LittleEndian.PutUint32(b4[:], uint32(len(c.clases)))
	buf.Write(b4[:])
	for _, cl := range c.clases {
		binary.LittleEndian.PutUint16(b2[:], uint16(len(cl)))
		buf.Write(b2[:])
		buf.WriteString(cl)
	}
	binary.LittleEndian.PutUint64(b8[:], total)
	buf.Write(b8[:])
	for _, t := range tensores {
		for _, v := range t {
			binary.LittleEndian.PutUint32(b4[:], math.Float32bits(float32(v)))
			buf.Write(b4[:])
		}
	}
	suma := sha256.Sum256(buf.Bytes())
	buf.Write(suma[:])
	return utilidades.EscribirAtomico(ruta, buf.Bytes(), 0644)
}

// lectorPRIM recorre el cuerpo del archivo con la guarda
// puesta: cada lectura comprueba que el papel alcanza, y
// el primer descuadre queda anotado como error.
type lectorPRIM struct {
	datos []byte
	pos   int
	err   error
}

func (l *lectorPRIM) trozo(n int) []byte {
	if l.err != nil {
		return nil
	}
	if n < 0 || l.pos+n > len(l.datos) {
		l.err = errors.New("primitivo: el archivo se acaba a mitad de la lectura")
		return nil
	}
	b := l.datos[l.pos : l.pos+n]
	l.pos += n
	return b
}

func (l *lectorPRIM) u16() uint16 {
	b := l.trozo(2)
	if b == nil {
		return 0
	}
	return binary.LittleEndian.Uint16(b)
}

func (l *lectorPRIM) u32() uint32 {
	b := l.trozo(4)
	if b == nil {
		return 0
	}
	return binary.LittleEndian.Uint32(b)
}

func (l *lectorPRIM) u64() uint64 {
	b := l.trozo(8)
	if b == nil {
		return 0
	}
	return binary.LittleEndian.Uint64(b)
}

func (l *lectorPRIM) i32() int32 {
	return int32(l.u32())
}

func (l *lectorPRIM) f32() float32 {
	return math.Float32frombits(l.u32())
}

func (l *lectorPRIM) texto() string {
	n := int(l.u16())
	b := l.trozo(n)
	if b == nil {
		return ""
	}
	return string(b)
}

// CargarPRIM lee un archivo PRIM y devuelve el clasificador
// listo para Clasificar, sin entrenar nada. La suma se
// verifica ANTES de construir pieza alguna: magia, versión
// o SHA-256 que no cuadren son un error y el primitivo se
// declara ausente — jamás un pánico ni un modelo a medias.
func CargarPRIM(ruta string) (*ClasificadorTransformer, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	if len(datos) < 32 {
		return nil, errors.New("primitivo: el archivo es más corto que su propia suma")
	}
	cuerpo := datos[:len(datos)-32]
	firma := datos[len(datos)-32:]
	suma := sha256.Sum256(cuerpo)
	if !bytes.Equal(suma[:], firma) {
		return nil, errors.New("primitivo: la suma no cuadra; el primitivo se declara ausente")
	}
	l := &lectorPRIM{datos: cuerpo}
	if magia := string(l.trozo(4)); magia != magiaPRIM {
		return nil, fmt.Errorf("primitivo: la magia es %q y el formato manda %q", magia, magiaPRIM)
	}
	if v := l.u16(); v != versionPRIM {
		return nil, fmt.Errorf("primitivo: la versión es %d y este lector conoce la %d", v, versionPRIM)
	}
	umbral := l.f32()
	if umbralPorDefecto(umbral) != umbral {
		return nil, errors.New("primitivo: umbral del archivo no finito o fuera de rango")
	}
	cfg := ConfigTransformer{
		Capas:        int(l.i32()),
		Oculto:       int(l.i32()),
		Cabezas:      int(l.i32()),
		CabezasKV:    int(l.i32()),
		Intermedio:   int(l.i32()),
		SecuenciaMax: int(l.i32()),
	}
	if l.err != nil {
		return nil, l.err
	}
	if cfg.Capas <= 0 || cfg.Capas > 512 || cfg.Oculto <= 0 || cfg.Oculto > 65536 ||
		cfg.Cabezas <= 0 || cfg.CabezasKV <= 0 || cfg.Cabezas%cfg.CabezasKV != 0 ||
		cfg.Oculto%cfg.Cabezas != 0 || cfg.Intermedio <= 0 || cfg.Intermedio > 1048576 ||
		cfg.SecuenciaMax <= 0 || cfg.SecuenciaMax > 65536 {
		return nil, errors.New("primitivo: la configuración del archivo es imposible")
	}
	nVocab := int(l.u32())
	if l.err != nil {
		return nil, l.err
	}
	if nVocab < 4 || nVocab > 1048576 {
		return nil, errors.New("primitivo: el vocabulario del archivo es imposible")
	}
	porID := make([]string, nVocab)
	vocab := make(map[string]int, nVocab)
	for i := 0; i < nVocab; i++ {
		tok := l.texto()
		if l.err != nil {
			return nil, l.err
		}
		if _, repetido := vocab[tok]; repetido {
			return nil, fmt.Errorf("primitivo: el token %q viene dos veces", tok)
		}
		porID[i] = tok
		vocab[tok] = i
	}
	if porID[0] != TokenPad || porID[1] != TokenUnk || porID[2] != TokenIni || porID[3] != TokenFin {
		return nil, errors.New("primitivo: los tokens especiales no abren el vocabulario del archivo")
	}
	nClases := int(l.u32())
	if l.err != nil {
		return nil, l.err
	}
	if nClases <= 0 || nClases > 4096 {
		return nil, errors.New("primitivo: la lista de clases del archivo es imposible")
	}
	clases := make([]string, nClases)
	indiceClase := make(map[string]int, nClases)
	for i := 0; i < nClases; i++ {
		cl := l.texto()
		if l.err != nil {
			return nil, l.err
		}
		if _, repetida := indiceClase[cl]; repetida {
			return nil, fmt.Errorf("primitivo: la clase %q viene dos veces", cl)
		}
		clases[i] = cl
		indiceClase[cl] = i
	}
	totalDeclarado := l.u64()
	if l.err != nil {
		return nil, l.err
	}
	tamanos := tamanosTensoresPRIM(cfg, nVocab, nClases)
	var total uint64
	for _, n := range tamanos {
		total += uint64(n)
	}
	if total != totalDeclarado {
		return nil, fmt.Errorf("primitivo: el cuerpo declara %d pesos y la forma pide %d", totalDeclarado, total)
	}
	tensores := make([][]float64, len(tamanos))
	for i, n := range tamanos {
		crudo := l.trozo(4 * n)
		if crudo == nil {
			return nil, l.err
		}
		t := make([]float64, n)
		for j := range t {
			t[j] = float64(math.Float32frombits(binary.LittleEndian.Uint32(crudo[4*j:])))
			if !finito64(t[j]) {
				return nil, errors.New("primitivo: peso no finito en el archivo; se declara ausente")
			}
		}
		tensores[i] = t
	}
	if l.pos != len(l.datos) {
		return nil, errors.New("primitivo: sobran bytes al final del cuerpo")
	}

	c := &ClasificadorTransformer{
		umbral:      umbral,
		config:      cfg,
		epocas:      epocasTrans,
		tasa:        tasaTrans,
		vocab:       vocab,
		clases:      clases,
		indiceClase: indiceClase,
		listo:       true,
		entrenado:   true,
	}
	c.emb = tensores[0]
	c.capas = make([]capaTrans, cfg.Capas)
	sigue := 1
	for capa := range c.capas {
		cp := &c.capas[capa]
		cp.g1 = tensores[sigue]
		cp.wq = tensores[sigue+1]
		cp.wk = tensores[sigue+2]
		cp.wv = tensores[sigue+3]
		cp.wo = tensores[sigue+4]
		cp.g2 = tensores[sigue+5]
		cp.wPuerta = tensores[sigue+6]
		cp.wArriba = tensores[sigue+7]
		cp.wAbajo = tensores[sigue+8]
		sigue += 9
	}
	c.gFinal = tensores[sigue]
	c.wc = tensores[sigue+1]
	c.bc = tensores[sigue+2]
	// Las tablas de RoPE no son pesos: son la geometría de
	// las posiciones y se recalculan de la configuración,
	// con la misma fórmula con que preparar las levanta.
	mitad := (cfg.Oculto / cfg.Cabezas) / 2
	c.cosRope = make([]float64, cfg.SecuenciaMax*mitad)
	c.sinRope = make([]float64, cfg.SecuenciaMax*mitad)
	for t := 0; t < cfg.SecuenciaMax; t++ {
		for p := 0; p < mitad; p++ {
			ang := float64(t) * math.Pow(10000.0, -2*float64(p)/float64(cfg.Oculto/cfg.Cabezas))
			c.cosRope[t*mitad+p] = math.Cos(ang)
			c.sinRope[t*mitad+p] = math.Sin(ang)
		}
	}
	return c, nil
}

// AprenderConPerdidas enseña igual que Aprender — preparar
// y entrenar con las épocas del clasificador — y devuelve
// la pérdida del corpus antes y después de la crianza. Es
// la puerta del banco de entrenamiento (§4): la tarjeta de
// cada cerebro nace con esas dos cifras, y el Igor
// desplegado no entrena jamás.
func (c *ClasificadorTransformer) AprenderConPerdidas(ejemplos []Ejemplo) (float64, float64) {
	if len(ejemplos) == 0 {
		return math.Inf(1), math.Inf(1)
	}
	c.preparar(ejemplos)
	inicial := c.perdida(ejemplos)
	c.entrenar(ejemplos, c.epocas)
	return inicial, c.perdida(ejemplos)
}
