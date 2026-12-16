package brain

import "testing"

func TestMiniIntencionNoTema(t *testing.T) {
	casos := map[string]string{
		"¿Cómo está Jellyfin?":                                  IntencionParteEstado,
		"¿Puede Jellyfin borrar una biblioteca sin aprobación?": IntencionPreguntaDoctrina,
		"Reinicia Jellyfin":                                     IntencionOrdenAccion,
		"Jellyfin se cayó, urgente":                             IntencionEmergencia,
	}
	for texto, esperada := range casos {
		clase, _, ok := ClasificarIntencionMini(texto)
		if !ok {
			t.Skip("modelo intencion.json no presente")
		}
		if clase != esperada {
			t.Errorf("%q: clase %q, esperada %q", texto, clase, esperada)
		}
	}
}
