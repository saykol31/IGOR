package planner

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/tools"
)

// cerebroGrabador anota la petición que la arena ensambló
// y responde siempre el mismo plan mínimo válido.
type cerebroGrabador struct {
	ultima brain.Peticion
}

func (c *cerebroGrabador) Pensar(_ context.Context, p brain.Peticion) (brain.Respuesta, error) {
	c.ultima = p
	return brain.Respuesta{Texto: `{"titulo": "mirada", "pasos": [{"herramienta": "prueba.herramienta.00"}]}`}, nil
}

func (c *cerebroGrabador) Salud(context.Context) (string, bool) { return "", false }

func (c *cerebroGrabador) texto() string {
	var sb strings.Builder
	sb.WriteString(c.ultima.Sistema)
	for _, m := range c.ultima.Mensajes {
		sb.WriteString("\n")
		sb.WriteString(m.Contenido)
	}
	return sb.String()
}

// arenaDeLaCasa es la distribución real de la casa: la
// región de tarea tiene 192 — el tamaño que hacía imposible
// el catálogo cuando viajaba dentro de ella.
func arenaDeLaCasa() brain.Presupuesto {
	return brain.Presupuesto{
		VentanaTotal: 4096, Reserva: 256,
		Regiones: map[string]int{
			brain.RegionIdentidad:    384,
			brain.RegionTarea:        192,
			brain.RegionMemoria:      1920,
			brain.RegionObservacion:  768,
			brain.RegionConversacion: 384,
			brain.RegionContingencia: 192,
			brain.RegionReserva:      256,
		},
	}
}

func registroAncho() *tools.Registro {
	r := tools.NuevoRegistro()
	for i := 0; i < 20; i++ {
		nombre := fmt.Sprintf("prueba.herramienta.%02d", i)
		r.DebeRegistrar(tools.HerramientaFunc{
			NombreH:      nombre,
			DescripcionH: "Sentido de prueba número " + nombre + " para observar una parte concreta de la casa y rendir su estado sin tocar nada",
			PermisoH:     tools.PermisoLectura,
			Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
				return tools.Resultado{Texto: "visto"}, nil
			},
		})
	}
	return r
}

// B04-5: con la arena de la casa, el catálogo entero llega
// al cerebro al planificar: ningún nombre se queda fuera
// por resumen ni por recorte.
func TestPlanificarRecibeElCatalogoEntero(t *testing.T) {
	grab := &cerebroGrabador{}
	p := NuevoPlanificador(grab, registroAncho(), arenaDeLaCasa(), "identidad de prueba")
	if _, err := p.Planificar(context.Background(), "mirar la casa entera con calma"); err != nil {
		t.Fatal(err)
	}
	texto := grab.texto()
	for i := 0; i < 20; i++ {
		nombre := fmt.Sprintf("prueba.herramienta.%02d", i)
		if !strings.Contains(texto, nombre) {
			t.Errorf("el catálogo llegó mutilado: falta %s", nombre)
		}
	}
}

// B04-5: al replanificar, el catálogo también llega entero
// y el informe viaja con él, en su propia región.
func TestReplanificarRecibeCatalogoEInforme(t *testing.T) {
	grab := &cerebroGrabador{}
	p := NuevoPlanificador(grab, registroAncho(), arenaDeLaCasa(), "identidad de prueba")
	informe := "Informe: la primera mirada encontró la casa en orden; marca del informe: VIGIA-DEL-INFORME; todo lo demás, como siempre."
	if _, err := p.Replanificar(context.Background(), "mirar la casa entera con calma", informe); err != nil {
		t.Fatal(err)
	}
	texto := grab.texto()
	for i := 0; i < 20; i++ {
		nombre := fmt.Sprintf("prueba.herramienta.%02d", i)
		if !strings.Contains(texto, nombre) {
			t.Errorf("al replanificar, el catálogo llegó mutilado: falta %s", nombre)
		}
	}
	if !strings.Contains(texto, "VIGIA-DEL-INFORME") {
		t.Error("el informe de la vuelta anterior no llegó al cerebro")
	}
}
