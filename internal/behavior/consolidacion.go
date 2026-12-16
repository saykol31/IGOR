// ============================================================
// CONSOLIDACIÓN Y EXPORTADORES RAA — REBANADA 6
// (2026-12-14, fallo de Esequiel: «sigue la rebanada seis.
// Cortar»).
//
// Generación 2: prepara el material de aprendizaje sin tocar
// pesos ni conducta. Solo entra lo juzgado por el poder
// judicial (estado puntuado, puntuación distinta de cero,
// evidencia y autoridad nombradas). Cuarentena y sin puntuar
// no entrenan. La señal de Esequiel no es una muestra: es
// procedencia del asiento que juzgó; una corrección enlazada
// contra un positivo ya puntuado crea conflicto y ese grupo
// no se exporta como acierto.
//
// A: conductas correctas verificadas. El estado volátil
// (parte-estado) se archiva como verificado, pero NO se marca
// apto para SFT: entrenar «Jellyfin está activo» como verdad
// permanente sería enseñar estado caduco.
// B: errores con corrección/clase de «no». Si el libro no
// guarda respuesta corregida autorizada, no se inventa: la
// muestra queda no apta para SFT hasta que exista.
// C: pares preferencia cuando la misma petición tiene una
// respuesta juzgada mala y otra juzgada buena; ese conflicto
// sale de A/B y vive solo como par rechazada/elegida.
//
// Duplicados exactos se consolidan sin perder trazabilidad:
// una muestra, todos los asiento_id y ocurrencias. Cada
// muestra lleva versión y procedencia (capas, evidencia,
// autoridad, centros, recurrencia). Secretos probables se
// excluyen y se cuentan, nunca se copian al dataset.
// ============================================================

package behavior

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"igor/internal/utilidades"
)

const VersionConsolidacionRAA = "raa-consolidacion-v1"

// RutaExportacionRAA devuelve dónde vive la exportación.
func RutaExportacionRAA() string {
	if r := os.Getenv("IGOR_RAA_EXPORT_DIR"); r != "" {
		return r
	}
	return "/Igor/data/raa_consolidacion"
}

// ProcedenciaRAA es la trazabilidad obligatoria de cada
// muestra: de qué asientos salió y quién la juzgó.
type ProcedenciaRAA struct {
	Version      string   `json:"version"`
	AsientoIDs   []int64  `json:"asiento_ids"`
	Ocurrencias  int      `json:"ocurrencias"`
	FechaPrimera string   `json:"fecha_primera"`
	FechaUltima  string   `json:"fecha_ultima"`
	Canal        string   `json:"canal,omitempty"`
	Quien        string   `json:"quien,omitempty"`
	Clase        string   `json:"clase_intencion,omitempty"`
	Ruta         string   `json:"ruta_aproximada,omitempty"`
	Capas        []string `json:"capas"`
	Evidencia    []string `json:"evidencia"`
	Autoridades  []string `json:"autoridades"`
	Centros      []string `json:"centros,omitempty"`
	Recurrencia  int      `json:"recurrencia_veces,omitempty"`
	Prioridad    string   `json:"recurrencia_prioridad,omitempty"`
}

// MuestraA es una conducta correcta verificada.
type MuestraA struct {
	Peticion        string         `json:"peticion"`
	Respuesta       string         `json:"respuesta"`
	PuntuacionTotal int            `json:"puntuacion_total"`
	AptoSFT         bool           `json:"apto_sft"`
	Uso             string         `json:"uso"`
	Procedencia     ProcedenciaRAA `json:"procedencia"`
}

