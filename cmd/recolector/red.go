// El modo red del recolector: la mano que censa la red
// local. Barre el bloque /24 de la propia máquina con
// ping, lee la tabla de vecinos que el barrido dejó y
// pregunta el nombre de cada vecino al DNS de la casa.
// No configura, no expulsa, no despierta: mirar, contar
// y nombrar lo que responda.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"igor/internal/utilidades"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"igor/internal/contrato"
	"igor/internal/red"
	"igor/internal/tools/remote"
)

// candidataLAN es una interfaz levantada con IPv4 que
// podría ser la de la casa.
type candidataLAN struct {
	nombre string
	propia string
}

// parseRutaDefecto lee /proc/net/route y devuelve la
// interfaz de la ruta por defecto de menor métrica.
func parseRutaDefecto(tabla string) (string, bool) {
	mejor, metrica := "", -1
	for _, linea := range strings.Split(tabla, "\n") {
		campos := strings.Fields(linea)
		if len(campos) < 8 || campos[1] != "00000000" {
			continue
		}
		m, err := strconv.Atoi(campos[6])
		if err != nil {
			continue
		}
		if metrica < 0 || m < metrica {
			mejor, metrica = campos[0], m
		}
	}
	return mejor, mejor != ""
}

// rangoIPv4 ordena las IPv4 de una interfaz por cuánto se
// parecen a la de la casa: la privada manda; una link-local
// (169.254/16, la que se pone sola cuando DHCP no contesta)
// solo vale si es la única (bajas familia 9: antes mandaba la
// primera que enumerara el sistema, sin criterio).
func rangoIPv4(ip net.IP) int {
	switch {
	case ip.IsPrivate():
		return 0
	case ip.IsLinkLocalUnicast():
		return 2
	case ip.IsUnspecified() || ip.IsMulticast():
		return 3
	default:
		return 1
	}
}

// elegirInterfaz escoge la candidata de la ruta por
// defecto: la primera que enumera el sistema puede ser
// docker0 o una virtual, y censar esa rotulándola LAN era
// mirar la red equivocada (medias repasada 2026-12-15).
// Sin ruta por defecto no se adivina. Si la interfaz trae
// varias IPv4, manda la de mejor rangoIPv4, no la primera.
func elegirInterfaz(cands []candidataLAN, devDefecto string) (nombre, propia, bloque string, err error) {
	if devDefecto == "" {
		return "", "", "", fmt.Errorf("sin ruta por defecto: no se adivina la interfaz de la LAN")
	}
	mejorRango := -1
	for _, c := range cands {
		if c.nombre != devDefecto {
			continue
		}
		ip := net.ParseIP(c.propia).To4()
		if ip == nil {
			continue
		}
		if rango := rangoIPv4(ip); mejorRango < 0 || rango < mejorRango {
			mejorRango = rango
			nombre, propia = c.nombre, c.propia
			bloque = ip.Mask(net.CIDRMask(24, 32)).String() + "/24"
		}
	}
	if mejorRango < 0 {
		return "", "", "", fmt.Errorf("la interfaz de la ruta por defecto (%s) no tiene IPv4 levantada", devDefecto)
	}
	return nombre, propia, bloque, nil
}

// interfazLAN busca la interfaz de la red local: la de la
// ruta por defecto, levantada y con IPv4. Devuelve su
// nombre, la IP propia y el bloque /24 a barrer (la red de
// esa IP con la máscara de un /24: el barrido se acota a
// 254 direcciones aunque la máscara real sea más ancha).
func interfazLAN() (nombre, propia, bloque string, err error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", "", "", fmt.Errorf("listar interfaces: %w", err)
	}
	var cands []candidataLAN
	for _, ifaz := range ifaces {
		if ifaz.Flags&net.FlagUp == 0 || ifaz.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifaz.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if ip := ipnet.IP.To4(); ip != nil {
				// Todas las IPv4 de la interfaz son candidatas:
				// elegirInterfaz decide con criterio, no el
				// orden en que el sistema las enumere.
				cands = append(cands, candidataLAN{nombre: ifaz.Name, propia: ip.String()})
			}
		}
	}
	tabla, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return "", "", "", fmt.Errorf("leer la tabla de rutas: %w", err)
	}
	dev, _ := parseRutaDefecto(string(tabla))
	return elegirInterfaz(cands, dev)
}

