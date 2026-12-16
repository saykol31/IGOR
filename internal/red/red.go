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
// <interfaz>» y se queda con los vecinos IPv4 confirmados:
// MAC y estado REACHABLE o PERMANENT. STALE, DELAY y PROBE
// no prueban que respondiera al barrido — son memoria o
// sonda en curso — y contarlos era afirmar presencia sin
// evidencia (medias repasada 2026-12-15).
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
		// La IPv4-mapped (::ffff:a.b.c.d) es el mismo
		// dispositivo que su IPv4: se normaliza para que el
		// censo no lo duplique (familia 6).
		ipTexto := ip.To4().String()
		var mac, estado string
		for i, c := range campos {
			if c == "lladdr" && i+1 < len(campos) {
				mac = campos[i+1]
			}
		}
		estado = campos[len(campos)-1]
		// La MAC se valida (EUI-48): basura tras «lladdr» no
		// es un dispositivo (familia 6).
		if hw, err := net.ParseMAC(mac); err != nil || len(hw) != 6 {
			continue
		}
		if estado != "REACHABLE" && estado != "PERMANENT" {
			continue
		}
		d := contrato.DispositivoRed{IP: ipTexto, MAC: mac, Estado: estado}
		if _, ok := porIP[d.IP]; !ok {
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
	// Una IP inválida o IPv6 no paniquea el orden: las IPv4
	// válidas van primero, numéricas, y el resto detrás por
	// texto, para que el orden sea estable y comparable
	// (familia 6).
	ipv4 := func(s string) net.IP {
		if ip := net.ParseIP(s); ip != nil {
			return ip.To4()
		}
		return nil
	}
	sort.Slice(disp, func(i, j int) bool {
		a, b := ipv4(disp[i].IP), ipv4(disp[j].IP)
		switch {
		case a != nil && b != nil:
			for k := 0; k < 4; k++ {
				if a[k] != b[k] {
					return a[k] < b[k]
				}
			}
			return disp[i].IP < disp[j].IP
		case a != nil:
			return true
		case b != nil:
			return false
		default:
			return disp[i].IP < disp[j].IP
		}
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