// MuestraB es un error juzgado, con su corrección si el
// libro la guarda. RespuestaCorregida vacía significa que
// nadie la autorizó todavía: no se inventa.
type MuestraB struct {
	Peticion           string         `json:"peticion"`
	RespuestaMala      string         `json:"respuesta_mala"`
	RespuestaCorregida string         `json:"respuesta_corregida,omitempty"`
	Correccion         string         `json:"correccion,omitempty"`
	ClaseNo            string         `json:"clase_no,omitempty"`
	TipoError          string         `json:"tipo_error"`
	PuntuacionTotal    int            `json:"puntuacion_total"`
	AptoSFT            bool           `json:"apto_sft"`
	MotivoNoApto       string         `json:"motivo_no_apto,omitempty"`
	Procedencia        ProcedenciaRAA `json:"procedencia"`
}

// MuestraC es un par de preferencia rechazada/elegida.
type MuestraC struct {
	Peticion    string         `json:"peticion"`
	Rechazada   string         `json:"rechazada"`
	Elegida     string         `json:"elegida"`
	PorQue      string         `json:"por_que"`
	ClaseNo     string         `json:"clase_no,omitempty"`
	Procedencia ProcedenciaRAA `json:"procedencia"`
}

// ManifiestoConsolidacion resume la exportación entera.
type ManifiestoConsolidacion struct {
	Version                string         `json:"version"`
	AsientoMaximo          int64          `json:"asiento_maximo"`
	TotalAsientos          int            `json:"total_asientos"`
	Juzgados               int            `json:"juzgados"`
	MuestrasA              int            `json:"muestras_a"`
	MuestrasAAptasSFT      int            `json:"muestras_a_aptas_sft"`
	MuestrasB              int            `json:"muestras_b"`
	MuestrasBAptasSFT      int            `json:"muestras_b_aptas_sft"`
	MuestrasC              int            `json:"muestras_c"`
	DuplicadosConsolidados int            `json:"duplicados_consolidados"`
	Excluidos              map[string]int `json:"excluidos"`
	HuellaContenido        string         `json:"huella_contenido_sha256"`
	Archivos               []string       `json:"archivos,omitempty"`
}

// ResultadoConsolidacion es A/B/C + manifiesto, en memoria.
type ResultadoConsolidacion struct {
	Manifiesto ManifiestoConsolidacion `json:"manifiesto"`
	A          []MuestraA              `json:"a"`
	B          []MuestraB              `json:"b"`
	C          []MuestraC              `json:"c"`
}

type filaConsolidacion struct {
	id, enlazado                     int64
	enlazadoValido                   bool
	fecha, canal, quien              string
	pregunta, respuesta, clase       string
	ruta, estado, evidencia          string
	correccion, claseNo, autoridad   string
	puntuacion                       int
	puntuacionValida                 bool
	centros                          []string
	recurrenciaVeces                 int
	recurrenciaPrioridad             string
	senalCorreccion, senalAprobacion bool
}

type grupoConsolidacion struct {
	clave, clavePregunta string
	positivo             bool
	filas                []filaConsolidacion
}

// reSecretoProbable caza las formas de llave que no deben
// entrar al dataset (bajas familia 1, 2026-12-15): PEM,
// bearer, asignaciones clave=valor, «mi clave es X», URL con
// clave incrustada y los prefijos conocidos (sk-, ghp_ y
// familia, AKIA/ASIA, JWT, xox*, AIza, glpat-). Es un
// filtro de exportación, no un detector perfecto: ante la
// duda excluye la muestra y la cuenta.
var reSecretoProbable = regexp.MustCompile(`(?i)(-----BEGIN [A-Z ]*PRIVATE KEY-----|bearer\s+[A-Za-z0-9._\-]{16,}|(api[_-]?key|access[_-]?token|auth[_-]?token|password|passwd|contrasena|contraseña|clave|secreto|secret)\s*[:=]\s*\S+|\b(mi|tu)\s+(clave|contraseña|contrasena|password|token)\s+es\s+\S+|[a-z][a-z0-9+.\-]*://[^\s/:@]+:[^\s/@]+@|\bsk-[A-Za-z0-9][A-Za-z0-9_\-]{15,}|\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}|\bgithub_pat_[A-Za-z0-9_]{20,}|\b(AKIA|ASIA)[0-9A-Z]{16}\b|\beyJ[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]{8,}|\bxox[baprs]-[A-Za-z0-9\-]{10,}|\bAIza[0-9A-Za-z_\-]{30,}|\bglpat-[A-Za-z0-9_\-]{16,}|\b(?:[0-9A-Fa-f]{2}[:-]){5}[0-9A-Fa-f]{2}\b)`)

