package storage

import (
	"context"
	"strings"
	"testing"

	"igor/internal/contrato"
)

// Familia 6: en un sobremontaje manda la ÚLTIMA línea de
// /proc/mounts (la que tapa a las demás), no la primera.
func TestBajasSobremontajeUltimaLinea(t *testing.T) {
	crudo := strings.Join([]string{
		"/dev/sda1 / ext4 rw 0 0",
		"/dev/sdb1 /datos ext4 rw 0 0",
		"proc /proc proc rw 0 0",
		"/dev/sdc1 /datos ntfs3 rw 0 0",
		"/dev/sdd1 /con\\040espacio ext4 rw 0 0",
		"",
	}, "\n")
	ms := parsearMontajes(crudo)
	if len(ms) != 3 {
		t.Fatalf("montajes: %+v", ms)
	}
	porRuta := map[string]montaje{}
	for _, m := range ms {
		porRuta[m.ruta] = m
	}
	if porRuta["/datos"].dispositivo != "/dev/sdc1" || porRuta["/datos"].fs != "ntfs3" {
		t.Fatalf("sobremontaje: ganó la primera línea: %+v", porRuta["/datos"])
	}
	if _, ok := porRuta["/con espacio"]; !ok {
		t.Fatalf("ruta escapada perdida: %+v", ms)
	}
}

// Familia 6: UsadoPct como df — usado/(usado+disponible), no
// (total-bavail)/total, que cuenta la reserva de root como
// usada y mueve los umbrales; y redondeado, no truncado.
func TestBajasUsadoPctComoDf(t *testing.T) {
	// 100 bloques: 10 libres, 5 disponibles (5 de reserva).
	// df: usado 90, 90/(90+5)=94,7 → 95. Antes: 95 también…
	// el caso que separa: 50 libres, 45 disponibles:
	// df 50/(50+45)=52,6 → 53; antes (100-45)/100=55.
	v := volumenDesdeStatfs("/x", 100, 50, 45, 4096)
	if v.UsadoPct != 53 {
		t.Fatalf("UsadoPct = %d, esperaba 53 (df)", v.UsadoPct)
	}
	if v.TotalBytes != 100*4096 || v.LibreBytes != 45*4096 {
		t.Fatalf("bytes mal: %+v", v)
	}
	// Sin disponible es 100 aunque quede reserva libre.
	if v := volumenDesdeStatfs("/x", 100, 5, 0, 4096); v.UsadoPct != 100 {
		t.Fatalf("sin disponible debe ser 100: %+v", v)
	}
	// Redondeo: 89,6 no se trunca a 89 retrasando la alerta.
	// usado=896, disponible=104 → 89,6 → 90.
	if v := volumenDesdeStatfs("/x", 1000, 104, 104, 1); v.UsadoPct != 90 {
		t.Fatalf("89,6 truncado a %d", v.UsadoPct)
	}
}

// Familia 6: smart_status:{} no trae veredicto; no es FAILED.
// Solo passed:false explícito es FAILED.
func TestBajasSmartStatusVacio(t *testing.T) {
	d := contrato.DatosSMART{Dispositivo: "/dev/sda", Salud: "desconocida"}
	decodificarSMART([]byte(`{"model_name":"X","smart_status":{}}`), &d)
	if d.Salud != "desconocida" || d.ErrorDisponible == "" {
		t.Fatalf("smart_status:{} sin passed no es FAILED: %+v", d)
	}
	d = contrato.DatosSMART{Dispositivo: "/dev/sda", Salud: "desconocida"}
	decodificarSMART([]byte(`{"smart_status":{"passed":false}}`), &d)
	if d.Salud != "FAILED" {
		t.Fatalf("passed:false explícito sí es FAILED: %+v", d)
	}
}

// Familia 6: bloque NVMe presente sin percentage_used no
// inventa desgaste 0; el 0 medido sí llega (ya sano, se fija).
func TestBajasNVMeSinPercentageUsed(t *testing.T) {
	d := contrato.DatosSMART{Dispositivo: "/dev/nvme0n1", Salud: "desconocida"}
	decodificarSMART([]byte(`{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"available_spare":100,"power_on_hours":44}}`), &d)
	if d.DesgastePct != nil {
		t.Fatalf("sin percentage_used el desgaste se inventó: %d", *d.DesgastePct)
	}
}

