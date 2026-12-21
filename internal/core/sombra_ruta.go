// ============================================================
// SOMBRA DE RUTA — REBANADA 1 (2026-12-14, fallo de Esequiel).
//
// Anota en JSONL qué ruta habría tomado cada pregunta según
// la intención y la tabla, junto a la ruta real aproximada de
// hoy, para contar robos medulares sin cambiar comportamiento:
// esta función no devuelve nada, no bloquea y traga sus
// errores. Si la sombra muere, la casa ni se entera.
//
// Registro: IGOR_SOMBRA_RUTA o /Igor/data/sombra-ruta.jsonl.
// Cada asiento lleva versión de formato y la pregunta
// recortada y con secretos redactados; al pasar el techo
// el registro rota a .1 (una sola generación) y el apéndice
// no hace fsync por pregunta: es sombra para contar robos,
// no el libro — un corte puede perder la última línea, no
// la casa (familia 8, 2026-12-15).
// Reversa: quitar la llamada en responder() y borrar el
// registro; el binario anterior está en respaldos.
// ============================================================

package core

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"igor/internal/brain"
)

var sombraMu sync.Mutex

// Techos de la sombra: pregunta legible para contar robos,
// no archivo de la conversación entera (eso es el libro).
const (
	versionSombra      = 1
	topePreguntaSombra = 500
	techoSombra        = 5 << 20 // 5 MiB; al pasarlo rota a .1
)

// reSecretoSombra redacta lo que no debe quedar en un JSONL
// de diagnóstico: claves dichas o pegadas, bearer, llaves
// de proveedores y credenciales en URL. Mismo criterio que
// la consolidación usa para no exportar secretos.
var reSecretoSombra = regexp.MustCompile(`(?i)(-----BEGIN [A-Z ]*PRIVATE KEY-----|bearer\s+[A-Za-z0-9._\-]{16,}|(api[_-]?key|access[_-]?token|auth[_-]?token|password|passwd|contrasena|contraseña|clave|secreto|secret|token)\s*[:=]\s*\S+|\b(mi|tu)\s+(clave|contraseña|contrasena|password|token)\s+es\s+\S+|[a-z][a-z0-9+.\-]*://[^\s/:@]+:[^\s/@]+@|\bsk-[A-Za-z0-9][A-Za-z0-9_\-]{15,}|\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}|\bgithub_pat_[A-Za-z0-9_]{20,}|\b(AKIA|ASIA)[0-9A-Z]{16}\b|\beyJ[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]{8,}|\bxox[baprs]-[A-Za-z0-9\-]{10,}|\bAIza[0-9A-Za-z_\-]{30,}|\bglpat-[A-Za-z0-9_\-]{16,})`)

type asientoSombra struct {
	Version          int     `json:"version"`
	Fecha            string  `json:"fecha"`
	Pregunta         string  `json:"pregunta"`
	PreguntaTruncada bool    `json:"pregunta_truncada,omitempty"`
	Clase            string  `json:"clase"`
	Confianza        float32 `json:"confianza"`
	RutaHabria       string  `json:"ruta_habria_con_motor"`
	RutaSinMotor     string  `json:"ruta_sin_motor"`
	RutaReal         string  `json:"ruta_real_aproximada"`
	RoboSombra       bool    `json:"robo_sombra"`
	ClaseMini        string  `json:"clase_mini,omitempty"`
	ConfMini         float32 `json:"confianza_mini,omitempty"`
	RoboMini         bool    `json:"robo_mini"`
}

// rutaRealAproximada espeja el orden de responder() sin
// ejecutarlo: si algún predicado medular dispara, hoy la
// respuesta es reflejo crudo; si no, va al motor (o a script
// si el motor está caído, que la sombra no sondea para no
// añadir latencia).
func rutaRealAproximada(pet Peticion, texto, minusculas string) string {
	if _, pedida := notaPedida(texto); pedida {
		return "reflejo-medular"
	}
	if strings.Contains(minusculas, "revisa") || strings.Contains(minusculas, "revisión") ||
		strings.Contains(minusculas, "estado de la casa") ||
		strings.Contains(minusculas, "cómo está la casa") ||
		strings.Contains(minusculas, "como esta la casa") {
		return "reflejo-medular"
	}
	if preguntaDeFotos(minusculas) || preguntaDeMultimedia(minusculas) ||
		preguntaDeActualizaciones(minusculas) || preguntaDeCorreo(minusculas) ||
		preguntaDeTunel(minusculas) || preguntaDeCenso(minusculas) ||
		preguntaDeConsumo(minusculas) {
		return "reflejo-medular"
	}
	if _, esDeOjos := respuestaDeOjos(pet, texto, minusculas); esDeOjos {
		return "reflejo-medular"
	}
	if pideMarcarCorreo(minusculas) {
		return "puerta-autorizacion"
	}
	if pideParteDiarioCorreo(minusculas) || pideCorreoNuevoHoy(minusculas) || pideCorreoSinLeer(minusculas) || pideCorreoTotal(minusculas) || pideRemitentesCorreoHoy(minusculas) || esResumenCorreoRemitente(minusculas) {
		return "reflejo-medular"
	}
	if _, busca := busquedaCorreoRemitente(minusculas); busca {
		return "reflejo-medular"
	}
	if _, ok := servicioNombrado(minusculas); ok && !esPreguntaDeDato(minusculas) {
		return "reflejo-medular"
	}
	if nombraServicioDeLaCasa(minusculas) && !esPreguntaDeDato(minusculas) {
		return "reflejo-medular"
	}
	return "motor"
}