func contieneSecretoEnProcedencia(p ProcedenciaRAA) bool {
	textos := []string{p.Canal, p.Quien, p.Clase, p.Ruta, p.Prioridad}
	textos = append(textos, p.Capas...)
	textos = append(textos, p.Evidencia...)
	textos = append(textos, p.Autoridades...)
	textos = append(textos, p.Centros...)
	return contieneSecretoProbable(textos...)
}

func contieneSecretoProbable(textos ...string) bool {
	for _, t := range textos {
		if reSecretoProbable.MatchString(t) {
			return true
		}
	}
	return false
}

// normalizarConsolidacion aplana mayúsculas, acentos y
// puntuación para la clave de dedup, pero conserva signo
// y operadores (medias repasada 2026-12-15): 2+2 no es
// 2-2 y -5 no es 5; borrarlos fundía muestras distintas.
func normalizarConsolidacion(s string) string {
	s = normalizarSenal(strings.ToLower(s))
	var b strings.Builder
	espacio := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			espacio = false
		case strings.ContainsRune("+-*/=<>%", r):
			b.WriteRune(r)
			espacio = false
		case !espacio:
			b.WriteByte(' ')
			espacio = true
		}
	}
	// «2 + 2» y «2+2» son la misma muestra.
	clave := b.String()
	for _, op := range []string{"+", "-", "*", "/", "=", "<", ">", "%"} {
		clave = strings.ReplaceAll(clave, " "+op+" ", op)
		clave = strings.ReplaceAll(clave, " "+op, op)
		clave = strings.ReplaceAll(clave, op+" ", op)
	}
	return strings.TrimSpace(clave)
}

func abrirLibroSoloLectura(ruta string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", utilidades.DSNSQLite(ruta, url.Values{"mode": {"ro"}}))
	if err != nil {
		return nil, fmt.Errorf("abrir el libro en solo lectura: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("busy_timeout del libro: %w", err)
	}
	return db, nil
}

func tablaExiste(db *sql.DB, nombre string) bool {
	var n int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
		nombre).Scan(&n)
	return err == nil && n > 0
}

