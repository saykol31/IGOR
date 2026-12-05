package security

import (
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// R: la lista firmada por Esequiel manda sobre cualquier
// aprobación — expresa o de la petición — y la consulta en
// seco la caza igual que la autorización, para que la
// evaluación previa detenga el plan antes del primer
// efecto. Lo no firmado no está prohibido.
func TestLaListaProhibidaFirmada(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	h := herramientaDePrueba(tools.PermisoDestructivo)
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	prohibidos := []string{
		"rm -rf /Igor", "rm -rf /", "rm -fr /home",
		"mkfs.ext4 /dev/sda1",
		"dd if=/dev/zero of=/dev/sda", "cat imagen > /dev/sdb",
		"shutdown now", "systemctl reboot",
		"chmod -R /Igor", "chown -R /",
	}
	for _, cmd := range prohibidos {
		ap.Conceder(h.Nombre(), cmd, "aprobación que no debe bastar")
		if v := p.Autorizar(pet, h, cmd); v.Permitido {
			t.Errorf("«%s» pasó la puerta con aprobación: la lista no manda", cmd)
		}
		if v := p.Consultar(pet, h, cmd); v.Permitido {
			t.Errorf("«%s» pasó la consulta en seco: la evaluación no lo cazaría", cmd)
		}
	}
	ap.Conceder(h.Nombre(), "ls /Igor", "el comando de siempre")
	if v := p.Autorizar(pet, h, "ls /Igor"); !v.Permitido {
		t.Errorf("un comando fuera de la lista no debía caer en ella: %s", v.Motivo)
	}
}
