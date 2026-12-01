package memory

import (
	"context"
	"sync"
	"testing"
)

// R-5: la cola escritora única admite escrituras concurrentes
// sin perder ninguna ni romper la base.
func TestEscritoraUnicaConcurrente(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := a.RegistrarOperacion(ctx, "prueba", "escritura concurrente", true, "ok"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var n int
	if err := a.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM operations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 20 {
		t.Fatalf("la escritora debe completar las 20 escrituras: hay %d", n)
	}
}

// R-5: el plan y el diario viajan con la tarea, y las reclamadas
// de un proceso muerto vuelven a pendiente.
func TestPlanPersistidoYRecuperacion(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTareaConPlan(ctx, "Recuperable", "objetivo", `{"titulo":"Recuperable"}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RegistrarPasoTarea(ctx, id, 2); err != nil {
		t.Fatal(err)
	}
	if ok, err := a.ReclamarTarea(ctx, id); err != nil || !ok {
		t.Fatalf("reclamar: %v %v", ok, err)
	}
	n, err := a.RecuperarReclamadas(ctx)
	if err != nil || n != 1 {
		t.Fatalf("recuperar: %d %v", n, err)
	}
	tarea, err := a.ObtenerTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if tarea.Estado != TareaPendiente || tarea.Plan == "" || tarea.PasosHechos != 2 {
		t.Fatalf("la tarea recuperada conserva plan y diario: %+v", tarea)
	}
}

// R-5: un mensaje pensado con época vieja no entra en la memoria.
func TestMensajeConEpocaViejaRechazado(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	conv, err := a.NuevaConversacion(ctx, "prueba")
	if err != nil {
		t.Fatal(err)
	}
	a.FijarEpocaMinima(3)
	if _, err := a.AnotarMensajeConEpoca(ctx, 2, conv, "igor", "palabras de un cerebro relevado"); err == nil {
		t.Fatal("la época vieja debe ser rechazada")
	}
	if _, err := a.AnotarMensajeConEpoca(ctx, 3, conv, "igor", "palabras del cerebro vigente"); err != nil {
		t.Fatalf("la época vigente debe escribir: %v", err)
	}
}
