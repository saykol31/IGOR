package behavior

import "testing"

// Bajas familia 2 (2026-12-15): «excelente pregunta» no
// aprueba la conducta anterior (+10) y enunciar la ley no
// corrige (-10). La aprobación y la corrección directas
// siguen puntuando igual.
func TestSenalExcelentePreguntaYEnunciarLeyNoPuntuan(t *testing.T) {
	casos := []struct {
		texto, tipo, clase string
		ok                 bool
	}{
		{"Excelente pregunta", "", "", false},
		{"Excelente pregunta, dime el estado de Jellyfin", "", "", false},
		{"La ley permanente dice que nunca se toca ese correo", "", "", false},
		{"Enuncio la ley: prohibido borrar sin autorización", "", "", false},
		{"Excelente pregunta, muy bien", SenalAprobacion, "", true},
		{"Quedó excelente", SenalAprobacion, "", true},
		{"Nunca jamás toques ese correo", SenalCorreccion, ClaseNoAbsoluto, true},
		{"La ley permanente dice que nunca se toca eso. Eso está mal", SenalCorreccion, ClaseNoDuda, true},
	}
	for _, c := range casos {
		s, ok := ClasificarSenal(c.texto)
		if ok != c.ok || s.Tipo != c.tipo || s.ClaseNo != c.clase {
			t.Errorf("%q: got %+v ok=%v, want %s/%s ok=%v", c.texto, s, ok, c.tipo, c.clase, c.ok)
		}
	}
}
