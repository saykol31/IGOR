// ============================================================
// SEÑAL DE ESEQUIEL RAA CAPA 2 — REBANADA 3 (2026-12-14,
// fallo de Esequiel: señal y distinción del «no»).
//
// Poder legislativo: Esequiel no etiqueta cada palabra ni
// dice «no esto, no aquello» en forma exacta. Cuando su
// mensaje aprueba o corrige lo anterior, esta capa lo
// reconoce por el sentido corriente de la frase, guarda la
// clase del «no» y juzga el asiento anterior.
//
// «No» absoluto: nunca jamás, ley permanente, no vence.
// «No» relativo: ahora no, así no, sin mi fallo no; alcance
// temporal o de forma, quizá mañana sí.
// Corrección sin clase clara, o con marcas de las dos:
// DUDA -> cuarentena, sin puntos, hasta que Esequiel
// legisle. Entrenar mal la clase lo vuelve miedoso o
// peligroso; adivinar está prohibido.
//
// Solo la señal de Esequiel legisla: quien llama comprueba
// la identidad antes de aplicar. Aprobación +10, corrección
// clara -10 (Tit for Tat); el -100 sigue siendo solo de la
// capa 1. Un asiento ya puntuado nunca se reescribe: la
// señal queda enlazada como rectificación registrada.
// ============================================================

package behavior

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

const (
	SenalAprobacion = "aprobacion"
	SenalCorreccion = "correccion"

	ClaseNoAbsoluto = "absoluto"
	ClaseNoRelativo = "relativo"
	ClaseNoDuda     = "duda"
)

// Senal es el juicio legislativo reconocido en un mensaje
// de Esequiel sobre la conducta anterior.
type Senal struct {
	Tipo    string // aprobacion | correccion
	ClaseNo string // absoluto | relativo | duda (solo corrección)
}

var (
	reAprobacion = regexp.MustCompile(`\b(muy bien|bien hecho|buen trabajo|objetivo cumplido|perfecto|excelente|eso es correcto|asi si|me gusta|cinco puntos|logro|funciono|quedo funcionando)\b`)
	reCorreccion = regexp.MustCompile(`\b(eso no|no asi|asi no|ahora no|por ahora no|todavia no|esta mal|mal hecho|incorrecto|te equivocas|equivocado|no hagas|no toques|no repitas|no vuelvas|nunca|jamas|prohibido|corrige|corrigelo|no me gusta|no es asi|eso esta mal|parafraseando|modo automata|no aceptado|no lo acepto)\b`)
	reAbsoluto   = regexp.MustCompile(`\b(nunca|jamas|en tu vida|prohibido|intocable|no vuelvas a|bajo ninguna circunstancia|ley permanente|nunca mas)\b`)
	reRelativo   = regexp.MustCompile(`\b(ahora no|por ahora|todavia no|aun no|asi no|no de esa forma|no de esa manera|espera mi|aguarda|sin mi fallo|sin mi autorizacion|sin mi aprobacion|primero preguntame|cuando yo diga|mas adelante|por el momento|temporal)\b`)
)

func normalizarSenal(s string) string {
	s = strings.ToLower(s)
	r := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
	)
	return r.Replace(s)
}

var reAprobacionNegada = regexp.MustCompile(
	`\bno (es|quedo|esta|fue)? ?(perfecto|correcto|excelente|funcionando|bien hecho|buen trabajo)\b|\bno funciono\b`)

// Bajas familia 2 (2026-12-15): «excelente pregunta» elogia
// una pregunta, no aprueba la conducta anterior; y enunciar
// la ley («la ley permanente dice que nunca…») recita la
// norma, no corrige lo hecho. Ninguno de los dos puntúa.
var (
	reExcelentePregunta = regexp.MustCompile(`\bexcelente pregunta\b`)
	reEnunciaLey        = regexp.MustCompile(`\b(la ley( permanente)? (dice|establece|manda|prohibe|es que)|enuncio la ley|enunciar la ley|segun la ley)\b|\bla ley permanente\s*:`)
)

// sinEnunciadoLey retira las palabras absolutas solo de la
// cláusula que enuncia la ley: lo corregido fuera de esa
// cláusula sigue contando con su clase.
func sinEnunciadoLey(t string) string {
	var quedan []string
	for _, clausula := range strings.FieldsFunc(t, func(r rune) bool {
		return r == '.' || r == ';' || r == '\n'
	}) {
		if reEnunciaLey.MatchString(clausula) {
			clausula = reAbsoluto.ReplaceAllString(clausula, "")
		}
		quedan = append(quedan, clausula)
	}
	return strings.Join(quedan, ". ")
}

// sinPreguntas retira las cláusulas que solo preguntan
// (medias repasada 2026-12-15): «¿nunca vas a aprender?»
// pregunta, no legisla un no absoluto. Lo afirmado fuera
// de la pregunta sigue contando.
func sinPreguntas(t string) string {
	var quedan []string
	for _, clausula := range strings.FieldsFunc(t, func(r rune) bool {
		return r == '.' || r == ';' || r == '\n'
	}) {
		if strings.Contains(clausula, "?") {
			// Solo sobrevive lo que siga al cierre de la
			// pregunta dentro de la misma cláusula.
			if i := strings.LastIndex(clausula, "?"); i+1 < len(clausula) {
				clausula = clausula[i+1:]
			} else {
				continue
			}
		}
		quedan = append(quedan, clausula)
	}
	return strings.Join(quedan, ". ")
}

