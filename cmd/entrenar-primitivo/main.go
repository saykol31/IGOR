// ============================================================
// ENTRENAR-PRIMITIVO — EL BANCO DE ENTRENAMIENTO DEL
// CEREBRO PRIMITIVO (REBANADA 3).
//
// Entrenar es trabajo de banco, fuera de Igor, siempre
// (§4 de la especificación): esta herramienta lee un
// corpus JSONL, cría un ClasificadorTransformer en la CPU
// y lo examina contra la tabla de seis filas de Esequiel
// más las frases retenidas. Los pesos solo se escriben si
// la tabla pasa ENTERA; la tarjeta nace en todo caso, con
// el corpus y su suma, la configuración, las pérdidas y
// el resultado del examen — si un cerebro se equivoca en
// la casa, se puede saber con qué fue criado.
//
// La cuarentena no se enseña jamás: sus líneas se cuentan
// y se reportan como excluidas, y nada más.
// ============================================================

package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"igor/internal/brain"
	"igor/internal/utilidades"
)

// lineaCorpus es una fila del corpus JSONL: el acontecimiento
// (tipo, origen, texto, campos) y la nota que Esequiel le
// puso (clase, avisa, motor, etiqueta).
type lineaCorpus struct {
	Tipo     string            `json:"tipo"`
	Origen   string            `json:"origen"`
	Texto    string            `json:"texto"`
	Campos   map[string]string `json:"campos"`
	Clase    string            `json:"clase"`
	Avisa    bool              `json:"avisa"`
	Motor    bool              `json:"motor"`
	Etiqueta string            `json:"etiqueta"`
}

// examenTarjeta es el resultado del examen tal como queda
// escrito en la tarjeta de los pesos.
type examenTarjeta struct {
	Tabla     string   `json:"tabla"`
	Fallos    []string `json:"fallos,omitempty"`
	Retenidas string   `json:"retenidas"`
}

// tarjeta es la ficha de nacimiento de un cerebro: con qué
// corpus fue criado (y su suma), con qué forma, cuánto
// bajó la pérdida y cómo salió en el examen.
type tarjeta struct {
	Fecha               string         `json:"fecha"`
	Corpus              string         `json:"corpus"`
	CorpusSHA256        string         `json:"corpus_sha256"`
	Ejemplos            int            `json:"ejemplos"`
	Entrenados          int            `json:"entrenados"`
	Retenidos           int            `json:"retenidos"`
	ExcluidosCuarentena int            `json:"excluidos_cuarentena"`
	Configuracion       map[string]int `json:"configuracion"`
	PerdidaInicial      float64        `json:"perdida_inicial"`
	PerdidaFinal        float64        `json:"perdida_final"`
	Examen              examenTarjeta  `json:"examen"`
	Pesos               string         `json:"pesos,omitempty"`
}

func morir(formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "entrenar-primitivo: "+formato+"\n", args...)
	os.Exit(2)
}

// leerCorpus lee el JSONL entero y devuelve las líneas, los
// ejemplos listos para enseñar y la suma del archivo.
func leerCorpus(ruta string) ([]lineaCorpus, []brain.Ejemplo, string, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, nil, "", err
	}
	suma := sha256.Sum256(datos)
	var lineas []lineaCorpus
	var ejemplos []brain.Ejemplo
	sc := bufio.NewScanner(bytes.NewReader(datos))
	sc.Buffer(make([]byte, 0, 65536), 1048576)
	numero := 0
	for sc.Scan() {
		numero++
		crudo := bytes.TrimSpace(sc.Bytes())
		if len(crudo) == 0 {
			continue
		}
		var l lineaCorpus
		if err := json.Unmarshal(crudo, &l); err != nil {
			return nil, nil, "", fmt.Errorf("línea %d: %v", numero, err)
		}
		if l.Texto == "" || l.Clase == "" {
			return nil, nil, "", fmt.Errorf("línea %d: falta el texto o la clase", numero)
		}
		lineas = append(lineas, l)
		ejemplos = append(ejemplos, brain.Ejemplo{
			Evento: brain.Evento{Tipo: l.Tipo, Origen: l.Origen, Texto: l.Texto, Campos: l.Campos},
			Clase:  l.Clase,
		})
	}
	if err := sc.Err(); err != nil {
		return nil, nil, "", err
	}
	return lineas, ejemplos, hex.EncodeToString(suma[:]), nil
}

