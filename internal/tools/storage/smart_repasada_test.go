package storage

import (
	"strings"
	"testing"

	"igor/internal/contrato"
)

// Repasada (medias, herramientas): el desgaste NVMe
// (percentage_used) que smartctl mide no se tira: llega a los
// datos y al texto del informe.
func TestSMARTDesgasteNVMeNoSeTira(t *testing.T) {
	d := contrato.DatosSMART{Dispositivo: "/dev/nvme0n1", Salud: "desconocida"}
	decodificarSMART([]byte(`{
		"model_name": "WD_BLACK SN7100 1TB",
		"smart_status": {"passed": true},
		"temperature": {"current": 35},
		"power_on_time": {"hours": 44},
		"nvme_smart_health_information_log": {"percentage_used": 37, "available_spare": 100, "power_on_hours": 44}
	}`), &d)
	if d.DesgastePct == nil || *d.DesgastePct != 37 {
		t.Fatalf("desgaste NVMe tirado: %+v", d)
	}
	if texto := TextoSMART(d); !strings.Contains(texto, "37") {
		t.Fatalf("el texto no reporta el desgaste medido: %q", texto)
	}
}

// Repasada: un 0% medido es un dato, no un hueco; y sin bloque
// NVMe el desgaste queda ausente (nil), no inventado en cero.
func TestSMARTDesgasteCeroMedidoYHueco(t *testing.T) {
	d := contrato.DatosSMART{Dispositivo: "/dev/nvme0n1", Salud: "desconocida"}
	decodificarSMART([]byte(muestraNVMe), &d)
	if d.DesgastePct == nil || *d.DesgastePct != 0 {
		t.Fatalf("percentage_used 0 medido debió llegar como 0 presente: %+v", d)
	}

	d = contrato.DatosSMART{Dispositivo: "/dev/sda", Salud: "desconocida"}
	decodificarSMART([]byte(muestraATA), &d)
	if d.DesgastePct != nil {
		t.Fatalf("sin bloque NVMe no hay desgaste que inventar: %+v", d)
	}
	if texto := TextoSMART(d); strings.Contains(texto, "desgaste") {
		t.Fatalf("el texto inventa desgaste sin medirlo: %q", texto)
	}
}
