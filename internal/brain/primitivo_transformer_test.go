// ============================================================
// EL EXAMEN DEL PRIMITIVO — REBANADA 2, PELDAÑO 3: EL
// TRANSFORMER.
//
// El mismo examen de siempre, entero: la tabla de seis
// filas de Esequiel, las variantes retenidas y la duda que
// sube. Este peldaño CIERRA la escalera: si el transformer
// no pasa el examen que pasaron el conteo, el MLP y la
// atención, el transformer no sube. Sin excepciones.
// ============================================================

package brain

import "testing"

func transformerEnsenado() *ClasificadorTransformer {
	c := NuevoClasificadorTransformer(0.5)
	c.Aprender(corpusSemilla())
	return c
}

// filasPuertaTrans son las seis filas de la tabla, con el
// acontecimiento y el veredicto que Esequiel manda.
func filasPuertaTrans() []struct {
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

// TestTransformerTablaDeEsequiel es la puerta para el
// transformer: las seis filas, enteras, como en los
// peldaños anteriores.
func TestTransformerTablaDeEsequiel(t *testing.T) {
	c := transformerEnsenado()
	for _, f := range filasPuertaTrans() {
		v := c.Clasificar(f.ev)
		if v.Clase != f.clase || v.Avisa != f.avisa || v.Motor != f.motor {
			t.Errorf("%s: veredicto = %+v, la tabla manda clase=%s avisa=%v motor=%v",
				f.nombre, v, f.clase, f.avisa, f.motor)
		}
	}
}

// TestTransformerVariantesRetenidas: frases NO enseñadas
// que comparten la forma de las de la casa deben caer en su
// clase, como en los peldaños anteriores. La del correo de
// Best Buy es el canario: dos palabras desconocidas alargan
// la frase, y la clase debe salir del contenido, no del
// largo.
func TestTransformerVariantesRetenidas(t *testing.T) {
	c := transformerEnsenado()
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

// TestTransformerLaDudaSube: lo que el transformer no
// conoce es anomalía, y una red sin enseñar solo puede
// decir anomalía.
func TestTransformerLaDudaSube(t *testing.T) {
	c := transformerEnsenado()
	v := c.Clasificar(Evento{Tipo: "sistema", Origen: "recolector", Texto: "zxqw blorp sin sentido alguno"})
	if v.Clase != ClaseAnomalia || !v.Avisa || !v.Motor {
		t.Errorf("lo desconocido debe subir a anomalía (sí/sí): %+v", v)
	}
	sinEnsenar := NuevoClasificadorTransformer(0.5)
	v = sinEnsenar.Clasificar(Evento{Tipo: "disco", Texto: "El G-DRIVE llegó al 77%"})
	if v.Clase != ClaseAnomalia {
		t.Errorf("un transformer sin enseñar solo puede decir anomalía: %+v", v)
	}
}

// TestTransformerDeterminista: la semilla es fija, así que
// criar dos veces el mismo cerebro da los mismos
// veredictos, número por número.
func TestTransformerDeterminista(t *testing.T) {
	a := transformerEnsenado()
	b := transformerEnsenado()
	for _, f := range filasPuertaTrans() {
		va := a.Clasificar(f.ev)
		vb := b.Clasificar(f.ev)
		if va != vb {
			t.Errorf("%s: dos crianzas dan veredictos distintos: %+v y %+v",
				f.nombre, va, vb)
		}
	}
}

// TestTransformerLaPerdidaBaja es la prueba de que la red
// aprende: la entropía cruzada sobre el corpus, tras
// entrenar, es menor que la de los pesos recién sembrados.
func TestTransformerLaPerdidaBaja(t *testing.T) {
	c := NuevoClasificadorTransformer(0.5)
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
