// ============================================================
// EL EXAMEN DEL PRIMITIVO — REBANADA 2, PELDAÑO 1: EL MLP.
//
// El mismo examen de la rebanada 1, entero: la tabla de seis
// filas de Esequiel, las variantes retenidas y la duda que
// sube. Cada peldaño de la escalera se sella contra el
// anterior pasándolo todo; si el MLP no lo pasa, el MLP no
// sube. Sin excepciones.
// ============================================================

package brain

import "testing"

func mlpEnsenado() *ClasificadorMLP {
	c := NuevoClasificadorMLP(0.5)
	c.Aprender(corpusSemilla())
	return c
}

// filasPuertaMLP son las seis filas de la tabla, con el
// acontecimiento y el veredicto que Esequiel manda.
func filasPuertaMLP() []struct {
	nombre string
	ev     Evento
	clase  string
	avisa  bool
	motor  bool
} {
	return []struct {
		nombre string
		ev     Evento
		clase  string
		avisa  bool
		motor  bool
	}{
		{"NAS funcionando normalmente",
			Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"},
			ClaseNormal, false, false},
		{"Correo recibido",
			Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de Newegg"},
			ClaseCorreo, false, false},
		{"Disco próximo al límite",
			Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 77%"},
			ClaseDiscoLimite, true, false},
		{"Servicio autorizado caído",
			Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "La Legion no responde"},
			ClaseServicioCaido, true, false},
		{"Anomalía importante",
			Evento{Tipo: "orden", Origen: "ventana", Texto: "¿qué hago con el disco de 10 TB?"},
			ClaseAnomalia, true, true},
		{"Qwen principal caído",
			Evento{Tipo: "motor", Origen: "failover", Texto: "Qwen principal caído"},
			ClaseMotorCaido, true, false},
	}
}

// TestMLPTablaDeEsequiel es la puerta para el MLP: las seis
// filas, enteras, como en la rebanada 1.
func TestMLPTablaDeEsequiel(t *testing.T) {
	c := mlpEnsenado()
	for _, f := range filasPuertaMLP() {
		v := c.Clasificar(f.ev)
		if v.Clase != f.clase || v.Avisa != f.avisa || v.Motor != f.motor {
			t.Errorf("%s: veredicto = %+v, la tabla manda clase=%s avisa=%v motor=%v",
				f.nombre, v, f.clase, f.avisa, f.motor)
		}
	}
}

// TestMLPVariantesRetenidas: frases NO enseñadas que
// comparten la forma de las de la casa deben caer en su
// clase, como en la rebanada 1.
func TestMLPVariantesRetenidas(t *testing.T) {
	c := mlpEnsenado()
	variantes := []struct {
		ev    Evento
		clase string
	}{
		{Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 95%"}, ClaseDiscoLimite},
		{Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de Best Buy"}, ClaseCorreo},
		{Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "Jellyfin no responde"}, ClaseServicioCaido},
	}
	for _, v := range variantes {
		if got := c.Clasificar(v.ev); got.Clase != v.clase {
			t.Errorf("%q: clase = %s, se esperaba %s (veredicto %+v)",
				v.ev.Texto, got.Clase, v.clase, got)
		}
	}
}

// TestMLPLaDudaSube: lo que el MLP no conoce es anomalía, y
// un MLP sin enseñar solo puede decir anomalía.
func TestMLPLaDudaSube(t *testing.T) {
	c := mlpEnsenado()
	v := c.Clasificar(Evento{Tipo: "sistema", Origen: "recolector", Texto: "zxqw blorp sin sentido alguno"})
	if v.Clase != ClaseAnomalia || !v.Avisa || !v.Motor {
		t.Errorf("lo desconocido debe subir a anomalía (sí/sí): %+v", v)
	}
	sinEnsenar := NuevoClasificadorMLP(0.5)
	v = sinEnsenar.Clasificar(Evento{Tipo: "disco", Texto: "El G-DRIVE llegó al 77%"})
	if v.Clase != ClaseAnomalia {
		t.Errorf("un MLP sin enseñar solo puede decir anomalía: %+v", v)
	}
}

// TestMLPDeterminista: la semilla es fija, así que criar
// dos veces el mismo cerebro da los mismos veredictos,
// número por número.
func TestMLPDeterminista(t *testing.T) {
	a := mlpEnsenado()
	b := mlpEnsenado()
	for _, f := range filasPuertaMLP() {
		va := a.Clasificar(f.ev)
		vb := b.Clasificar(f.ev)
		if va != vb {
			t.Errorf("%s: dos crianzas dan veredictos distintos: %+v y %+v",
				f.nombre, va, vb)
		}
	}
}

// TestMLPLaPerdidaBaja es la prueba de que la red aprende:
// la entropía cruzada sobre el corpus, tras entrenar, es
// menor que la de los pesos recién sembrados.
func TestMLPLaPerdidaBaja(t *testing.T) {
	c := NuevoClasificadorMLP(0.5)
	ejemplos := corpusSemilla()
	c.preparar(ejemplos)
	antes := c.perdida(ejemplos)
	c.entrenar(ejemplos, c.Epocas)
	despues := c.perdida(ejemplos)
	t.Logf("pérdida inicial %.4f, pérdida final %.4f", antes, despues)
	if !(despues < antes) {
		t.Errorf("la pérdida debe bajar al entrenar: antes %.4f, después %.4f", antes, despues)
	}
}
