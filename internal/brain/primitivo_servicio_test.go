// ============================================================
// EL EXAMEN DE LA PUERTA — REBANADA 4.
//
// La puerta se examina en sus cuatro estados: ausente (no
// responde y lo dice al instante), presente (responde la
// tabla por el canal), trabada (el plazo manda y el tronco
// no se cuelga) y detenida (nadie espera en vano).
// ============================================================

package brain

import (
	"path/filepath"
	"testing"
	"time"
)

// servicioPresente entrena el transformer con la semilla,
// guarda sus pesos y abre el servicio desde ese archivo:
// el camino real de la puerta, sin atajos.
func servicioPresente(t *testing.T) *ServicioPrimitivo {
	t.Helper()
	c := NuevoClasificadorTransformer(0.5)
	c.Aprender(corpusSemilla())
	ruta := filepath.Join(t.TempDir(), "pesos.prim")
	if err := c.GuardarPRIM(ruta); err != nil {
		t.Fatalf("guardar los pesos del examen: %v", err)
	}
	s := NuevoServicioPrimitivo(ruta)
	if !s.Presente() {
		t.Fatal("el servicio debió nacer presente con pesos sanos")
	}
	return s
}

// TestServicioAusenteNoResponde: ruta vacía y ruta falsa
// dan un servicio ausente, declarado, que contesta «no
// respondió» al instante — sin plazo que esperar.
func TestServicioAusenteNoResponde(t *testing.T) {
	for _, ruta := range []string{"", filepath.Join(t.TempDir(), "no-existe.prim")} {
		s := NuevoServicioPrimitivo(ruta)
		if s.Presente() {
			t.Fatalf("ruta %q: el servicio debió nacer ausente", ruta)
		}
		s.Iniciar() // sin primitivo no hay obrero: no debe pasar nada
		antes := time.Now()
		_, ok := s.Clasificar(Evento{Tipo: "disco", Texto: "El G-DRIVE llegó al 77%"}, PlazoPrimitivo)
		if ok {
			t.Fatalf("ruta %q: un servicio ausente no puede responder", ruta)
		}
		if transcurrido := time.Since(antes); transcurrido > time.Second {
			t.Fatalf("ruta %q: el ausente tardó %v en decir que no", ruta, transcurrido)
		}
		s.Detener()
	}
}

// TestServicioPresenteRespondeLaTabla: por la puerta, un
// acontecimiento de la tabla vuelve con su veredicto.
func TestServicioPresenteRespondeLaTabla(t *testing.T) {
	s := servicioPresente(t)
	s.Iniciar()
	defer s.Detener()
	for _, f := range filasPuerta() {
		v, ok := s.Clasificar(f.ev, PlazoPrimitivo)
		if !ok {
			t.Fatalf("%s: el servicio presente no respondió", f.nombre)
		}
		if v.Clase != f.clase || v.Avisa != f.avisa || v.Motor != f.motor {
			t.Errorf("%s: veredicto = %+v, la tabla manda clase=%s avisa=%v motor=%v",
				f.nombre, v, f.clase, f.avisa, f.motor)
		}
	}
}

// TestServicioPlazoSinCuelgue: con el clasificador trabado,
// el plazo vence y Clasificar vuelve en falso sin colgar
// al llamante; al destrabar, la puerta vuelve a responder.
func TestServicioPlazoSinCuelgue(t *testing.T) {
	s := servicioPresente(t)
	liberar := make(chan struct{})
	s.clasificar = func(ev Evento) Veredicto {
		<-liberar
		return Veredicto{Clase: ClaseNormal}
	}
	s.Iniciar()
	defer s.Detener()
	ev := Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"}

	antes := time.Now()
	_, ok := s.Clasificar(ev, 50*time.Millisecond)
	if ok {
		t.Fatal("con el clasificador trabado, el plazo debió vencer sin respuesta")
	}
	if transcurrido := time.Since(antes); transcurrido > 2*time.Second {
		t.Fatalf("el plazo de 50 ms tardó %v en vencer: el tronco se colgó", transcurrido)
	}

	close(liberar) // el obrero termina la clasificación trabada y sigue
	antes = time.Now()
	v, ok := s.Clasificar(ev, PlazoPrimitivo)
	if transcurrido := time.Since(antes); transcurrido > 2*time.Second {
		t.Fatalf("tras destrabar, la puerta tardó %v: quedó muerta", transcurrido)
	}
	if !ok {
		t.Fatal("tras destrabar, la puerta debió volver a responder")
	}
	if v.Clase != ClaseNormal {
		t.Fatalf("el veredicto tras destrabar = %+v, se esperaba la clase del sustituto", v)
	}
}

// TestServicioDetenerNoCuelga: detener despierta a quien
// espera y las llamadas posteriores dicen «no respondió»
// al instante; detener dos veces no rompe nada.
func TestServicioDetenerNoCuelga(t *testing.T) {
	s := servicioPresente(t)
	s.Iniciar()
	ev := Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"}
	if _, ok := s.Clasificar(ev, PlazoPrimitivo); !ok {
		t.Fatal("el servicio recién iniciado debió responder")
	}
	s.Detener()
	s.Detener() // la segunda vez es un no-op, no un pánico
	antes := time.Now()
	if _, ok := s.Clasificar(ev, PlazoPrimitivo); ok {
		t.Fatal("un servicio detenido no puede responder")
	}
	if transcurrido := time.Since(antes); transcurrido > time.Second {
		t.Fatalf("tras detener, Clasificar tardó %v en decir que no", transcurrido)
	}
}
