package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Troceo estilo WinRAR para el puente Waku (2026-12-15).
//
// Waku limita en bytes y el tamaño recomendado es 4 KiB; el
// parte de correo de 4.231 caracteres salió del puente y
// nunca aterrizó en la app Status, mientras los acuses
// cortos sí llegaban. Una respuesta larga viaja ahora como
// cadena numerada de mensajes cortos, en orden, cada uno
// con su cabecera [parte i/n]: al otro lado se lee en fila
// como un solo texto y, quitadas las cabeceras, el original
// se reensambla exacto.
//
// techoTextoWaku deja 1 KiB de margen bajo los 4 KiB para
// la sobrecarga del sobre Waku (protobuf, cifrado, tema de
// gossipsub): el texto de cada parte no pasa de 3 KiB en
// bytes, no en caracteres.
const techoTextoWaku = 3072

// trocearWaku parte un texto en la cadena que viaja por
// Waku. Lo que cabe va intacto, sin cabecera: los acuses y
// respuestas cortas no cambian. Lo largo se corta por
// líneas cuando puede (el parte se lee línea a línea), sin
// partir runas UTF-8 y sin perder ni un byte: concatenar
// las partes sin cabecera reproduce el original.
func trocearWaku(texto string) []string {
	if len(texto) <= techoTextoWaku {
		return []string{texto}
	}
	// El ancho de la cabecera depende de cuántas partes
	// salgan; se estima y se repite hasta que cuadre.
	estimadas := len(texto)/techoTextoWaku + 2
	for {
		cuerpos := cortarCuerpos(texto, estimadas)
		if len(cuerpos) == estimadas {
			partes := make([]string, len(cuerpos))
			for i, cuerpo := range cuerpos {
				partes[i] = fmt.Sprintf("[parte %d/%d]\n%s", i+1, len(cuerpos), cuerpo)
			}
			return partes
		}
		estimadas = len(cuerpos)
	}
}

// cortarCuerpos corta el texto en cuerpos que, con la
// cabecera de una cadena de total partes, no pasan el
// techo. Corte preferido: el último salto de línea que
// quepa; si una línea sola desborda, el último espacio; y
// si ni eso, la frontera de runa.
func cortarCuerpos(texto string, total int) []string {
	var cuerpos []string
	resto := texto
	for resto != "" {
		cabecera := fmt.Sprintf("[parte %d/%d]\n", len(cuerpos)+1, total)
		capacidad := techoTextoWaku - len(cabecera)
		if len(resto) <= capacidad {
			cuerpos = append(cuerpos, resto)
			break
		}
		ventana := resto[:capacidad]
		corte := strings.LastIndexByte(ventana, '\n') + 1
		if corte == 0 {
			corte = strings.LastIndexByte(ventana, ' ') + 1
		}
		if corte == 0 {
			corte = capacidad
			for corte > 0 && !utf8.RuneStart(resto[corte]) {
				corte--
			}
			if corte == 0 {
				corte = capacidad // no debería: capacidad >> una runa
			}
		}
		cuerpos = append(cuerpos, resto[:corte])
		resto = resto[corte:]
	}
	return cuerpos
}

// enviarTroceado manda el texto como cadena en orden, un
// mensaje tras otro. Si una parte falla, la cadena se
// detiene y el error nombra la parte: entregar a medias no
// se confirma como entrega completa (la outbox repondrá y
// las partes repetidas se reconocen por su número).
func enviarTroceado(texto string, enviar func(parte string) error) error {
	partes := trocearWaku(texto)
	for i, parte := range partes {
		if err := enviar(parte); err != nil {
			if len(partes) == 1 {
				return err
			}
			return fmt.Errorf("parte %d/%d: %w", i+1, len(partes), err)
		}
	}
	return nil
}
