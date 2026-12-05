package remote

import "testing"

// H: el lanzamiento solo vale si el proceso quedó vivo.
func TestComprobarArranque(t *testing.T) {
	if err := comprobarArranque("331269\narrancado\n", "ingreso-corrida.log"); err != nil {
		t.Fatalf("con proceso vivo no debió fallar: %v", err)
	}
	if err := comprobarArranque("331269\nno-arranco\n", "ingreso-corrida.log"); err == nil {
		t.Fatal("sin proceso vivo el lanzamiento debió fallar")
	}
	if err := comprobarArranque("", "ingreso-corrida.log"); err == nil {
		t.Fatal("sin vuelta alguna el lanzamiento debió fallar")
	}
}
