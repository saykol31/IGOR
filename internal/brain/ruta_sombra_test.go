package brain

import "testing"

func TestSombraIntencionNoTema(t *testing.T) {
	casos := []struct {
		texto string
		clase string
		ruta  string
	}{
		{"¿Cómo está Jellyfin?", IntencionParteEstado, RutaMotorConFicha},
		{"¿Puede Jellyfin borrar una biblioteca sin aprobación?", IntencionPreguntaDoctrina, RutaMotorSolo},
		{"¿Qué diferencia hay entre un volumen y un montaje?", IntencionPreguntaDoctrina, RutaMotorSolo},
		{"Reinicia Jellyfin", IntencionOrdenAccion, RutaPuerta},
		{"Borra ese archivo", IntencionOrdenAccion, RutaPuerta},
		{"¿Cuántos correos tengo?", IntencionParteEstado, RutaMotorConFicha},
		{"Lista los últimos correos", IntencionParteEstado, RutaMotorConFicha},
		{"Jellyfin está caído, urgente", IntencionEmergencia, RutaMotorConFicha},
		{"Cuéntame un chiste", IntencionAnomalia, RutaMotorSolo},
	}
	for _, c := range casos {
		v := ClasificarIntencionSombra(c.texto)
		if v.Clase != c.clase || v.ConMotor != c.ruta {
			t.Errorf("%q: clase=%s ruta=%s, esperaba %s/%s", c.texto, v.Clase, v.ConMotor, c.clase, c.ruta)
		}
		if v.SinMotor == "" {
			t.Errorf("%q: sin ruta descerebrada", c.texto)
		}
	}
}

func TestSombraOrdenNuncaSaltaPuerta(t *testing.T) {
	v := ClasificarIntencionSombra("Apaga el servidor")
	if v.ConMotor != RutaPuerta || v.SinMotor != RutaPuerta {
		t.Fatalf("orden fuera de puerta: %+v", v)
	}
}
