package fotos

import (
	"reflect"
	"testing"
)

// Bajas familia 7: una ruta que empieza por «[unicas» no es
// la cabecera de la sección; no se pierde ni abre la sección
// antes de tiempo si vive en otra lista del detalle.
func TestLeerUnicasRutaQuePareceCabecera(t *testing.T) {
	detalle := "[duplicadas — ya en Immich] 1\n" +
		"[unicas x].jpg\n" +
		"\n" +
		"[unicas — Immich no las tiene, candidatas a entrar por la puerta] 3\n" +
		"[unicas x].jpg\n" +
		"[unicas] 3.jpg\n" +
		"otra.jpg\n" +
		"\n" +
		"[raras — no son foto ni video] 1\n" +
		"desktop.ini\n"
	quiero := []string{"[unicas x].jpg", "[unicas] 3.jpg", "otra.jpg"}
	if got := LeerUnicas([]byte(detalle)); !reflect.DeepEqual(got, quiero) {
		t.Fatalf("LeerUnicas = %q, quiero %q", got, quiero)
	}
}

// Bajas familia 7: lo que LineaDetalle escribe vuelve entero
// por LeerUnicas, incluso una ruta idéntica a una cabecera.
func TestLineaDetalleRutaCabeceraIdaYVuelta(t *testing.T) {
	for _, ruta := range []string{
		"[unicas x].jpg",
		"[unicas] 3",
		"[unicas — Immich no las tiene, candidatas a entrar por la puerta] 3",
	} {
		detalle := "[unicas] 1\n" + LineaDetalle(ruta) + "\n\n"
		if got := LeerUnicas([]byte(detalle)); len(got) != 1 || got[0] != ruta {
			t.Errorf("ida y vuelta de %q: LeerUnicas = %q", ruta, got)
		}
	}
}

// Bajas familia 7: una única repetida en el detalle se
// devuelve una sola vez, en su primera posición, para que el
// ingreso no la intente dos veces.
func TestLeerUnicasSinDuplicadas(t *testing.T) {
	detalle := "[unicas] 4\n" +
		"a.jpg\n" +
		"b.jpg\n" +
		"a.jpg\n" +
		"\"b.jpg\"\n" +
		"\n"
	quiero := []string{"a.jpg", "b.jpg"}
	if got := LeerUnicas([]byte(detalle)); !reflect.DeepEqual(got, quiero) {
		t.Fatalf("LeerUnicas = %q, quiero %q", got, quiero)
	}
}