// contarCuarentena cuenta las líneas con contenido del
// archivo de cuarentena: son los dudosos, y lo dudoso no
// se enseña — se cuenta y se reporta, nada más.
func contarCuarentena(ruta string) (int, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return 0, err
	}
	n := 0
	sc := bufio.NewScanner(bytes.NewReader(datos))
	sc.Buffer(make([]byte, 0, 65536), 1048576)
	for sc.Scan() {
		if len(bytes.TrimSpace(sc.Bytes())) > 0 {
			n++
		}
	}
	return n, sc.Err()
}

// filaExamen es una fila de la tabla de Esequiel con su
// acontecimiento canónico: la misma puerta de las pruebas.
type filaExamen struct {
	nombre string
	ev     brain.Evento
	clase  string
	avisa  bool
	motor  bool
}

func filasExamen() []filaExamen {
	return []filaExamen{
		{"NAS funcionando normalmente",
			brain.Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"},
			brain.ClaseNormal, false, false},
		{"Correo recibido",
			brain.Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de Newegg"},
			brain.ClaseCorreo, false, false},
		{"Disco próximo al límite",
			brain.Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 77%"},
			brain.ClaseDiscoLimite, true, false},
		{"Servicio autorizado caído",
			brain.Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "La Legion no responde"},
			brain.ClaseServicioCaido, true, false},
		{"Anomalía importante",
			brain.Evento{Tipo: "orden", Origen: "ventana", Texto: "¿qué hago con el disco de 10 TB?"},
			brain.ClaseAnomalia, true, true},
		{"Qwen principal caído",
			brain.Evento{Tipo: "motor", Origen: "failover", Texto: "Qwen principal caído"},
			brain.ClaseMotorCaido, true, false},
	}
}

// rutaCanonica deja una ruta comparable: absoluta y con los
// enlaces simbólicos resueltos cuando el destino existe.
func rutaCanonica(ruta string) string {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return filepath.Clean(ruta)
	}
	if resuelta, err := filepath.EvalSymlinks(abs); err == nil {
		return resuelta
	}
	return abs
}

// mismaRuta dice si dos rutas nombran el mismo archivo: por
// nombre canónico (./, ../, enlaces simbólicos) o por identidad
// en disco (enlaces duros, que el nombre no delata).
func mismaRuta(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if rutaCanonica(a) == rutaCanonica(b) {
		return true
	}
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

// validarRutas para la corrida antes de leer ni escribir nada
// si una salida coincide con una entrada (bajas familia 9):
// entrenar no puede comerse el corpus ni la cuarentena que lo
// crió, ni la tarjeta puede pisar los pesos que ampara.
func validarRutas(corpus, cuarentena, salida, rutaTarjeta string) error {
	for _, par := range []struct{ salida, entrada, que string }{
		{salida, corpus, "la salida de pesos coincide con el corpus"},
		{salida, cuarentena, "la salida de pesos coincide con la cuarentena"},
		{rutaTarjeta, corpus, "la tarjeta coincide con el corpus"},
		{rutaTarjeta, cuarentena, "la tarjeta coincide con la cuarentena"},
		{rutaTarjeta, salida, "la tarjeta coincide con la salida de pesos"},
	} {
		if mismaRuta(par.salida, par.entrada) {
			return fmt.Errorf("%s (%s): no se sobrescribe", par.que, par.salida)
		}
	}
	return nil
}

// publicarResultados escribe los pesos (si la tabla pasó) y la
// tarjeta, juntos o ninguno (bajas familia 9). La pérdida no
// finita para antes de tocar nada: el JSON no puede codificar
// NaN ni Inf y antes los pesos nacían huérfanos cuando la
// tarjeta moría al codificarse. Si la tarjeta no se puede
// escribir, los pesos recién escritos se retiran; si los pesos
// fallan a medias, el pedazo se retira y no nace tarjeta.
func publicarResultados(t tarjeta, salida, rutaTarjeta string, tablaOK bool, guardar func(string) error) error {
	if math.IsNaN(t.PerdidaInicial) || math.IsInf(t.PerdidaInicial, 0) ||
		math.IsNaN(t.PerdidaFinal) || math.IsInf(t.PerdidaFinal, 0) {
		return fmt.Errorf("pérdida no finita (inicial=%v final=%v): no se escriben pesos ni tarjeta",
			t.PerdidaInicial, t.PerdidaFinal)
	}
	if tablaOK {
		t.Pesos = salida
	}
	escrito, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return fmt.Errorf("armando la tarjeta: %w", err)
	}
	if tablaOK {
		if err := guardar(salida); err != nil {
			_ = os.Remove(salida)
			return fmt.Errorf("guardando los pesos: %w", err)
		}
	}
	if err := utilidades.EscribirAtomico(rutaTarjeta, append(escrito, 0x0A), 0o644); err != nil {
		if tablaOK {
			if errRetirar := os.Remove(salida); errRetirar != nil {
				return fmt.Errorf("escribiendo la tarjeta: %w (y los pesos no se pudieron retirar: %v)", err, errRetirar)
			}
			return fmt.Errorf("escribiendo la tarjeta: %w (pesos retirados para no dejarlos sin tarjeta)", err)
		}
		return fmt.Errorf("escribiendo la tarjeta: %w", err)
	}
	return nil
}

