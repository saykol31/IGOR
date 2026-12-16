package security

import (
	"sync"
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// BUG altas 3/4/8: aprobación sin destinatario; escritura
// no se consume y sirve repetida para otra clave.
func TestAprobacionConDestinatarioYEscrituraSeConsume(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	ap.Conceder("prueba.herramienta", "lote-1", "para Esequiel")
	otro := contrato.Peticion{Quien: contrato.QuienSistema}
	if v := p.Autorizar(otro, herramientaDePrueba(tools.PermisoEscritura), "lote-1"); v.Permitido {
		t.Fatal("otro destinatario no gasta la aprobación")
	}
	dueno := contrato.Peticion{Quien: contrato.QuienEsequiel}
	if v := p.Autorizar(dueno, herramientaDePrueba(tools.PermisoEscritura), "lote-1"); !v.Permitido {
		t.Fatal("el destinatario sí pasa")
	}
	if v := p.Autorizar(dueno, herramientaDePrueba(tools.PermisoEscritura), "lote-1"); v.Permitido {
		t.Fatal("la escritura se consume: segunda vez no pasa")
	}
}

// BUG alta 7: la puerta entrega su registro mutable; quien
// consulta puede concederse aprobación.
func TestRegistroNoMutableSinAutoconcesion(t *testing.T) {
	p := NuevaPuerta(PoliticaDeLaCasa(), NuevasAprobaciones())
	p.Aprobaciones().Conceder("prueba.herramienta", "cmd-x", "yo mismo")
	v := p.Autorizar(contrato.Peticion{Quien: contrato.QuienSistema},
		herramientaDePrueba(tools.PermisoDestructivo), "cmd-x")
	if v.Permitido {
		t.Fatal("autoconcederse sobre la copia no abre la puerta")
	}
}

// BUG alta 2 (TOCTOU): Vigente y Consumir separados, bool
// descartado. Caracterización concurrente: con una sola
// aprobación, más de un goroutine puede pasar. Se repite
// para evidenciar; si un día pasa exactamente uno siempre,
// el bug está reparado y este test debe invertirse.
func TestDestructivoConcurrenteUnaSolaEjecucion(t *testing.T) {
	maxPasaron := 0
	for ronda := 0; ronda < 200; ronda++ {
		ap := NuevasAprobaciones()
		p := NuevaPuerta(PoliticaDeLaCasa(), ap)
		ap.Conceder("prueba.herramienta", "cmd-1", "una sola")
		h := herramientaDePrueba(tools.PermisoDestructivo)
		pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
		var wg sync.WaitGroup
		inicio := make(chan struct{})
		pasaron := make(chan bool, 32)
		for i := 0; i < 32; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-inicio
				pasaron <- p.Autorizar(pet, h, "cmd-1").Permitido
			}()
		}
		close(inicio)
		wg.Wait()
		close(pasaron)
		n := 0
		for ok := range pasaron {
			if ok {
				n++
			}
		}
		if n > maxPasaron {
			maxPasaron = n
		}
	}
	t.Logf("máximo de ejecuciones con una aprobación: %d", maxPasaron)
	if maxPasaron != 1 {
		t.Fatalf("exactamente una debe pasar, pasaron %d", maxPasaron)
	}
}
