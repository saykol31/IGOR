// La lógica pura del censo de red: interpretar la tabla
// de vecinos que deja el barrido y armar el censo. Sin
// red, sin comandos, sin reloj: lo mismo que el paquete
// fotos hace con el inventario, para poder probarlo todo
// en el banco sin una LAN delante.
package red

import (
	"net"
	"sort"
	"strings"

	"igor/internal/contrato"
)

// InterpretarVecinos lee la salida de «ip neigh show dev
// <interfaz>» y se queda con los vecinos IPv4 que tienen
// MAC y no están marcados como fallidos: los que de
// verdad respondieron. Si una IP sale dos veces, manda
// el mejor estado (un REACHABLE vale más que un STALE).
// El resultado va ordenado por IP, de menor a mayor,
// para que dos censos se puedan comparar a ojo.
func InterpretarVecinos(salida string) []contrato.DispositivoRed {
	porIP := map[string]contrato.DispositivoRed{}
	for _, linea := range strings.Split(salida, "\n") {
		campos := strings.Fields(linea)
		if len(campos) < 2 {
			continue
		}
		ip := net.ParseIP(campos[0])
		if ip == nil || ip.To4() == nil {
			continue // IPv6 o basura: este censo es de la LAN IPv4
		}
		var mac, estado string
		for i, c := range campos {
			if c == "lladdr" && i+1 < len(campos) {
				mac = campos[i+1]
			}
		}
		estado = campos[len(campos)-1]
		if mac == "" || estado == "FAILED" || estado == "INCOMPLETE" {
			continue
		}
		d := contrato.DispositivoRed{IP: campos[0], MAC: mac, Estado: estado}
		if viejo, ok := porIP[d.IP]; !ok || (viejo.Estado == "STALE" && estado != "STALE") {
			porIP[d.IP] = d
		}
	}
	disp := make([]contrato.DispositivoRed, 0, len(porIP))
	for _, d := range porIP {
		disp = append(disp, d)
	}
	Ordenar(disp)
	return disp
}

// Ordenar deja los dispositivos por IP numérica, de
// menor a mayor: 192.168.1.9 va antes que 192.168.1.77,
// cosa que el orden de texto no respeta.
func Ordenar(disp []contrato.DispositivoRed) {
	sort.Slice(disp, func(i, j int) bool {
		a := net.ParseIP(disp[i].IP).To4()
		b := net.ParseIP(disp[j].IP).To4()
		for k := 0; k < 4; k++ {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return false
	})
}

// ArmarCenso compone el censo con sus piezas ya
// recogidas: ordena los dispositivos y pone el total.
// Los nombres, si la mano los averiguó, ya vienen en
// cada dispositivo.
func ArmarCenso(fecha, maquina, interfaz, red, propia string, disp []contrato.DispositivoRed) contrato.CensoRed {
	Ordenar(disp)
	if disp == nil {
		disp = []contrato.DispositivoRed{}
	}
	return contrato.CensoRed{
		Fecha:        fecha,
		Maquina:      maquina,
		Interfaz:     interfaz,
		Red:          red,
		Propia:       propia,
		Total:        len(disp),
		Dispositivos: disp,
	}
}
