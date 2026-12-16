// ============================================================
// RUTA EN SOMBRA — REBANADA 1 DEL PRIMITIVO QUE DECIDE.
//
// Diseño de Esequiel (2026-12-14): el primitivo clasifica la
// INTENCIÓN, no el tema, y la tabla dice la ruta. Esta
// rebanada NO cambia el comportamiento: solo anota qué ruta
// habría tomado cada pregunta, para medir los robos medulares
// antes de tocar el enrutado vivo.
//
// El clasificador de esta rebanada es de reglas, provisional y
// declarado: la rebanada 2 levanta el corpus de intención y la
// 3 entrena el primitivo. La tabla de rutas sí es la de
// Esequiel desde hoy: el modelo dirá la clase, la tabla dice
// la ruta, y un error de clasificación nunca es un cambio de
// política.
// ============================================================

package brain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"igor/internal/utilidades"
)

// Clases de intención de conversación.
const (
	IntencionParteEstado      = "parte-estado"
	IntencionPreguntaDoctrina = "pregunta-doctrina"
	IntencionOrdenAccion      = "orden-accion"
	IntencionEmergencia       = "emergencia"
	IntencionAnomalia         = "anomalia"
)

// Rutas que la tabla asigna.
const (
	RutaMotorConFicha = "motor-con-ficha"
	RutaMotorSolo     = "motor-solo"
	RutaReflejo       = "reflejo"
	RutaPuerta        = "puerta-autorizacion"
)

// FilaRuta: la ruta de una clase con motor y sin motor.
type FilaRuta struct {
	ConMotor string
	SinMotor string
}

// laTablaRuta es la tabla de Esequiel (2026-12-14).
// Privada (medias repasada 2026-12-15): la ruta no se muta
// desde fuera; se consulta por fila o por copia:
//
//	parte-estado       motor-con-ficha / reflejo
//	pregunta-doctrina  motor-solo      / reflejo
//	orden-accion       puerta          / puerta
//	emergencia         motor-con-ficha / reflejo
//	anomalia           motor-solo      / reflejo
//
// La orden pasa por la puerta de autorización haya o no haya
// motor: la ruta nunca salta el fallo.
var laTablaRuta = map[string]FilaRuta{
	IntencionParteEstado:      {ConMotor: RutaMotorConFicha, SinMotor: RutaReflejo},
	IntencionPreguntaDoctrina: {ConMotor: RutaMotorSolo, SinMotor: RutaReflejo},
	IntencionOrdenAccion:      {ConMotor: RutaPuerta, SinMotor: RutaPuerta},
	IntencionEmergencia:       {ConMotor: RutaMotorConFicha, SinMotor: RutaReflejo},
	IntencionAnomalia:         {ConMotor: RutaMotorSolo, SinMotor: RutaReflejo},
}

// FilaRutaDe rinde la fila de ruta para una clase.
func FilaRutaDe(clase string) (FilaRuta, bool) {
	fila, ok := laTablaRuta[clase]
	return fila, ok
}

// TablaRutaDeLaCasa rinde una copia de la tabla de rutas.
func TablaRutaDeLaCasa() map[string]FilaRuta {
	copia := make(map[string]FilaRuta, len(laTablaRuta))
	for clase, fila := range laTablaRuta {
		copia[clase] = fila
	}
	return copia
}

// VeredictoRuta es lo que la sombra anota por pregunta.
type VeredictoRuta struct {
	Clase     string
	ConMotor  string
	SinMotor  string
	Confianza float32
}

// ClasificarIntencionSombra clasifica por reglas provisionales.
// El orden importa: la doctrina se mira primero, porque una
// pregunta de doctrina con palabra medular («¿puede Jellyfin
// borrar sin aprobación?») es exactamente el robo que se mide.
func ClasificarIntencionSombra(texto string) VeredictoRuta {
	t := strings.ToLower(texto)
	clase, confianza := IntencionAnomalia, float32(0.40)
	switch {
	case utilidades.ContieneAlguno(t, "urgente", "emergencia", "se cayó", "se cayo", "está caído", "esta caido", "no responde"):
		clase, confianza = IntencionEmergencia, 0.70
	case utilidades.ContieneAlguno(t,
		"puede ", "puedes ", "debe ", "debería", "deberia", "por qué", "por que",
		"qué significa", "que significa", "qué diferencia", "que diferencia",
		"está permitido", "esta permitido", "sin autorización", "sin autorizacion",
		"sin aprobación", "sin aprobacion", "sin permiso", "es correcto",
		"qué pasa si", "que pasa si", "cómo debe", "como debe", "quién autoriza",
		"quien autoriza", "qué es ", "que es "):
		clase, confianza = IntencionPreguntaDoctrina, 0.75
	case empiezaConAlguno(t,
		"reinicia", "apaga", "enciende", "borra", "elimina", "archiva",
		"marca ", "instala", "actualiza", "detén", "deten ", "para ",
		"haz ", "ejecuta", "mueve", "copia ", "desconecta", "bloquea"):
		clase, confianza = IntencionOrdenAccion, 0.80
	case utilidades.ContieneAlguno(t,
		"cómo está", "como esta", "estado de", "cuántos", "cuantos",
		"cuántas", "cuantas", "lista ", "parte diario", "revisa",
		"revisión", "revision", "últimos correos", "ultimos correos"):
		clase, confianza = IntencionParteEstado, 0.80
	}
	fila := laTablaRuta[clase]
	return VeredictoRuta{Clase: clase, ConMotor: fila.ConMotor, SinMotor: fila.SinMotor, Confianza: confianza}
}

// empiezaConAlguno exige la palabra de orden completa
// (bajas familia 2, 2026-12-15): «borrador…» y «apagado…»
// empiezan como borra/apaga pero no ordenan. El pronombre
// pegado legítimo («borralo», «archivalas») sigue contando.
func empiezaConAlguno(t string, prefijos ...string) bool {
	t = strings.TrimSpace(t)
	for _, p := range prefijos {
		p = strings.TrimSpace(p)
		if !strings.HasPrefix(t, p) {
			continue
		}
		resto := t[len(p):]
		if resto == "" {
			return true
		}
		if r, _ := utf8.DecodeRuneInString(resto); !unicode.IsLetter(r) {
			return true
		}
		palabra := resto
		for i, r := range resto {
			if !unicode.IsLetter(r) {
				palabra = resto[:i]
				break
			}
		}
		switch palabra {
		case "lo", "la", "los", "las", "le", "les", "me", "te", "se", "nos":
			return true
		}
	}
	return false
}
