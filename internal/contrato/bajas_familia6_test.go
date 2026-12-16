package contrato

import "testing"

// RepuestosPct fuera de 0..100 no pasa; huecos nil sí.
func TestF6ValidarRepuestosYRangos(t *testing.T) {
	base := Instantanea{Fecha: "2026-12-15T12:00:00-06:00", Maquina: "legion", Corrida: "corta",
		SMART: []DatosSMART{{Dispositivo: "/dev/nvme0n1", Salud: "PASSED"}}}
	if err := base.Validar(); err != nil {
		t.Fatalf("huecos nil rechazados: %v", err)
	}
	malo := 101
	base.SMART[0].RepuestosPct = &malo
	if err := base.Validar(); err == nil {
		t.Fatal("repuestos 101% aceptado")
	}
}