// barrer toca cada dirección del bloque con un ping
// corto, en paralelo acotado: el que responde queda en
// la tabla de vecinos del núcleo, que es lo que la mano
// lee después. Tocar no es entrar: es llamar a la
// puerta y anotar quién contesta.
func barrer(ctx context.Context, bloque string) error {
	_, redIP, err := net.ParseCIDR(bloque)
	if err != nil {
		return fmt.Errorf("bloque ilegible %q: %w", bloque, err)
	}
	base := redIP.IP.To4()
	sem := make(chan struct{}, 48)
	var wg sync.WaitGroup
	for i := 1; i <= 254; i++ {
		ip := net.IPv4(base[0], base[1], base[2], byte(i)).String()
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			c, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			_ = exec.CommandContext(c, "ping", "-c", "1", "-W", "1", ip).Run()
		}()
	}
	wg.Wait()
	return nil
}

// plazoDNS acota cada pregunta al DNS de la casa: una
// consulta colgada no puede colgar el censo entero (bajas
// familia 9). El gateway responde en milisegundos o no
// responde; tres segundos ya es paciencia de sobra.
const plazoDNS = 3 * time.Second

// buscadorNombre pregunta el nombre de una IP; es la costura
// que deja probar el plazo sin un DNS de verdad.
type buscadorNombre func(ctx context.Context, ip string) ([]string, error)

// nombrarCon pregunta en paralelo cómo se llama cada vecino,
// cada pregunta con su plazo: la que no conteste a tiempo
// deja el vecino con su MAC por identidad, que es lo que
// manda en esta casa.
func nombrarCon(ctx context.Context, disp []contrato.DispositivoRed, plazo time.Duration, buscar buscadorNombre) {
	var wg sync.WaitGroup
	for i := range disp {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c, cancel := context.WithTimeout(ctx, plazo)
			defer cancel()
			nombres, err := buscar(c, disp[i].IP)
			if err == nil && len(nombres) > 0 {
				disp[i].Nombre = nombres[0]
			}
		}(i)
	}
	wg.Wait()
}

// nombrar pregunta al DNS de la casa cómo se llama cada
// vecino: el gateway conoce los nombres de sus clientes DHCP.
func nombrar(ctx context.Context, disp []contrato.DispositivoRed) {
	resolvedor := &net.Resolver{}
	nombrarCon(ctx, disp, plazoDNS, resolvedor.LookupAddr)
}

// correrCenso es el modo red completo: barre, lee los
// vecinos, los nombra y deja el censo en la salida con
// su fecha.
func correrCenso(salida string) error {
	ctx := context.Background()
	interfaz, propia, bloque, err := interfazLAN()
	if err != nil {
		return err
	}
	if err := barrer(ctx, bloque); err != nil {
		return err
	}
	salidaVecinos, err := exec.CommandContext(ctx, "ip", "neigh", "show", "dev", interfaz).Output()
	if err != nil {
		return fmt.Errorf("leer la tabla de vecinos: %w", err)
	}
	disp := red.InterpretarVecinos(string(salidaVecinos))
	nombrar(ctx, disp)
	maquina, _ := os.Hostname()
	fecha := time.Now().Format(time.RFC3339)
	censo := red.ArmarCenso(fecha, maquina, interfaz, bloque, propia, disp)
	censo.Notas = append(censo.Notas,
		"El censo cuenta los vecinos confirmados (REACHABLE) tras el barrido; un aparato dormido o que no responde al ping no sale.")
	if err := utilidades.AsegurarDirectorioPrivado(salida); err != nil {
		return fmt.Errorf("crear la salida: %w", err)
	}
	crudo, err := json.MarshalIndent(censo, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar: %w", err)
	}
	nombre := remote.NombreCenso(fecha)
	if err := escribirParte(salida, filepath.Join(salida, nombre), crudo); err != nil {
		return fmt.Errorf("escribir el censo: %w", err)
	}
	fmt.Println(filepath.Join(salida, nombre))
	return nil
}