// Familia 6: el T7 tras puente ASMedia no habla sat
// («unsupported scsi opcode»); habla sntasmedia. Con sat
// pedido y fallido se reintenta sntasmedia antes de declarar
// el hueco; si sat responde, no hay segundo intento.
func TestBajasSMARTReintentoSntasmedia(t *testing.T) {
	var llamadas [][]string
	ejecutar := func(_ context.Context, args []string) ([]byte, error) {
		llamadas = append(llamadas, args)
		for _, a := range args {
			if a == "sntasmedia" {
				return []byte(`{"model_name":"Samsung Portable SSD T7","smart_status":{"passed":true},"temperature":{"current":40}}`), nil
			}
		}
		return []byte(`{"smartctl":{"messages":[{"string":"unsupported scsi opcode"}]}}`), nil
	}
	d, err := leerSMARTCon(context.Background(), "/dev/sdb", true, ejecutar)
	if err != nil || d.Salud != "PASSED" || d.ErrorDisponible != "" {
		t.Fatalf("sntasmedia debió rescatar la lectura: %+v %v", d, err)
	}
	if len(llamadas) != 2 {
		t.Fatalf("llamadas: %v", llamadas)
	}

	llamadas = nil
	ejecutarOK := func(_ context.Context, args []string) ([]byte, error) {
		llamadas = append(llamadas, args)
		return []byte(`{"smart_status":{"passed":true}}`), nil
	}
	d, _ = leerSMARTCon(context.Background(), "/dev/sda", true, ejecutarOK)
	if d.Salud != "PASSED" || len(llamadas) != 1 {
		t.Fatalf("sat que responde no se reintenta: %+v %v", d, llamadas)
	}

	// Sin sat pedido no se inventa dialecto: un solo intento.
	llamadas = nil
	_, _ = leerSMARTCon(context.Background(), "/dev/sda", false, ejecutar)
	if len(llamadas) != 1 || strings.Contains(strings.Join(llamadas[0], " "), "-d") {
		t.Fatalf("sin sat no debe llevar -d: %v", llamadas)
	}
}

// available_spare no se tira y lo no medido no se imprime como 0.
func TestF6RepuestosYHuecosSMART(t *testing.T) {
	d := contrato.DatosSMART{Dispositivo: "/dev/nvme0n1", Salud: "desconocida"}
	decodificarSMART([]byte(`{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"percentage_used":37,"available_spare":7,"power_on_hours":44}}`), &d)
	if d.RepuestosPct == nil || *d.RepuestosPct != 7 {
		t.Fatalf("available_spare tirado: %+v", d.RepuestosPct)
	}
	if d.TemperaturaC != nil || d.SectoresReasignados != nil || d.SectoresPendientes != nil {
		t.Fatalf("hueco convertido en cero medido: %+v", d)
	}
	if d.HorasEncendido == nil || *d.HorasEncendido != 44 {
		t.Fatalf("horas NVMe perdidas: %+v", d.HorasEncendido)
	}
	texto := TextoSMART(d)
	if strings.Contains(texto, "0 °C") || strings.Contains(texto, "reasignados 0") {
		t.Fatalf("texto inventa ceros: %s", texto)
	}
	if !strings.Contains(texto, "repuestos 7%") {
		t.Fatalf("texto no dice repuestos medidos: %s", texto)
	}
}

// Un montaje ilegible no se salta en silencio ni tira los demás.
func TestF6VolumenesParcialDeclarado(t *testing.T) {
	montajes := []montaje{{ruta: "/", dispositivo: "/dev/sda1", fs: "ext4"}, {ruta: "/roto", dispositivo: "/dev/sdb1", fs: "ext4"}}
	vols, err := volumenesDesde(montajes, func(ruta string) (contrato.Volumen, error) {
		if ruta == "/roto" {
			return contrato.Volumen{}, errPruebaF6
		}
		return contrato.Volumen{Ruta: ruta, TotalBytes: 10, LibreBytes: 5, UsadoPct: 50}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "/roto") {
		t.Fatalf("montaje ilegible saltado en silencio: vols=%+v err=%v", vols, err)
	}
	if len(vols) != 1 || vols[0].Ruta != "/" {
		t.Fatalf("el parcial bueno se perdió: %+v", vols)
	}
}

var errPruebaF6 = errorF6("statfs caído")

type errorF6 string

func (e errorF6) Error() string { return string(e) }
