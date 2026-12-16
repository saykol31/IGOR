package scheduler

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/jobs"
	"igor/internal/memory"
)

// C-05: el calendario de las vigilias sobrevive al proceso: lo
// que un planificador guarda, el siguiente lo levanta tal cual.
func TestCalendarioSobreviveAlProceso(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	vigilias := VigiliasDeLaCasa()
	instantes := []time.Time{
		time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC),
	}
	p := NuevoPlanificadorConEstado(nil, vigilias, nil, ruta)
	if err := p.guardarEstado(instantes, map[string]string{}); err != nil {
		t.Fatal(err)
	}

	q := NuevoPlanificadorConEstado(nil, vigilias, nil, ruta)
	cargado := q.cargarEstado()
	for i, v := range vigilias {
		t2, err := time.Parse(time.RFC3339, cargado.Proximas[v.Nombre])
		if err != nil || !t2.Equal(instantes[i]) {
			t.Fatalf("la vigilia %s no recuperó su hora: %v", v.Nombre, cargado.Proximas[v.Nombre])
		}
	}
}

// C-05: sin archivo de estado, el calendario nace vacío y la
// primera corrida espera su periodo, como la primera vez.
func TestCalendarioSinArchivoNaceVacio(t *testing.T) {
	p := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), nil,
		filepath.Join(t.TempDir(), "no-esta.json"))
	if n := len(p.cargarEstado().Proximas); n != 0 {
		t.Fatalf("sin archivo, el calendario debe nacer vacío: %d entradas", n)
	}
}

// F: un calendario del formato anterior (el mapa plano de
// C-05) se levanta como próximas, sin deudas: la casa no
// pierde su calendario por cambiar el formato.
func TestCalendarioViejoSeLevantaSinDeudas(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	viejo := map[string]string{"revision-corta": "2026-12-07T09:00:00Z"}
	crudo, _ := json.Marshal(viejo)
	if err := os.WriteFile(ruta, crudo, 0o644); err != nil {
		t.Fatal(err)
	}
	p := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), nil, ruta)
	estado := p.cargarEstado()
	if estado.Proximas["revision-corta"] != "2026-12-07T09:00:00Z" {
		t.Fatalf("el calendario viejo no se levantó: %v", estado.Proximas)
	}
	if len(estado.Debidas) != 0 {
		t.Fatalf("un calendario viejo no trae deudas: %v", estado.Debidas)
	}
}

func colaDeVigilias(t *testing.T) (*jobs.Cola, *memory.Almacen) {
	t.Helper()
	almacen, err := memory.Abrir(filepath.Join(t.TempDir(), "prueba.db"))
	if err != nil {
		t.Fatal(err)
	}
	return jobs.NuevaCola(almacen), almacen
}

func pendientes(t *testing.T, a *memory.Almacen) int {
	t.Helper()
	ts, err := a.TareasPorEstado(context.Background(), memory.TareaPendiente, 20)
	if err != nil {
		t.Fatal(err)
	}
	return len(ts)
}

// F: el disparo entrega la corrida, borra la deuda y avanza
// el calendario — todo confirmado en el estado persistido.
func TestDisparoEntregaYBoraLaDeuda(t *testing.T) {
	cola, almacen := colaDeVigilias(t)
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	vigilias := VigiliasDeLaCasa()
	p := NuevoPlanificadorConEstado(cola, vigilias, nil, ruta)
	ahora := time.Now()
	proximas := []time.Time{ahora.Add(-time.Hour), ahora.Add(24 * time.Hour)}
	debidas := map[string]string{}
	p.disparar(context.Background(), vigilias[0], proximas, debidas, 0, ahora)
	if n := pendientes(t, almacen); n != 1 {
		t.Fatalf("la corrida debió encolarse una vez: %d pendientes", n)
	}
	estado := p.cargarEstado()
	if len(estado.Debidas) != 0 {
		t.Fatalf("la deuda debió borrarse al entregar: %v", estado.Debidas)
	}
	if !proximas[0].After(ahora) {
		t.Fatalf("el calendario debió avanzar: %v", proximas[0])
	}
}