func main() {
	corpusRuta := flag.String("corpus", "", "ruta del corpus JSONL (obligatoria)")
	cuarentenaRuta := flag.String("cuarentena", "", "ruta del JSONL de cuarentena (opcional; se cuenta, no se enseña)")
	salida := flag.String("salida", "", "ruta del archivo .prim a escribir si el examen pasa")
	tarjetaRuta := flag.String("tarjeta", "", "ruta de la tarjeta JSON (por defecto: la salida más .tarjeta.json)")
	flag.Parse()
	if *corpusRuta == "" {
		morir("falta -corpus")
	}
	if *salida == "" {
		morir("falta -salida")
	}
	rutaTarjeta := *tarjetaRuta
	if rutaTarjeta == "" {
		rutaTarjeta = *salida + ".tarjeta.json"
	}
	if err := validarRutas(*corpusRuta, *cuarentenaRuta, *salida, rutaTarjeta); err != nil {
		morir("%v", err)
	}

	lineas, ejemplos, sumaCorpus, err := leerCorpus(*corpusRuta)
	if err != nil {
		morir("leyendo el corpus: %v", err)
	}
	if len(ejemplos) == 0 {
		morir("el corpus no trae ejemplos")
	}
	// La nota de cada línea se coteja con LA TABLA: los bits
	// salen de la tabla, no de la línea, y un desacuerdo es
	// un aviso del banco, no un cambio de política.
	avisos := 0
	for _, l := range lineas {
		fila, ok := brain.FilaDeClase(l.Clase)
		if !ok {
			fmt.Printf("aviso: la clase %q no está en LA TABLA; sus veredictos caerán en anomalía\n", l.Clase)
			avisos++
		} else if fila.Avisa != l.Avisa || fila.Motor != l.Motor {
			fmt.Printf("aviso: %q trae avisa=%v motor=%v y LA TABLA manda avisa=%v motor=%v; manda la tabla\n",
				l.Texto, l.Avisa, l.Motor, fila.Avisa, fila.Motor)
			avisos++
		}
	}
	excluidos := 0
	if *cuarentenaRuta != "" {
		excluidos, err = contarCuarentena(*cuarentenaRuta)
		if err != nil {
			morir("leyendo la cuarentena: %v", err)
		}
	}

	// El reparto del examen: cada quinta fila se retiene y
	// solo se examina con ella; jamás se examina con lo
	// entrenado. Un corpus demasiado chico no se reparte:
	// se entrena con todo y el examen lo dice.
	var entrenados, retenidos []brain.Ejemplo
	repartido := len(ejemplos) >= 10
	if repartido {
		for i, ej := range ejemplos {
			if i%5 == 4 {
				retenidos = append(retenidos, ej)
			} else {
				entrenados = append(entrenados, ej)
			}
		}
	} else {
		entrenados = ejemplos
	}

	cfg := brain.ConfigTransformerMinima()
	c := brain.NuevoClasificadorTransformer(0.5)
	inicial, final := c.AprenderConPerdidas(entrenados)

	// El examen: la tabla entera, y después las retenidas.
	var fallos []string
	for _, f := range filasExamen() {
		v := c.Clasificar(f.ev)
		if v.Clase != f.clase || v.Avisa != f.avisa || v.Motor != f.motor {
			fallos = append(fallos, fmt.Sprintf("%s: veredicto clase=%s avisa=%v motor=%v; la tabla manda clase=%s avisa=%v motor=%v",
				f.nombre, v.Clase, v.Avisa, v.Motor, f.clase, f.avisa, f.motor))
		}
	}
	tablaOK := len(fallos) == 0
	aciertos := 0
	for _, ej := range retenidos {
		if c.Clasificar(ej.Evento).Clase == ej.Clase {
			aciertos++
		}
	}

	t := tarjeta{
		Fecha:               time.Now().Format(time.RFC3339),
		Corpus:              *corpusRuta,
		CorpusSHA256:        sumaCorpus,
		Ejemplos:            len(ejemplos),
		Entrenados:          len(entrenados),
		Retenidos:           len(retenidos),
		ExcluidosCuarentena: excluidos,
		Configuracion: map[string]int{
			"capas": cfg.Capas, "oculto": cfg.Oculto, "cabezas": cfg.Cabezas,
			"cabezas_kv": cfg.CabezasKV, "intermedio": cfg.Intermedio, "secuencia_max": cfg.SecuenciaMax,
		},
		PerdidaInicial: inicial,
		PerdidaFinal:   final,
	}
	if tablaOK {
		t.Examen.Tabla = "6/6"
	} else {
		t.Examen.Tabla = fmt.Sprintf("%d/6", 6-len(fallos))
		t.Examen.Fallos = fallos
	}
	if repartido {
		t.Examen.Retenidas = fmt.Sprintf("%d/%d", aciertos, len(retenidos))
	} else {
		t.Examen.Retenidas = "sin retener: corpus demasiado chico para repartir"
	}

	// Los pesos solo nacen si la tabla pasó entera, y nacen
	// junto con su tarjeta o no nace ninguno de los dos.
	if err := publicarResultados(t, *salida, rutaTarjeta, tablaOK, c.GuardarPRIM); err != nil {
		morir("%v", err)
	}
	pesosEscritos := tablaOK

	fmt.Println("Banco de entrenamiento del primitivo")
	fmt.Printf("  corpus:         %s (%d ejemplos)\n", *corpusRuta, len(ejemplos))
	fmt.Printf("  sha256:         %s\n", sumaCorpus)
	if *cuarentenaRuta != "" {
		fmt.Printf("  cuarentena:     %d excluidos (no se enseñan)\n", excluidos)
	}
	if repartido {
		fmt.Printf("  entrenamiento:  %d ejemplos, %d retenidos para el examen\n", len(entrenados), len(retenidos))
	} else {
		fmt.Printf("  entrenamiento:  %d ejemplos, sin retener (corpus demasiado chico)\n", len(entrenados))
	}
	fmt.Printf("  pérdida:        %.4f → %.4f\n", inicial, final)
	fmt.Printf("  examen (tabla): %s\n", t.Examen.Tabla)
	for _, f := range fallos {
		fmt.Printf("    fallo: %s\n", f)
	}
	fmt.Printf("  examen (retenidas): %s\n", t.Examen.Retenidas)
	if avisos > 0 {
		fmt.Printf("  avisos de cotejo contra LA TABLA: %d\n", avisos)
	}
	if pesosEscritos {
		fmt.Printf("  pesos:          %s\n", *salida)
	} else {
		fmt.Println("  pesos:          NO se escriben — la tabla no pasó entera")
	}
	fmt.Printf("  tarjeta:        %s\n", rutaTarjeta)
	if !tablaOK {
		os.Exit(1)
	}
}
