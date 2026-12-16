// Salud SMART de los discos.
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"igor/internal/contrato"
)

// horasSmartctl es el power_on_time de smartctl tal como sale
// de los discos reales (R-4): un OBJETO {hours, minutes} en las
// versiones actuales — verificado contra el SN7100 y el
// WD40EMRX de la Legion — y un número pelado en las viejas. Se
// toleran las dos formas; lo que Igor guarda es el número de
// horas.
type horasSmartctl struct {
	Horas int
}

// UnmarshalJSON acepta el objeto y el número.
func (h *horasSmartctl) UnmarshalJSON(crudo []byte) error {
	var objeto struct {
		Hours int `json:"hours"`
	}
	if err := json.Unmarshal(crudo, &objeto); err == nil {
		h.Horas = objeto.Hours
		return nil
	}
	var numero int
	if err := json.Unmarshal(crudo, &numero); err != nil {
		return err
	}
	h.Horas = numero
	return nil
}

// salidaSmartctl es la parte del JSON de smartctl que Igor lee.
type salidaSmartctl struct {
	Modelo  string `json:"model_name"`
	Familia string `json:"model_family"`
	// Puntero a propósito: si el bloque no viene en la salida
	// (smartctl sin privilegios para abrir el disco), es nil y
	// NO hay veredicto — distinto de un veredicto malo.
	SmartStatus *struct {
		// Puntero: smart_status:{} no trae veredicto y no es
		// un FAILED; solo passed:false explícito lo es
		// (bajas familia 6).
		Passed *bool `json:"passed"`
	} `json:"smart_status"`
	Temperatura *struct {
		Actual *int `json:"current"`
	} `json:"temperature"`
	HorasEncendido *horasSmartctl `json:"power_on_time"`
	// ATA: la tabla de atributos clásica.
	TablaATA struct {
		Atributos []struct {
			ID     int    `json:"id"`
			Nombre string `json:"name"`
			Crudo  struct {
				Valor int `json:"value"`
			} `json:"raw"`
		} `json:"table"`
	} `json:"ata_smart_attributes"`
	// NVMe: el registro de salud. Puntero: si el bloque no viene
	// no hay desgaste medido, y un percentage_used de 0 presente
	// no se confunde con el hueco.
	SaludNVMe *struct {
		// Punteros: bloque presente sin el campo no inventa
		// un 0 medido (bajas familia 6).
		PctUsado      *int `json:"percentage_used"`
		RepuestosDisp *int `json:"available_spare"`
		PowerOnHours  *int `json:"power_on_hours"`
	} `json:"nvme_smart_health_information_log"`
}

// LeerSMART consulta la salud de un disco con smartctl. Si el disco
// o la herramienta no están, el resultado lo declara en vez de
// fallar: la instantánea registra el hueco, nunca lo disfraza.
func LeerSMART(ctx context.Context, dispositivo string, sat bool) (contrato.DatosSMART, error) {
	if _, err := exec.LookPath("smartctl"); err != nil {
		return contrato.DatosSMART{
			Dispositivo: dispositivo, Salud: "desconocida",
			ErrorDisponible: "smartctl no está instalado",
		}, nil
	}
	return leerSMARTCon(ctx, dispositivo, sat, func(ctx context.Context, args []string) ([]byte, error) {
		ctx2, cancelar := context.WithTimeout(ctx, 30*time.Second)
		defer cancelar()
		return exec.CommandContext(ctx2, "smartctl", args...).Output()
	})
}

// argumentosSMART arma la llamada a smartctl para un dialecto
// (-d) o sin dialecto si viene vacío.
func argumentosSMART(dialecto, dispositivo string) []string {
	args := []string{"-a", "-j"}
	if dialecto != "" {
		args = append(args, "-d", dialecto)
	}
	return append(args, dispositivo)
}

