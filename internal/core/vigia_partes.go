package core

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"igor/internal/monitor"
)

// El vigía de partes (fallo del 2026-12-10, primera
// rebanada de la capa reverberante): Igor se da cuenta de
// que su parte está viejo sin que Esequiel pregunte.
// Detecta la vejez, propone el ingreso y espera el fallo;
// nunca ingresa solo — el ingreso es orden con aprobación,
// la mano del dueño.
//
// La vejez se mide contra el umbral de frescura de cada
// parte, en la tabla de abajo. Los umbrales son de
// Esequiel: la fábrica propuso consumo 2 días y el resto
// 7; corregirlos es cambiar un número y recompilar.
//
// Tope y decaimiento: una propuesta viva por parte; si el
// parte sigue viejo, recordatorio como máximo cada tres
// días. Cuando el ingreso refresca el parte, la propuesta
// muere sola. La reverberación no puede ser ruido.

// umbralesParte: la edad máxima que cada parte puede
// tener antes de que el vigía proponga su ingreso. Solo
// las claves de esta tabla son partes vigilados; las
// demás claves de estados (la memoria de los vigías) no
// son partes y no se juzgan.
var umbralesParte = map[string]time.Duration{
	"consumo":         2 * 24 * time.Hour,
	"correo":          2 * 24 * time.Hour,
	"fotos":           7 * 24 * time.Hour,
	"multimedia":      7 * 24 * time.Hour,
	"censo":           7 * 24 * time.Hour,
	"actualizaciones": 7 * 24 * time.Hour,
}

// ingresoDeParte nombra la ruta de ingreso que refresca
// cada parte, para que la propuesta diga la orden exacta.
var ingresoDeParte = map[string]string{
	"consumo":         "/consumo/procesar",
	"correo":          "/correo/procesar",
	"fotos":           "/inventarios/procesar",
	"multimedia":      "/multimedia/procesar",
	"censo":           "/censo/procesar",
	"actualizaciones": "/actualizaciones/procesar",
}

// recordatorioParte es el silencio mínimo entre avisos
// del mismo parte viejo.
const recordatorioParte = 3 * 24 * time.Hour

// propuestaParte es la propuesta viva de un parte: qué
// fecha tenía el parte cuando se propuso, cuándo fue el
// último aviso y cuántos van.
type propuestaParte struct {
	FechaParte  string `json:"fecha_parte"`
	UltimoAviso string `json:"ultimo_aviso"`
	Avisos      int    `json:"avisos"`
}

// estadoVigiaPartes es la memoria del vigía entre rondas,
// guardada en la tabla de estados, clave «vigia-partes».
type estadoVigiaPartes struct {
	Propuestas map[string]propuestaParte `json:"propuestas"`
}

// avisoParte es lo que una ronda decidió avisar: el parte,
// su edad y si es la primera propuesta o un recordatorio.
type avisoParte struct {
	Clave        string
	EdadDias     int
	UmbralDias   int
	Recordatorio bool
}

// juzgarPartes cruza las edades de los partes con los
// umbrales y el estado del vigía. Devuelve los avisos de
// esta ronda; el estado se muta al día. Función pura: sin
// reloj propio ni memoria, para que el examen la juzgue.
func juzgarPartes(edades map[string]time.Time, est *estadoVigiaPartes, ahora time.Time) []avisoParte {
	claves := make([]string, 0, len(umbralesParte))
	for clave := range umbralesParte {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	var avisos []avisoParte
	for _, clave := range claves {
		umbral := umbralesParte[clave]
		fecha, existe := edades[clave]
		if !existe {
			// Sin parte no hay vejez que juzgar: el parte
			// nunca se fijó y eso es otro asunto.
			delete(est.Propuestas, clave)
			continue
		}
		edad := ahora.Sub(fecha)
		if edad <= umbral {
			// Parte fresco: la propuesta, si la había,
			// murió con el ingreso que lo refrescó.
			delete(est.Propuestas, clave)
			continue
		}
		aviso := avisoParte{
			Clave:      clave,
			EdadDias:   int(edad.Hours()) / 24,
			UmbralDias: int(umbral.Hours()) / 24,
		}
		p, viva := est.Propuestas[clave]
		if !viva || p.FechaParte != fecha.UTC().Format(time.RFC3339) {
			// Primera vez que este parte, con esta fecha,
			// pasa el umbral: la propuesta nace.
			est.Propuestas[clave] = propuestaParte{
				FechaParte:  fecha.UTC().Format(time.RFC3339),
				UltimoAviso: ahora.UTC().Format(time.RFC3339),
				Avisos:      1,
			}
			avisos = append(avisos, aviso)
			continue
		}
		ultimo, err := time.Parse(time.RFC3339, p.UltimoAviso)
		if err == nil && ahora.Sub(ultimo) >= recordatorioParte {
			p.UltimoAviso = ahora.UTC().Format(time.RFC3339)
			p.Avisos++
			est.Propuestas[clave] = p
			aviso.Recordatorio = true
			avisos = append(avisos, aviso)
		}
	}
	return avisos
}

func (c *Coordinador) cargarEstadoVigiaPartes(ctx context.Context) estadoVigiaPartes {
	e := estadoVigiaPartes{Propuestas: map[string]propuestaParte{}}
	if texto, err := c.memoria.Estado(ctx, "vigia-partes"); err == nil && texto != "" {
		_ = json.Unmarshal([]byte(texto), &e)
		if e.Propuestas == nil {
			e.Propuestas = map[string]propuestaParte{}
		}
	}
	return e
}

func (c *Coordinador) guardarEstadoVigiaPartes(ctx context.Context, e estadoVigiaPartes) {
	datos, err := json.Marshal(e)
	if err != nil {
		return
	}
	_ = c.memoria.FijarEstado(ctx, "vigia-partes", string(datos))
}

// VigilarPartes es la ronda del vigía: juzga al arrancar
// —un parte viejo propone sin esperar— y después cada
// hora, que los partes envejecen en días, no en minutos.
func (c *Coordinador) VigilarPartes(ctx context.Context) {
	c.rondaPartes(ctx)
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.rondaPartes(ctx)
		}
	}
}

func (c *Coordinador) rondaPartes(ctx context.Context) {
	edades, err := c.memoria.EdadesDeEstados(ctx)
	if err != nil {
		c.log.Aviso("vigía de partes: edades ilegibles: %v", err)
		return
	}
	est := c.cargarEstadoVigiaPartes(ctx)
	avisos := juzgarPartes(edades, &est, time.Now())
	c.guardarEstadoVigiaPartes(ctx, est)
	for _, a := range avisos {
		detalle := fmt.Sprintf("El parte de %s tiene %d días (umbral %d). Propongo el ingreso %s; espero tu fallo, no ingreso solo.",
			a.Clave, a.EdadDias, a.UmbralDias, ingresoDeParte[a.Clave])
		if a.Recordatorio {
			detalle = "Sigue viejo. " + detalle
		}
		c.avisar(monitor.Alerta{
			Nivel:   monitor.NivelVigilar,
			Titulo:  "Parte viejo: " + a.Clave,
			Detalle: detalle,
		})
		// La propuesta pasa; la nota queda: lo que Igor
		// propone y Esequiel falla es material de ficha.
		_, _ = c.AnotarNota(ctx, "del vigía de partes", detalle)
		c.log.Evento("vigía de partes", detalle)
	}
}