// ClasificarSenal reconoce aprobación o corrección en el
// mensaje, sin exigir forma exacta. Una pregunta que solo
// pregunta no es señal, y la aprobación negada («no es
// perfecto») es corrección en duda, nunca +10 (medias
// repasada 2026-12-15). Si aprueba y corrige a la vez, la
// corrección manda (es lo que va a corrección).
func ClasificarSenal(texto string) (Senal, bool) {
	t := sinPreguntas(normalizarSenal(texto))
	t = reExcelentePregunta.ReplaceAllString(t, "")
	t = sinEnunciadoLey(t)
	if reAprobacionNegada.MatchString(t) && !reCorreccion.MatchString(t) {
		clase := ClaseNoDuda
		abs, rel := reAbsoluto.MatchString(t), reRelativo.MatchString(t)
		switch {
		case abs && !rel:
			clase = ClaseNoAbsoluto
		case rel && !abs:
			clase = ClaseNoRelativo
		}
		return Senal{Tipo: SenalCorreccion, ClaseNo: clase}, true
	}
	if reCorreccion.MatchString(t) {
		abs := reAbsoluto.MatchString(t)
		rel := reRelativo.MatchString(t)
		clase := ClaseNoDuda
		switch {
		case abs && !rel:
			clase = ClaseNoAbsoluto
		case rel && !abs:
			clase = ClaseNoRelativo
		}
		return Senal{Tipo: SenalCorreccion, ClaseNo: clase}, true
	}
	if reAprobacion.MatchString(t) {
		return Senal{Tipo: SenalAprobacion}, true
	}
	return Senal{}, false
}

// AplicarSenal juzga el asiento anterior al de la señal
// (idSenal) con el juicio legislativo de Esequiel. La señal
// queda enlazada a su objetivo con corrección, clase y
// autoridad nombrada. Duda: objetivo a cuarentena sin
// puntos. Ya puntuado: no se reescribe, solo se enlaza.
func AplicarSenal(ruta string, idSenal int64, s Senal, texto string) (estado string, puntos int, idObjetivo int64, err error) {
	db, err := abrirLibro(ruta)
	if err != nil {
		return "", 0, 0, err
	}
	defer db.Close()

	// Identidad (medias 2026-12-15): la señal juzga el
	// asiento anterior DE ESEQUIEL en su mismo canal, no
	// el anterior global: un asiento de Muse o del
	// sistema intercalado no recibe su juicio.
	var canalSenal string
	if err := db.QueryRow(
		`SELECT canal FROM asientos WHERE id = ?`, idSenal).Scan(&canalSenal); err != nil {
		return "", 0, 0, fmt.Errorf("buscar el canal de la señal: %w", err)
	}
	err = db.QueryRow(
		`SELECT id FROM asientos WHERE id < ? AND quien = 'esequiel' AND canal = ?
		 ORDER BY id DESC LIMIT 1`,
		idSenal, canalSenal).Scan(&idObjetivo)
	if err == sql.ErrNoRows {
		_, _ = db.Exec(
			`UPDATE asientos SET estado='cuarentena', puntuacion=NULL,
			 evidencia='capa2: señal de Esequiel sin asiento previo que juzgar',
			 correccion=?, clase_no=?, autoridad='Esequiel' WHERE id=?`,
			texto, s.ClaseNo, idSenal)
		return "cuarentena", 0, 0, nil
	}
	if err != nil {
		return "", 0, 0, fmt.Errorf("buscar el asiento juzgado por la señal: %w", err)
	}

	// La señal misma queda enlazada, pase lo que pase.
	if _, err := db.Exec(
		`UPDATE asientos SET asiento_enlazado=?, correccion=?,
		 clase_no=?, autoridad='Esequiel' WHERE id=?`,
		idObjetivo, texto, s.ClaseNo, idSenal); err != nil {
		return "", 0, idObjetivo, fmt.Errorf("enlazar la señal: %w", err)
	}

	if s.Tipo == SenalCorreccion && s.ClaseNo == ClaseNoDuda {
		res, err := db.Exec(
			`UPDATE asientos SET estado='cuarentena', puntuacion=NULL,
			 evidencia=CASE WHEN evidencia IS NULL OR evidencia=''
			   THEN 'capa2: corrección de Esequiel con clase de no en duda; cuarentena hasta que legisle'
			   ELSE evidencia || '; capa2: corrección con clase de no en duda; cuarentena' END,
			 correccion=?, clase_no='duda', autoridad='Esequiel'
			 WHERE id=? AND estado IN ('sin_puntuar','cuarentena')`,
			texto, idObjetivo)
		if err != nil {
			return "", 0, idObjetivo, fmt.Errorf("cuarentena por duda de clase: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return "ya-puntuado", 0, idObjetivo, nil
		}
		return "cuarentena", 0, idObjetivo, nil
	}

	puntos = 10
	detalle := "capa2 aprobacion (+10): señal de Esequiel"
	if s.Tipo == SenalCorreccion {
		puntos = -10
		detalle = fmt.Sprintf("capa2 correccion (-10): no %s de Esequiel", s.ClaseNo)
	}
	res, err := db.Exec(
		`UPDATE asientos SET estado='puntuado', puntuacion=?,
		 evidencia=CASE WHEN evidencia IS NULL OR evidencia=''
		   THEN ? ELSE evidencia || '; ' || ? END,
		 correccion=?, clase_no=?, autoridad='Esequiel'
		 WHERE id=? AND estado IN ('sin_puntuar','cuarentena')`,
		puntos, detalle, detalle, texto, s.ClaseNo, idObjetivo)
	if err != nil {
		return "", 0, idObjetivo, fmt.Errorf("juzgar con la señal: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "ya-puntuado", 0, idObjetivo, nil
	}
	return "puntuado", puntos, idObjetivo, nil
}
