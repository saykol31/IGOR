// Procesar el consumo de la corriente: el CSV que la
// cadena alimenta en la Legion entra como parte
// vigente, como el conteo de fotos, el catálogo de
// Jellyfin y el censo de red. Es la cuarta cirugía del
// reloj (2026-12-05): hasta aquí, la pregunta «¿cuánto
// se consumió ayer?» no tenía ruta — la vigía del
// contador solo habla por guardas, y el cerebro no
// toca el CSV. Con el parte fijado y refrescado en
// cada lectura, la respuesta sale del archivo que el
// brazo trae al preguntar, por la médula, tal cual.
package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"igor/internal/contador"
)

// ProcesarConsumo fija el parte vigente del consumo:
// trae el CSV de la corriente por el brazo y lo reduce
// a su resumen, como estado «consumo».
func (c *Coordinador) ProcesarConsumo(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	datos, err := c.brazo.LeerDatosCorriente(ctx)
	if err != nil {
		return 0, err
	}
	resumen, err := contador.ResumenConsumo(datos, time.Now(), contador.ConfigDesdeEntorno())
	if err != nil {
		return 0, err
	}
	if err := c.memoria.FijarEstado(ctx, "consumo", resumen); err != nil {
		c.log.Error("coordinador: fijar el parte del consumo: %v", err)
	}
	return 1, nil
}

// estadoDeConsumo sirve el parte vigente del consumo
// refrescándolo primero, como el del censo: el ciclo
// corre en cada lectura, así que la respuesta nunca es
// más vieja que la copia que la Legion tiene al
// preguntar. Si el refresco falla, el error queda en
// la bitácora y se sirve el parte guardado.
func (c *Coordinador) estadoDeConsumo(ctx context.Context) (string, error) {
	if _, err := c.ProcesarConsumo(ctx); err != nil {
		c.log.Aviso("coordinador: refrescar el parte del consumo: %v", err)
	}
	return c.memoria.Estado(ctx, "consumo")
}

// preguntaDeConsumo dice si el texto pregunta por el
// consumo de la corriente: nombrar el consumo junto a
// la corriente, la electricidad o la medida (ayer, el
// ciclo, los kWh, el cuánto) es esta ruta. Sin la
// palabra del consumo no hay ruta: «¿cuánto cuesta?»
// no pregunta por la corriente.
func preguntaDeConsumo(minusculas string) bool {
	if !strings.Contains(minusculas, "consum") {
		return false
	}
	for _, p := range []string{"corriente", "electricidad", "luz", "kwh",
		"ayer", "ciclo", "cuánto", "cuanto"} {
		if strings.Contains(minusculas, p) {
			return true
		}
	}
	return false
}
