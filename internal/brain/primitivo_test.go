// ============================================================
// EL EXAMEN DEL PRIMITIVO — REBANADA 1.
//
// La puerta de despliegue: la tabla de seis filas de
// Esequiel (2026-12-08) ENTERA. Un primitivo que no pasa
// la tabla no se despliega. Sin excepciones.
// ============================================================

package brain

import "testing"

// corpusSemilla son las primeras filas-ejemplo del corpus
// chico: frases reales de la casa con la clase puesta por
// la tabla de Esequiel y la semilla aprobada el 2026-12-08.
func corpusSemilla() []Ejemplo {
	return []Ejemplo{
		// normal: el silencio de la salud
		{Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"}, ClaseNormal},
		{Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "Instantánea del censo sin novedad"}, ClaseNormal},
		{Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS sigue en línea"}, ClaseNormal},
		{Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "Todo en orden en el servidor"}, ClaseNormal},
		// correo: clasifica en casa, sin avisar
		{Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de Newegg"}, ClaseCorreo},
		{Evento{Tipo: "correo", Origen: "poste", Texto: "Entró un correo de Amazon al buzón"}, ClaseCorreo},
		{Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de TXU"}, ClaseCorreo},
		{Evento{Tipo: "correo", Origen: "poste", Texto: "Correo nuevo en el buzón"}, ClaseCorreo},
		// disco-limite: avisa
		{Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 77%"}, ClaseDiscoLimite},
		{Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 88%"}, ClaseDiscoLimite},
		{Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "Disco próximo al límite en el NAS"}, ClaseDiscoLimite},
		{Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El disco del NAS está al 91%"}, ClaseDiscoLimite},
		// servicio-caido: avisa y activa la recuperación medular
		{Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "La Legion no responde"}, ClaseServicioCaido},
		{Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "El servicio Jellyfin no responde"}, ClaseServicioCaido},
		{Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "Poste no responde"}, ClaseServicioCaido},
		{Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "Un servicio autorizado dejó de responder"}, ClaseServicioCaido},
		// anomalia: despierta a Qwen
		{Evento{Tipo: "orden", Origen: "ventana", Texto: "¿qué hago con el disco de 10 TB?"}, ClaseAnomalia},
		{Evento{Tipo: "orden", Origen: "ventana", Texto: "¿debo comprar el disco ahora o esperar?"}, ClaseAnomalia},
		{Evento{Tipo: "red", Origen: "recolector-red", Texto: "Apareció un dispositivo desconocido en la red"}, ClaseAnomalia},
		{Evento{Tipo: "sistema", Origen: "recolector", Texto: "Hay un consumo que no cuadra"}, ClaseAnomalia},
		// motor-caido: permanece operativo, pide recuperación
		{Evento{Tipo: "motor", Origen: "failover", Texto: "Qwen principal caído"}, ClaseMotorCaido},
		{Evento{Tipo: "motor", Origen: "failover", Texto: "Qwen no responde en la MSI"}, ClaseMotorCaido},
		{Evento{Tipo: "motor", Origen: "failover", Texto: "El motor principal dejó de responder"}, ClaseMotorCaido},
		{Evento{Tipo: "motor", Origen: "failover", Texto: "llama-server no responde"}, ClaseMotorCaido},
		// medula: la médula lo sabe o lo hace; se avisa, sin motor
		{Evento{Tipo: "orden", Origen: "ventana", Texto: "Anota: el DVR queda con la IP fija"}, ClaseMedula},
		{Evento{Tipo: "orden", Origen: "ventana", Texto: "¿cuánto se gastó de corriente ayer?"}, ClaseMedula},
		{Evento{Tipo: "orden", Origen: "ventana", Texto: "¿cuántas fotos hay?"}, ClaseMedula},
		{Evento{Tipo: "orden", Origen: "ventana", Texto: "¿cuánto falta para los 1.000 kWh?"}, ClaseMedula},
	}
}

func primitivoEnsenado() *Primitivo {
	p := NuevoPrimitivo(0.5)
	p.Aprender(corpusSemilla())
	return p
}

// TestTablaDeEsequiel es la puerta: las seis filas, enteras.
func TestTablaDeEsequiel(t *testing.T) {
	p := primitivoEnsenado()
	filas := []struct {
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
	for _, f := range filas {
		v := p.Clasificar(f.ev)
		if v.Clase != f.clase || v.Avisa != f.avisa || v.Motor != f.motor {
			t.Errorf("%s: veredicto = %+v, la tabla manda clase=%s avisa=%v motor=%v",
				f.nombre, v, f.clase, f.avisa, f.motor)
		}
	}
}

// TestVariantesRetenidas: frases NO enseñadas que comparten
// la forma de las de la casa deben caer en su clase.
func TestVariantesRetenidas(t *testing.T) {
	p := primitivoEnsenado()
	variantes := []struct {
		ev    Evento
		clase string
	}{
		{Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 95%"}, ClaseDiscoLimite},
		{Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de Best Buy"}, ClaseCorreo},
		{Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "Jellyfin no responde"}, ClaseServicioCaido},
	}
	for _, v := range variantes {
		if got := p.Clasificar(v.ev); got.Clase != v.clase {
			t.Errorf("%q: clase = %s, se esperaba %s (veredicto %+v)",
				v.ev.Texto, got.Clase, v.clase, got)
		}
	}
}

// TestLaDudaSube: lo que el primitivo no conoce es anomalía.
func TestLaDudaSube(t *testing.T) {
	p := primitivoEnsenado()
	v := p.Clasificar(Evento{Tipo: "sistema", Origen: "recolector", Texto: "zxqw blorp sin sentido alguno"})
	if v.Clase != ClaseAnomalia || !v.Avisa || !v.Motor {
		t.Errorf("lo desconocido debe subir a anomalía (sí/sí): %+v", v)
	}
	sinEnsenar := NuevoPrimitivo(0.5)
	v = sinEnsenar.Clasificar(Evento{Tipo: "disco", Texto: "El G-DRIVE llegó al 77%"})
	if v.Clase != ClaseAnomalia {
		t.Errorf("un primitivo sin enseñar solo puede decir anomalía: %+v", v)
	}
}

// TestNumerosDigitoADigito: la regla de magnitudes del
// tokenizador. Los acentos se normalizan (bajas familia 4).
func TestNumerosDigitoADigito(t *testing.T) {
	toks := Tokenizar("El G-DRIVE llegó al 77%")
	esperados := []string{"el", "g", "drive", "llego", "al", "7", "7", "%"}
	if len(toks) != len(esperados) {
		t.Fatalf("tokens = %v, se esperaban %v", toks, esperados)
	}
	for i := range esperados {
		if toks[i] != esperados[i] {
			t.Fatalf("tokens = %v, se esperaban %v", toks, esperados)
		}
	}
}

// TestSerializarEsDeterminista: los campos salen en orden
// alfabético, siempre la misma escritura para el mismo hecho.
func TestSerializarEsDeterminista(t *testing.T) {
	a := Serializar(Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "x",
		Campos: map[string]string{"valor": "77", "nodo": "omv"}})
	b := Serializar(Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "x",
		Campos: map[string]string{"nodo": "omv", "valor": "77"}})
	if a != b {
		t.Errorf("la serialización debe ser canónica:\n%s\n%s", a, b)
	}
}
