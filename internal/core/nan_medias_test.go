package core

import "testing"

func TestMediasFilasContadorRechazanNoFinitos(t *testing.T) {
	crudo := []byte("'x,12/01/2026,12/01/2026 09:00:00,1,2,10.5\n" +
		"'x,12/02/2026,12/02/2026 09:00:00,1,2,NaN\n" +
		"'x,12/03/2026,12/03/2026 09:00:00,1,2,+Inf\n" +
		"'x,12/04/2026,12/04/2026 09:00:00,1,2,-5\n" +
		"'x,12/05/2026,12/05/2026 09:00:00,1,2,12,5\n")
	filas := filasCrudas(crudo)
	if len(filas) != 2 || filas["2026-12-01"] != "10.5" || filas["2026-12-05"] != "12.5" {
		t.Fatalf("filasCrudas = %v", filas)
	}
	acum := filasAcumulado([]byte("fecha,kwh\n2026-12-01,10.5\n2026-12-02,NaN\n2026-12-03,-1\n"))
	if len(acum) != 1 {
		t.Fatalf("filasAcumulado = %v", acum)
	}
}
