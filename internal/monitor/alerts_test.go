package monitor

import (
	"testing"

	"igor/internal/contrato"
)

func TestUmbralEspacio(t *testing.T) {
	inst := &contrato.Instantanea{Volumenes: []contrato.Volumen{{Ruta: "/datos", UsadoPct: 92}}}
	alertas := EvaluarInstantanea(inst, nil)
	if len(alertas) != 1 || alertas[0].Nivel != NivelActuar {
		t.Fatalf("92%% debe ser actuar: %+v", alertas)
	}
	inst.Volumenes[0].UsadoPct = 80
	if alertas := EvaluarInstantanea(inst, nil); len(alertas) != 0 {
		t.Fatalf("80%% debe estar tranquilo: %+v", alertas)
	}
}

func TestPendientesQueSuben(t *testing.T) {
	uno, cuatro := 1, 4
	antes := &contrato.Instantanea{SMART: []contrato.DatosSMART{{Dispositivo: "/dev/sda", Salud: "PASSED", SectoresPendientes: &uno}}}
	ahora := &contrato.Instantanea{SMART: []contrato.DatosSMART{{Dispositivo: "/dev/sda", Salud: "PASSED", SectoresPendientes: &cuatro}}}
	alertas := EvaluarInstantanea(ahora, antes)
	if len(alertas) != 1 || alertas[0].Nivel != NivelActuar {
		t.Fatalf("pendientes al alza debe ser actuar: %+v", alertas)
	}
}

func TestSmartFailed(t *testing.T) {
	inst := &contrato.Instantanea{SMART: []contrato.DatosSMART{{Dispositivo: "/dev/sdb", Salud: "FAILED"}}}
	alertas := EvaluarInstantanea(inst, nil)
	if len(alertas) != 1 || alertas[0].Nivel != NivelActuar {
		t.Fatalf("SMART FAILED debe ser actuar: %+v", alertas)
	}
}