// F (la duplicación): si la deuda no se puede anotar, no se
// encola — encolar sin deuda durable es lo que duplicaba la
// corrida al reiniciar.
func TestDeudaSinAnotarNoEncola(t *testing.T) {
	cola, almacen := colaDeVigilias(t)
	ruta := filepath.Join(t.TempDir(), "no-existe", "vigilias.json")
	vigilias := VigiliasDeLaCasa()
	p := NuevoPlanificadorConEstado(cola, vigilias, nil, ruta)
	ahora := time.Now()
	proximas := []time.Time{ahora.Add(-time.Hour), ahora.Add(24 * time.Hour)}
	p.disparar(context.Background(), vigilias[0], proximas, map[string]string{}, 0, ahora)
	if n := pendientes(t, almacen); n != 0 {
		t.Fatalf("sin deuda durable no debió encolarse nada: %d", n)
	}
}

// F (la pérdida): si el encolado falla, la deuda queda
// anotada y el calendario no avanza — la entrega se
// reintenta, y al arrancar la reconciliación pone la
// próxima en la hora debida.
func TestDeudaSobreviveAlFalloDeEncolado(t *testing.T) {
	cola, almacen := colaDeVigilias(t)
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	vigilias := VigiliasDeLaCasa()
	p := NuevoPlanificadorConEstado(cola, vigilias, nil, ruta)
	ahora := time.Now()
	debida := ahora.Add(-time.Hour).Truncate(time.Second)
	proximas := []time.Time{debida, ahora.Add(24 * time.Hour)}
	// El almacén se cierra: el encolado falla como fallaría
	// con la base caída.
	if err := almacen.Cerrar(); err != nil {
		t.Fatal(err)
	}
	p.disparar(context.Background(), vigilias[0], proximas, map[string]string{}, 0, ahora)
	estado := p.cargarEstado()
	if _, ok := estado.Debidas["revision-corta"]; !ok {
		t.Fatalf("la deuda debió sobrevivir al fallo: %v", estado.Debidas)
	}
	if !proximas[0].Equal(debida) {
		t.Fatalf("el calendario no debió avanzar sin entrega: %v", proximas[0])
	}
	// Al arrancar, la reconciliación pone la próxima en la
	// hora debida aunque el calendario guardado diga otra.
	futuras := []time.Time{ahora.Add(5 * 24 * time.Hour), ahora.Add(24 * time.Hour)}
	p.reconciliar(futuras, estado.Debidas)
	if !futuras[0].Equal(debida) {
		t.Fatalf("la reconciliación no adelantó la corrida debida: %v", futuras[0])
	}
}

// F: el corte entre el encolado y su confirmación — la
// tarea nació, la deuda quedó — no duplica la corrida al
// disparar de nuevo: la deuda se reconoce entregada
// mirando la cola, y se borra sin encolar otra.
func TestDeudaConfirmadaAMediasNoDuplica(t *testing.T) {
	cola, almacen := colaDeVigilias(t)
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	vigilias := VigiliasDeLaCasa()
	p := NuevoPlanificadorConEstado(cola, vigilias, nil, ruta)
	ctx := context.Background()
	plan, ok := jobs.PlanDesdeTitulo(vigilias[0].TituloTrabajo)
	if !ok {
		t.Fatal("el plan de la vigilia no está en el catálogo")
	}
	// La corrida nació marcada (bajas familia 9): se
	// reconoce por la marca del sobre, no por el objetivo.
	if _, err := cola.EncolarTrabajoVigilia(ctx, jobs.Trabajo{
		Plan: plan,
		Peticion: contrato.Peticion{
			Quien: contrato.QuienSistema, Canal: "interno",
			Objetivo: "Vigilia " + vigilias[0].Nombre,
		},
	}, vigilias[0].Nombre); err != nil {
		t.Fatal(err)
	}
	ahora := time.Now()
	debida := ahora.Add(-2 * time.Minute).Truncate(time.Second)
	proximas := []time.Time{debida, ahora.Add(24 * time.Hour)}
	debidas := map[string]string{vigilias[0].Nombre: debida.UTC().Format(time.RFC3339)}
	p.disparar(ctx, vigilias[0], proximas, debidas, 0, ahora)
	if n := pendientes(t, almacen); n != 1 {
		t.Fatalf("la corrida no debió duplicarse: %d pendientes", n)
	}
	if _, ok := debidas[vigilias[0].Nombre]; ok {
		t.Fatal("la deuda reconocida debió borrarse")
	}
	if estado := p.cargarEstado(); len(estado.Debidas) != 0 {
		t.Fatalf("la deuda reconocida debió borrarse del estado: %v", estado.Debidas)
	}
}
