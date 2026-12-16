package brain

import "testing"

// Bajas familia 2 (2026-12-15): el prefijo de orden exige
// palabra completa. «Borrador…» y «apagado…» empiezan como
// borra/apaga pero no ordenan nada; la orden legítima,
// también con pronombre pegado, sigue en la puerta.
func TestSombraBorradorYApagadoNoSonOrden(t *testing.T) {
	casos := []struct {
		texto string
		clase string
	}{
		{"Borrador del parte diario", IntencionParteEstado},
		{"Apagado está Jellyfin, ¿cómo está?", IntencionParteEstado},
		{"Archivado quedó el correo, ¿cuántos correos tengo?", IntencionParteEstado},
		{"Borra ese archivo", IntencionOrdenAccion},
		{"Apaga el servidor", IntencionOrdenAccion},
		{"Borralo ahora", IntencionOrdenAccion},
		{"Reinicia Jellyfin", IntencionOrdenAccion},
		{"Marca ese correo", IntencionOrdenAccion},
		{"Para el contador", IntencionOrdenAccion},
	}
	for _, c := range casos {
		v := ClasificarIntencionSombra(c.texto)
		if v.Clase != c.clase {
			t.Errorf("%q: clase %s, quiero %s", c.texto, v.Clase, c.clase)
		}
		if c.clase == IntencionOrdenAccion && v.ConMotor != RutaPuerta {
			t.Errorf("%q: orden fuera de la puerta: %s", c.texto, v.ConMotor)
		}
	}
}
