package memory

import (
	"context"
	"testing"
)

// El índice sobrio (2026-12-05): la búsqueda ordena por
// autoridad de la clase antes que por rango de texto —
// el hecho seco manda sobre la conversación, aunque la
// conversación sea larga, repetida y rica en las
// palabras de la pregunta (el autoenvenenamiento visto
// en el campo con la IP de la Surface).

func TestBuscarOrdenaPorAutoridadDeClase(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	// La conversación primero y con ventaja de texto:
	// cuatro negativas largas del propio Igor.
	for i := 0; i < 4; i++ {
		if err := a.Indexar(ctx, "mensaje", "9"+string(rune('0'+i)),
			"No se registra la IP de una Surface en el sistema actual. No hay registros de la Surface, ni IP, ni MAC de la Surface en el censo de red. Conclusión: no se conoce la IP de la Surface."); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Indexar(ctx, "nota", "7",
		"Nota: la Surface se apaga los domingos."); err != nil {
		t.Fatal(err)
	}
	// El hecho, seco y último en entrar.
	if err := a.Indexar(ctx, "hecho", "41",
		"casa: La Surface de Esequiel está en 192.168.1.65, MAC 38:87:d5:5b:6f:cb, por wifi."); err != nil {
		t.Fatal(err)
	}
	hallazgos, err := a.Buscar(ctx, "Surface", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hallazgos) != 6 {
		t.Fatalf("debían volver los seis textos: %d", len(hallazgos))
	}
	if hallazgos[0].Clase != "hecho" || hallazgos[0].Ref != "41" {
		t.Fatalf("el hecho debe abrir la búsqueda: %+v", hallazgos[0])
	}
	if hallazgos[1].Clase != "nota" {
		t.Fatalf("la nota debe ir tras el hecho: %+v", hallazgos[1])
	}
	for _, h := range hallazgos[2:] {
		if h.Clase != "mensaje" {
			t.Fatalf("los mensajes cierran la búsqueda: %+v", h)
		}
	}
}
