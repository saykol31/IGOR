package jobs

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
)

// cerebroGuion responde los replantes con un guion: anota
// cuántas veces se le preguntó.
type cerebroGuion struct {
	respuestas []string
	llamadas   int
}

func (c *cerebroGuion) Pensar(context.Context, brain.Peticion) (brain.Respuesta, error) {
	if c.llamadas >= len(c.respuestas) {
		return brain.Respuesta{}, fmt.Errorf("guion agotado")
	}
	r := c.respuestas[c.llamadas]
	c.llamadas++
	return brain.Respuesta{Texto: r}, nil
}

func (c *cerebroGuion) Salud(context.Context) (string, bool) { return "", false }

type bitacoraNula struct{}

func (bitacoraNula) Evento(string, string) {}

func mundoDelCiclo(t *testing.T, c brain.Cerebro) (*Cola, *memory.Almacen, *Trabajador) {
	t.Helper()
	cola, almacen := colaDePrueba(t)
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	puerta := security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones())
	ejecutor := planner.NuevoEjecutor(registro, puerta, almacen, bitacoraNula{})
	arena := brain.Presupuesto{
		VentanaTotal: 1000000, Reserva: 256,
		Regiones: map[string]int{
			brain.RegionIdentidad: 10000, brain.RegionTarea: 900000,
			brain.RegionMemoria: 10000, brain.RegionObservacion: 10000,
			brain.RegionConversacion: 10000, brain.RegionContingencia: 192,
			brain.RegionReserva: 256,
		},
	}
	trabajador := NuevoTrabajador(cola, ejecutor, nil)
	trabajador.FijarCiclo(planner.NuevoPlanificador(c, registro, arena, "identidad de prueba"))
	return cola, almacen, trabajador
}

func encolarVueltaUno(t *testing.T, cola *Cola) {
	t.Helper()
	plan := planner.TareaPlan{
		Titulo: "primera mirada", Objetivo: "mirar la casa",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer", Descripcion: "leer"}},
	}
	_, err := cola.EncolarTrabajo(context.Background(), Trabajo{
		Plan: plan, Ciclo: true, Vuelta: 1,
		Peticion: contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "prueba", ConAprobacion: true},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func drenar(t *testing.T, trabajador *Trabajador) {
	t.Helper()
	ctx := context.Background()
	for {
		hubo, err := trabajador.atenderUno(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !hubo {
			return
		}
	}
}

func detallesVerificadas(t *testing.T, a *memory.Almacen) []string {
	t.Helper()
	verificadas, err := a.TareasPorEstado(context.Background(), memory.TareaVerificada, 20)
	if err != nil {
		t.Fatal(err)
	}
	var detalles []string
	for _, tarea := range verificadas {
		detalles = append(detalles, tarea.Detalle)
	}
	return detalles
}

// B-04: el informe vuelve, el planificador pide una vuelta
// más y a la segunda declara el objetivo cumplido: dos
// trabajos verificados, ninguno más, y las dos notas en
// los resultados.
func TestCicloDosVueltasYCierre(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "segunda mirada", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer otra vez"}]}`,
		`{"titulo": "cierre", "final": "La casa está en orden", "pasos": []}`,
	}}
	cola, almacen, trabajador := mundoDelCiclo(t, c)
	encolarVueltaUno(t, cola)
	drenar(t, trabajador)

	detalles := detallesVerificadas(t, almacen)
	if len(detalles) != 2 {
		t.Fatalf("el ciclo debió cerrar con 2 trabajos verificados: %v", detalles)
	}
	unidos := strings.Join(detalles, "\n")
	if !strings.Contains(unidos, "el ciclo sigue en la vuelta 2") {
		t.Fatalf("la primera vuelta no anunció la segunda:\n%s", unidos)
	}
	if !strings.Contains(unidos, "declara el objetivo cumplido: La casa está en orden") {
		t.Fatalf("el cierre no trae la declaración:\n%s", unidos)
	}
	pendientes, _ := almacen.TareasPorEstado(context.Background(), memory.TareaPendiente, 20)
	if len(pendientes) != 0 {
		t.Fatalf("no debió quedar trabajo pendiente: %v", pendientes)
	}
	if c.llamadas != 2 {
		t.Fatalf("el planificador debió ser consultado 2 veces: %d", c.llamadas)
	}
}

// B-04: un planificador que nunca declara el cumplimiento
// se detiene en el tope de vueltas, y el trabajo del tope
// lo dice.
func TestCicloSeDetieneEnElTope(t *testing.T) {
	guion := `{"titulo": "otra mirada", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer"}]}`
	c := &cerebroGuion{respuestas: []string{guion, guion, guion, guion}}
	cola, almacen, trabajador := mundoDelCiclo(t, c)
	encolarVueltaUno(t, cola)
	drenar(t, trabajador)

	detalles := detallesVerificadas(t, almacen)
	if len(detalles) != 3 {
		t.Fatalf("el tope son 3 vueltas: %v", detalles)
	}
	if !strings.Contains(strings.Join(detalles, "\n"), "ciclo detenido en el tope de 3 vueltas") {
		t.Fatalf("el trabajo del tope no lo dice:\n%v", detalles)
	}
	if c.llamadas != 2 {
		t.Fatalf("en el tope ya no se pregunta: llamadas %d", c.llamadas)
	}
}