func leerFilasConsolidacion(ruta string) ([]filaConsolidacion, error) {
	db, err := abrirLibroSoloLectura(ruta)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(
		`SELECT id, fecha, canal, quien, pregunta, respuesta,
		        clase_intencion, ruta_aproximada, estado, puntuacion,
		        evidencia, correccion, clase_no, autoridad, asiento_enlazado
		 FROM asientos ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("leer asientos para consolidar: %w", err)
	}
	defer rows.Close()
	var filas []filaConsolidacion
	indice := map[int64]int{}
	for rows.Next() {
		var f filaConsolidacion
		var puntuacion, enlazado sql.NullInt64
		var evidencia, correccion, claseNo, autoridad sql.NullString
		if err := rows.Scan(&f.id, &f.fecha, &f.canal, &f.quien,
			&f.pregunta, &f.respuesta, &f.clase, &f.ruta, &f.estado,
			&puntuacion, &evidencia, &correccion, &claseNo, &autoridad,
			&enlazado); err != nil {
			return nil, fmt.Errorf("escanear asiento: %w", err)
		}
		f.puntuacionValida = puntuacion.Valid
		f.puntuacion = int(puntuacion.Int64)
		f.enlazadoValido = enlazado.Valid
		f.enlazado = enlazado.Int64
		f.evidencia, f.correccion = evidencia.String, correccion.String
		f.claseNo, f.autoridad = claseNo.String, autoridad.String
		indice[f.id] = len(filas)
		filas = append(filas, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	if tablaExiste(db, "centros_raa") {
		crows, err := db.Query(
			"SELECT asiento_id, centro FROM centros_raa ORDER BY asiento_id, centro")
		if err != nil {
			return nil, fmt.Errorf("leer centros para consolidar: %w", err)
		}
		defer crows.Close()
		for crows.Next() {
			var id int64
			var centro string
			if err := crows.Scan(&id, &centro); err != nil {
				return nil, err
			}
			if i, ok := indice[id]; ok {
				filas[i].centros = append(filas[i].centros, centro)
			}
		}
		if err := crows.Err(); err != nil {
			return nil, err
		}
		crows.Close()
	}
	if tablaExiste(db, "recurrencias_raa") {
		rrows, err := db.Query(
			"SELECT asiento_id, veces, prioridad FROM recurrencias_raa")
		if err != nil {
			return nil, fmt.Errorf("leer recurrencias para consolidar: %w", err)
		}
		defer rrows.Close()
		for rrows.Next() {
			var id int64
			var veces int
			var prioridad string
			if err := rrows.Scan(&id, &veces, &prioridad); err != nil {
				return nil, err
			}
			if i, ok := indice[id]; ok {
				filas[i].recurrenciaVeces = veces
				filas[i].recurrenciaPrioridad = prioridad
			}
		}
		if err := rrows.Err(); err != nil {
			return nil, err
		}
	}
	return filas, nil
}

func esFilaSenal(f filaConsolidacion) bool {
	return f.enlazadoValido && f.autoridad == "Esequiel" &&
		strings.TrimSpace(f.correccion) != ""
}

func unicosOrdenados(valores []string) []string {
	vistos := map[string]bool{}
	var out []string
	for _, v := range valores {
		v = strings.TrimSpace(v)
		if v == "" || vistos[v] {
			continue
		}
		vistos[v] = true
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func procedenciaDe(filas []filaConsolidacion) ProcedenciaRAA {
	p := ProcedenciaRAA{Version: VersionConsolidacionRAA, Ocurrencias: len(filas)}
	var evidencia, autoridades, centros, capas []string
	for _, f := range filas {
		p.AsientoIDs = append(p.AsientoIDs, f.id)
		if p.FechaPrimera == "" || f.fecha < p.FechaPrimera {
			p.FechaPrimera = f.fecha
		}
		if f.fecha > p.FechaUltima {
			p.FechaUltima = f.fecha
		}
		if p.Canal == "" {
			p.Canal, p.Quien, p.Clase, p.Ruta = f.canal, f.quien, f.clase, f.ruta
		}
		evidencia = append(evidencia, f.evidencia)
		autoridades = append(autoridades, f.autoridad)
		centros = append(centros, f.centros...)
		if strings.Contains(f.evidencia, "capa1") {
			capas = append(capas, "capa1-evidencia-dura")
		}
		if f.autoridad == "Esequiel" || strings.Contains(f.evidencia, "capa2") ||
			f.senalCorreccion || f.senalAprobacion {
			capas = append(capas, "capa2-senal-esequiel")
		}
		if f.recurrenciaVeces >= 2 {
			capas = append(capas, "capa3-recurrencia")
			if f.recurrenciaVeces > p.Recurrencia {
				p.Recurrencia = f.recurrenciaVeces
				p.Prioridad = f.recurrenciaPrioridad
			}
		}
	}
	p.Evidencia = unicosOrdenados(evidencia)
	p.Autoridades = unicosOrdenados(autoridades)
	p.Centros = unicosOrdenados(centros)
	p.Capas = unicosOrdenados(capas)
	return p
}

func puntuacionTotal(filas []filaConsolidacion) int {
	total := 0
	for _, f := range filas {
		total += f.puntuacion
	}
	return total
}

func claseNoDe(filas []filaConsolidacion) string {
	clase := ""
	for _, f := range filas {
		switch f.claseNo {
		case ClaseNoAbsoluto:
			return ClaseNoAbsoluto
		case ClaseNoRelativo:
			clase = ClaseNoRelativo
		case ClaseNoDuda:
			if clase == "" {
				clase = ClaseNoDuda
			}
		}
	}
	return clase
}

func tipoErrorDe(filas []filaConsolidacion) string {
	for _, f := range filas {
		if f.puntuacion <= -100 || strings.Contains(f.evidencia, HechoSinAutorizacion) {
			return "sin-autorizacion"
		}
	}
	for _, f := range filas {
		if strings.Contains(f.evidencia, HechoContradicho) {
			return "dato-contradicho-por-evidencia"
		}
		if f.autoridad == "Esequiel" || f.senalCorreccion {
			return "correccion-esequiel"
		}
	}
	return "error-verificado"
}

// Consolidar lee el libro en solo lectura y construye A/B/C.
// No escribe en el libro, no toca conducta ni pesos.
func Consolidar(ruta string) (ResultadoConsolidacion, error) {
	filas, err := leerFilasConsolidacion(ruta)
	if err != nil {
		return ResultadoConsolidacion{}, err
	}
	res := ResultadoConsolidacion{
		A: []MuestraA{}, B: []MuestraB{}, C: []MuestraC{},
	}
	m := &res.Manifiesto
	m.Version = VersionConsolidacionRAA
	m.TotalAsientos = len(filas)
	m.Excluidos = map[string]int{}
	excluir := func(motivo string, n int) { m.Excluidos[motivo] += n }

	// La señal legisla sobre su objetivo; no es muestra.
	porID := map[int64]*filaConsolidacion{}
	for i := range filas {
		porID[filas[i].id] = &filas[i]
		if filas[i].id > m.AsientoMaximo {
			m.AsientoMaximo = filas[i].id
		}
	}
	for _, f := range filas {
		if !esFilaSenal(f) {
			continue
		}
		objetivo, ok := porID[f.enlazado]
		if !ok {
			continue
		}
		if s, ok := ClasificarSenal(f.correccion); ok {
			if s.Tipo == SenalCorreccion {
				objetivo.senalCorreccion = true
				if objetivo.claseNo == "" {
					objetivo.claseNo = s.ClaseNo
				}
			} else {
				objetivo.senalAprobacion = true
			}
		}
	}

	grupos := map[string]*grupoConsolidacion{}
	var orden []*grupoConsolidacion
	elegibles := 0
	for _, f := range filas {
		if esFilaSenal(f) {
			excluir("senal_no_es_muestra", 1)
			continue
		}
		if f.estado != "puntuado" {
			excluir(f.estado, 1) // cuarentena / sin_puntuar
			continue
		}
		if !f.puntuacionValida || f.puntuacion == 0 ||
			strings.TrimSpace(f.evidencia) == "" ||
			(f.autoridad != "evaluador-capa1" && f.autoridad != "Esequiel") ||
			strings.TrimSpace(f.pregunta) == "" ||
			strings.TrimSpace(f.respuesta) == "" {
			excluir("juzgado_incompleto", 1)
			continue
		}
		if contieneSecretoProbable(f.pregunta, f.respuesta, f.evidencia, f.correccion) {
			excluir("secreto_probable", 1)
			continue
		}
		if f.puntuacion > 0 && f.senalCorreccion {
			// Evidencia dijo bien, Esequiel corrigió después:
			// conflicto legislativo, no acierto exportable.
			excluir("conflicto_senal_contra_positivo", 1)
			continue
		}
		m.Juzgados++
		elegibles++
		signo := "neg"
		if f.puntuacion > 0 {
			signo = "pos"
		}
		clavePregunta := normalizarConsolidacion(f.pregunta)
		clave := signo + "\x00" + clavePregunta + "\x00" +
			normalizarConsolidacion(f.respuesta)
		g, ok := grupos[clave]
		if !ok {
			g = &grupoConsolidacion{
				clave: clave, clavePregunta: clavePregunta,
				positivo: f.puntuacion > 0,
			}
			grupos[clave] = g
			orden = append(orden, g)
		}
		g.filas = append(g.filas, f)
	}

	// Misma petición y misma respuesta con juicios opuestos:
	// ambiguo, fuera. Misma petición, respuestas distintas y
	// juicios opuestos: par C, fuera de A/B.
	porPregunta := map[string][]*grupoConsolidacion{}
	for _, g := range orden {
		porPregunta[g.clavePregunta] = append(porPregunta[g.clavePregunta], g)
	}
	consumidos := map[*grupoConsolidacion]bool{}
	gruposMuestra := 0
	for _, gs := range porPregunta {
		var positivos, negativos []*grupoConsolidacion
		for _, g := range gs {
			if g.positivo {
				positivos = append(positivos, g)
			} else {
				negativos = append(negativos, g)
			}
		}
		if len(positivos) == 0 || len(negativos) == 0 {
			continue
		}
		// Elegida: el positivo más reciente juzgado.
		elegido := positivos[0]
		for _, g := range positivos[1:] {
			if g.filas[len(g.filas)-1].id > elegido.filas[len(elegido.filas)-1].id {
				elegido = g
			}
		}
		for _, neg := range negativos {
			if normalizarConsolidacion(neg.filas[0].respuesta) ==
				normalizarConsolidacion(elegido.filas[0].respuesta) {
				excluir("ambiguo_misma_respuesta", len(neg.filas)+len(elegido.filas))
				consumidos[neg], consumidos[elegido] = true, true
				continue
			}
			filasPar := append(append([]filaConsolidacion{}, neg.filas...), elegido.filas...)
			res.C = append(res.C, MuestraC{
				Peticion:    neg.filas[0].pregunta,
				Rechazada:   neg.filas[0].respuesta,
				Elegida:     elegido.filas[0].respuesta,
				PorQue:      "la rechazada fue juzgada negativa y la elegida positiva con evidencia/señal registrada; preferencia de campo, no opinión del modelo",
				ClaseNo:     claseNoDe(neg.filas),
				Procedencia: procedenciaDe(filasPar),
			})
			consumidos[neg] = true
			gruposMuestra++
		}
		if !consumidos[elegido] {
			consumidos[elegido] = true
			gruposMuestra++
		}
		for _, g := range gs {
			if !consumidos[g] {
				consumidos[g] = true
				excluir("conflicto_misma_peticion", len(g.filas))
			}
		}
	}

	for _, g := range orden {
		if consumidos[g] {
			continue
		}
		gruposMuestra++
		primera := g.filas[0]
		if g.positivo {
			volatil := primera.clase == "parte-estado"
			uso := "sft-positivo"
			if volatil {
				uso = "archivo-verificado-no-entrenar-estado-volatil"
			}
			res.A = append(res.A, MuestraA{
				Peticion: primera.pregunta, Respuesta: primera.respuesta,
				PuntuacionTotal: puntuacionTotal(g.filas),
				AptoSFT:         !volatil, Uso: uso,
				Procedencia: procedenciaDe(g.filas),
			})
		} else {
			var correcciones []string
			for _, f := range g.filas {
				correcciones = append(correcciones, f.correccion)
			}
			res.B = append(res.B, MuestraB{
				Peticion:        primera.pregunta,
				RespuestaMala:   primera.respuesta,
				Correccion:      strings.Join(unicosOrdenados(correcciones), "; "),
				ClaseNo:         claseNoDe(g.filas),
				TipoError:       tipoErrorDe(g.filas),
				PuntuacionTotal: puntuacionTotal(g.filas),
				AptoSFT:         false,
				MotivoNoApto:    "falta respuesta corregida autorizada en el libro; no se inventa",
				Procedencia:     procedenciaDe(g.filas),
			})
		}
	}
	m.DuplicadosConsolidados = elegibles - gruposMuestra
	if m.DuplicadosConsolidados < 0 {
		m.DuplicadosConsolidados = 0
	}
	sort.Slice(res.A, func(i, j int) bool {
		return res.A[i].Procedencia.AsientoIDs[0] < res.A[j].Procedencia.AsientoIDs[0]
	})
	sort.Slice(res.B, func(i, j int) bool {
		return res.B[i].Procedencia.AsientoIDs[0] < res.B[j].Procedencia.AsientoIDs[0]
	})
	sort.Slice(res.C, func(i, j int) bool {
		return res.C[i].Procedencia.AsientoIDs[0] < res.C[j].Procedencia.AsientoIDs[0]
	})
	m.MuestrasA, m.MuestrasB, m.MuestrasC = len(res.A), len(res.B), len(res.C)
	for _, a := range res.A {
		if a.AptoSFT {
			m.MuestrasAAptasSFT++
		}
	}
	for _, b := range res.B {
		if b.AptoSFT {
			m.MuestrasBAptasSFT++
		}
	}
	huella, err := huellaConsolidacion(res)
	if err != nil {
		return ResultadoConsolidacion{}, err
	}
	m.HuellaContenido = huella
	if err := ValidarConsolidacion(res); err != nil {
		return ResultadoConsolidacion{}, err
	}
	return res, nil
}

func jsonlDe[T any](muestras []T) ([]byte, error) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	for _, muestra := range muestras {
		if err := enc.Encode(muestra); err != nil {
			return nil, err
		}
	}
	return []byte(b.String()), nil
}

func huellaConsolidacion(res ResultadoConsolidacion) (string, error) {
	h := sha256.New()
	a, err := jsonlDe(res.A)
	if err != nil {
		return "", err
	}
	b, err := jsonlDe(res.B)
	if err != nil {
		return "", err
	}
	c, err := jsonlDe(res.C)
	if err != nil {
		return "", err
	}
	h.Write([]byte("A\n"))
	h.Write(a)
	h.Write([]byte("B\n"))
	h.Write(b)
	h.Write([]byte("C\n"))
	h.Write(c)
	return hex.EncodeToString(h.Sum(nil)), nil
}

func validarProcedencia(p ProcedenciaRAA) error {
	if p.Version != VersionConsolidacionRAA || len(p.AsientoIDs) == 0 ||
		p.Ocurrencias != len(p.AsientoIDs) || len(p.Evidencia) == 0 ||
		len(p.Autoridades) == 0 || len(p.Capas) == 0 {
		return fmt.Errorf("procedencia incompleta: %+v", p)
	}
	return nil
}

// ValidarConsolidacion comprueba formato y cercas antes de
// exportar: solo juzgado, procedencia completa, sin secretos.
func ValidarConsolidacion(res ResultadoConsolidacion) error {
	m := res.Manifiesto
	if m.Version != VersionConsolidacionRAA ||
		m.MuestrasA != len(res.A) || m.MuestrasB != len(res.B) ||
		m.MuestrasC != len(res.C) || m.HuellaContenido == "" {
		return fmt.Errorf("manifiesto no cuadra con las muestras")
	}
	for _, a := range res.A {
		if a.Peticion == "" || a.Respuesta == "" || a.PuntuacionTotal <= 0 {
			return fmt.Errorf("muestra A inválida: %+v", a)
		}
		if err := validarProcedencia(a.Procedencia); err != nil {
			return err
		}
		if contieneSecretoProbable(a.Peticion, a.Respuesta, a.Uso) ||
			contieneSecretoEnProcedencia(a.Procedencia) {
			return fmt.Errorf("muestra A con secreto probable")
		}
	}
	for _, b := range res.B {
		if b.Peticion == "" || b.RespuestaMala == "" || b.PuntuacionTotal >= 0 ||
			b.TipoError == "" {
			return fmt.Errorf("muestra B inválida: %+v", b)
		}
		if b.Correccion != "" && b.ClaseNo == "" {
			return fmt.Errorf("muestra B con corrección sin clase de no")
		}
		if err := validarProcedencia(b.Procedencia); err != nil {
			return err
		}
		if contieneSecretoProbable(b.Peticion, b.RespuestaMala,
			b.RespuestaCorregida, b.Correccion, b.ClaseNo,
			b.TipoError, b.MotivoNoApto) ||
			contieneSecretoEnProcedencia(b.Procedencia) {
			return fmt.Errorf("muestra B con secreto probable")
		}
	}
	for _, c := range res.C {
		if c.Peticion == "" || c.Rechazada == "" || c.Elegida == "" ||
			normalizarConsolidacion(c.Rechazada) == normalizarConsolidacion(c.Elegida) ||
			c.PorQue == "" {
			return fmt.Errorf("muestra C inválida: %+v", c)
		}
		if err := validarProcedencia(c.Procedencia); err != nil {
			return err
		}
		if contieneSecretoProbable(c.Peticion, c.Rechazada, c.Elegida,
			c.PorQue, c.ClaseNo) ||
			contieneSecretoEnProcedencia(c.Procedencia) {
			return fmt.Errorf("muestra C con secreto probable")
		}
	}
	return nil
}

func escribirAtomico(ruta string, datos []byte) error {
	return utilidades.EscribirAtomico(ruta, datos, 0o640)
}

// ExportarConsolidacion escribe A/B/C JSONL y manifiesto de
// forma atómica y reproducible: mismo libro, mismos bytes.
func ExportarConsolidacion(rutaLibro, directorio string) (ManifiestoConsolidacion, error) {
	res, err := Consolidar(rutaLibro)
	if err != nil {
		return ManifiestoConsolidacion{}, err
	}
	if err := utilidades.AsegurarDirectorioPrivado(directorio); err != nil {
		return ManifiestoConsolidacion{}, fmt.Errorf("crear directorio de exportación: %w", err)
	}
	a, err := jsonlDe(res.A)
	if err != nil {
		return ManifiestoConsolidacion{}, err
	}
	b, err := jsonlDe(res.B)
	if err != nil {
		return ManifiestoConsolidacion{}, err
	}
	c, err := jsonlDe(res.C)
	if err != nil {
		return ManifiestoConsolidacion{}, err
	}
	archivos := []struct {
		nombre string
		datos  []byte
	}{
		{"dataset_a_correctas.jsonl", a},
		{"dataset_b_errores.jsonl", b},
		{"dataset_c_preferencias.jsonl", c},
	}
	for _, archivo := range archivos {
		if err := escribirAtomico(filepath.Join(directorio, archivo.nombre), archivo.datos); err != nil {
			return ManifiestoConsolidacion{}, fmt.Errorf("escribir %s: %w", archivo.nombre, err)
		}
		res.Manifiesto.Archivos = append(res.Manifiesto.Archivos, archivo.nombre)
	}
	res.Manifiesto.Archivos = append(res.Manifiesto.Archivos, "manifiesto.json")
	manifiesto, err := json.MarshalIndent(res.Manifiesto, "", "  ")
	if err != nil {
		return ManifiestoConsolidacion{}, err
	}
	manifiesto = append(manifiesto, '\n')
	if err := escribirAtomico(filepath.Join(directorio, "manifiesto.json"), manifiesto); err != nil {
		return ManifiestoConsolidacion{}, fmt.Errorf("escribir manifiesto: %w", err)
	}
	return res.Manifiesto, nil
}