func (c *Coordinador) anotarSombraRuta(pet Peticion, texto string) {
	defer func() { _ = recover() }()
	v := brain.ClasificarIntencionSombra(texto)
	real := rutaRealAproximada(pet, texto, strings.ToLower(texto))
	pregunta, truncada := preguntaSombra(texto)
	asiento := asientoSombra{
		Version:          versionSombra,
		Fecha:            time.Now().Format(time.RFC3339),
		Pregunta:         pregunta,
		PreguntaTruncada: truncada,
		Clase:            v.Clase,
		Confianza:        v.Confianza,
		RutaHabria:       v.ConMotor,
		RutaSinMotor:     v.SinMotor,
		RutaReal:         real,
		// Robo: la intención pedía motor y la médula
		// respondió cruda por palabra asociada.
		RoboSombra: real == "reflejo-medular" &&
			(v.ConMotor == brain.RutaMotorSolo || v.ConMotor == brain.RutaMotorConFicha) &&
			v.Clase == brain.IntencionPreguntaDoctrina,
	}
	if claseMini, confMini, ok := brain.ClasificarIntencionMini(texto); ok {
		asiento.ClaseMini = claseMini
		asiento.ConfMini = confMini
		asiento.RoboMini = real == "reflejo-medular" && claseMini == brain.IntencionPreguntaDoctrina
	}
	ruta := os.Getenv("IGOR_SOMBRA_RUTA")
	if ruta == "" {
		ruta = "/Igor/data/sombra-ruta.jsonl"
	}
	linea, err := json.Marshal(asiento)
	if err != nil {
		return
	}
	sombraMu.Lock()
	defer sombraMu.Unlock()
	if err := agregarSombra(ruta, linea); err != nil && c.log != nil {
		c.log.Aviso("sombra de ruta: no pude anotar: %v", err)
	}
}

// preguntaSombra deja la pregunta apta para el JSONL:
// primero un recorte ancho para no redactar megabytes,
// redacción de secretos y tope final en runas. Declara si
// lo guardado no es la pregunta entera.
func preguntaSombra(texto string) (string, bool) {
	runas := []rune(texto)
	truncada := len(runas) > topePreguntaSombra
	if len(runas) > 4096 {
		runas = runas[:4096]
	}
	limpia := reSecretoSombra.ReplaceAllString(string(runas), "[redactado]")
	if r := []rune(limpia); len(r) > topePreguntaSombra {
		limpia = string(r[:topePreguntaSombra])
		truncada = true
	}
	return limpia, truncada
}

// agregarSombra añade una línea sin fsync (la sombra no es
// el libro) y rota antes de escribir si el registro pasó
// el techo: una sola generación .1, la anterior se pisa.
// Una cola rasgada previa no se pega a la línea nueva, y un
// archivo preexistente flojo se aprieta a 0640.
func agregarSombra(ruta string, linea []byte) error {
	if info, err := os.Stat(ruta); err == nil && info.Size() >= techoSombra {
		if err := os.Rename(ruta, ruta+".1"); err != nil {
			return fmt.Errorf("rotar la sombra: %w", err)
		}
	}
	f, err := os.OpenFile(ruta, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o640)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	if destino := info.Mode().Perm() & 0o640; destino != info.Mode().Perm() {
		if err := f.Chmod(destino); err != nil {
			f.Close()
			return err
		}
	}
	if info.Size() > 0 {
		ultimo := make([]byte, 1)
		if _, err := f.ReadAt(ultimo, info.Size()-1); err != nil {
			f.Close()
			return err
		}
		if ultimo[0] != '\n' {
			if _, err := f.Write([]byte("\n")); err != nil {
				f.Close()
				return err
			}
		}
	}
	if _, err := f.Write(append(linea, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