// leerSMARTCon prueba los dialectos que tocan: con sat pedido
// (puente USB/SATA) y fallido se reintenta sntasmedia antes de
// declarar el hueco — el T7 tras puente ASMedia no habla sat
// («unsupported scsi opcode») y sí sntasmedia, verificado en
// campo (bajas familia 6). Un veredicto, aunque sea FAILED, es
// dato y no se reintenta.
func leerSMARTCon(ctx context.Context, dispositivo string, sat bool, ejecutar func(context.Context, []string) ([]byte, error)) (contrato.DatosSMART, error) {
	d := contrato.DatosSMART{Dispositivo: dispositivo, Salud: "desconocida"}
	if !validarDispositivoSMART(dispositivo) {
		d.ErrorDisponible = "dispositivo no válido"
		return d, nil
	}
	dialectos := []string{""}
	if sat {
		dialectos = []string{"sat", "sntasmedia"}
	}
	for _, dialecto := range dialectos {
		intento := contrato.DatosSMART{Dispositivo: dispositivo, Salud: "desconocida"}
		salida, err := ejecutar(ctx, argumentosSMART(dialecto, dispositivo))
		if err != nil && len(salida) == 0 {
			intento.ErrorDisponible = fmt.Sprintf("smartctl falló: %v", err)
		} else {
			decodificarSMART(salida, &intento)
		}
		if intento.ErrorDisponible == "" {
			return intento, nil
		}
		if dialecto != "" {
			intento.ErrorDisponible += " (dialecto " + dialecto + ")"
		}
		d = intento
	}
	return d, nil
}

// decodificarSMART vuelca la salida JSON de smartctl en los datos
// de la instantánea. Vive separada de la llamada para poder
// probarla contra salidas reales capturadas de los discos (R-4).
func decodificarSMART(salida []byte, d *contrato.DatosSMART) {
	var s salidaSmartctl
	if err := json.Unmarshal(salida, &s); err != nil {
		d.ErrorDisponible = "respuesta de smartctl ilegible"
		return
	}
	d.Modelo = s.Modelo
	if d.Modelo == "" {
		d.Modelo = s.Familia
	}
	if s.SmartStatus == nil || s.SmartStatus.Passed == nil {
		// Sin bloque de salud —o con smart_status:{} sin
		// passed— no hay veredicto: la salud se queda en
		// «desconocida» y el hueco se declara. Antes estos
		// casos salían como FAILED, y un disco ilegible se
		// disfrazaba de disco muerto.
		d.ErrorDisponible = "smartctl no trajo veredicto de salud"
	} else if *s.SmartStatus.Passed {
		d.Salud = "PASSED"
	} else {
		d.Salud = "FAILED"
	}
	if s.Temperatura != nil && s.Temperatura.Actual != nil {
		temp := *s.Temperatura.Actual
		d.TemperaturaC = &temp
	}
	if s.HorasEncendido != nil {
		horas := s.HorasEncendido.Horas
		d.HorasEncendido = &horas
	}
	if s.SaludNVMe != nil {
		// El desgaste medido se guarda, no se tira (repasada
		// 2026-12-15): percentage_used tal cual lo da el
		// firmware. Bloque presente sin el campo: nil, no un
		// 0 inventado (bajas familia 6). Igual available_spare.
		if s.SaludNVMe.PctUsado != nil {
			desgaste := *s.SaludNVMe.PctUsado
			d.DesgastePct = &desgaste
		}
		if s.SaludNVMe.RepuestosDisp != nil {
			repuestos := *s.SaludNVMe.RepuestosDisp
			d.RepuestosPct = &repuestos
		}
		if d.HorasEncendido == nil && s.SaludNVMe.PowerOnHours != nil {
			// NVMe sin power_on_time arriba: su registro de salud
			// trae las horas como número pelado.
			horas := *s.SaludNVMe.PowerOnHours
			d.HorasEncendido = &horas
		}
	}
	for _, a := range s.TablaATA.Atributos {
		valor := a.Crudo.Valor
		switch a.ID {
		case 5: // Reallocated_Sector_Ct
			d.SectoresReasignados = &valor
		case 197: // Current_Pending_Sector
			d.SectoresPendientes = &valor
		}
	}
}

// DiscosDelSistema lista los dispositivos de bloque presentes,
// para que el recolector sepa qué discos mirar sin que nadie
// tenga que escribir la lista a mano (descubrimiento, no código).
func DiscosDelSistema() []string {
	entradas, err := os.ReadDir("/sys/block")
	if err != nil {
		return nil
	}
	var discos []string
	for _, e := range entradas {
		nombre := e.Name()
		if strings.HasPrefix(nombre, "sd") || strings.HasPrefix(nombre, "nvme") || strings.HasPrefix(nombre, "hd") {
			discos = append(discos, "/dev/"+nombre)
		}
	}
	return discos
}

// validarDispositivoSMART: solo /dev/<nombre> simple; un
// valor que empieza por guión sería opción de smartctl.
func validarDispositivoSMART(d string) bool {
	if !strings.HasPrefix(d, "/dev/") {
		return false
	}
	nombre := strings.TrimPrefix(d, "/dev/")
	if nombre == "" || strings.ContainsAny(nombre, "/\\ \t") {
		return false
	}
	for _, r := range nombre {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
			return false
		}
	}
	return !strings.Contains(nombre, "..")
}
