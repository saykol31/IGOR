package storage

import "testing"

func TestDispositivoSMARTSinOpciones(t *testing.T) {
	for _, d := range []string{"-a", "--scan", "/dev/sda;id", "sda", "/dev/../etc/passwd"} {
		if validarDispositivoSMART(d) {
			t.Errorf("aceptó %q", d)
		}
	}
	if !validarDispositivoSMART("/dev/nvme0n1") {
		t.Error("nvme")
	}
}
