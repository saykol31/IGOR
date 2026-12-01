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
		Passed bool `json:"passed"`
	} `json:"smart_status"`
	Temperatura struct {
		Actual int `json:"current"`
	} `json:"temperature"`
	HorasEncendido horasSmartctl `json:"power_on_time"`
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
	// NVMe: el registro de salud.
	SaludNVMe struct {
		PctUsado      int `json:"percentage_used"`
		RepuestosDisp int `json:"available_spare"`
		PowerOnHours  int `json:"power_on_hours"`
	} `json:"nvme_smart_health_information_log"`
}

// LeerSMART consulta la salud de un disco con smartctl. Si el disco
// o la herramienta no están, el resultado lo declara en vez de
// fallar: la instantánea registra el hueco, nunca lo disfraza.
func LeerSMART(ctx context.Context, dispositivo string, sat bool) (contrato.DatosSMART, error) {
	d := contrato.DatosSMART{Dispositivo: dispositivo, Salud: "desconocida"}
	if dispositivo == "" {
		d.ErrorDisponible = "sin dispositivo nombrado"
		return d, nil
	}
	if _, err := exec.LookPath("smartctl"); err != nil {
		d.ErrorDisponible = "smartctl no está instalado"
		return d, nil
	}
	args := []string{"-a", "-j"}
	if sat {
		args = append(args, "-d", "sat")
	}
	args = append(args, dispositivo)
	ctx2, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()
	salida, err := exec.CommandContext(ctx2, "smartctl", args...).Output()
	if err != nil && len(salida) == 0 {
		d.ErrorDisponible = fmt.Sprintf("smartctl falló: %v", err)
		return d, nil
	}
	decodificarSMART(salida, &d)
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
	if s.SmartStatus == nil {
		// Sin bloque de salud no hay veredicto: la salud se
		// queda en «desconocida» y el hueco se declara. Antes
		// este caso salía como FAILED, y un disco ilegible se
		// disfrazaba de disco muerto (primera corrida).
		d.ErrorDisponible = "smartctl no trajo veredicto de salud"
	} else if s.SmartStatus.Passed {
		d.Salud = "PASSED"
	} else {
		d.Salud = "FAILED"
	}
	d.TemperaturaC = s.Temperatura.Actual
	d.HorasEncendido = s.HorasEncendido.Horas
	if d.HorasEncendido == 0 {
		// NVMe sin power_on_time arriba: su registro de salud
		// trae las horas como número pelado.
		d.HorasEncendido = s.SaludNVMe.PowerOnHours
	}
	for _, a := range s.TablaATA.Atributos {
		switch a.ID {
		case 5: // Reallocated_Sector_Ct
			d.SectoresReasignados = a.Crudo.Valor
		case 197: // Current_Pending_Sector
			d.SectoresPendientes = a.Crudo.Valor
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
