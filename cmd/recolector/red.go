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
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"igor/internal/contrato"
	"igor/internal/red"
	"igor/internal/tools/remote"
)

// interfazLAN busca la interfaz de la red local: la
// primera levantada, que no sea la de lazo, con una
// dirección IPv4. Devuelve su nombre, la IP propia y
// el bloque /24 a barrer (la red de esa IP con la
// máscara de un /24: el barrido se acota a 254
// direcciones aunque la máscara real sea más ancha).
func interfazLAN() (nombre, propia, bloque string, err error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", "", "", fmt.Errorf("listar interfaces: %w", err)
	}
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
			ip := ipnet.IP.To4()
			if ip == nil {
				continue
			}
			red := ip.Mask(net.CIDRMask(24, 32))
			return ifaz.Name, ip.String(), red.String() + "/24", nil
		}
	}
	return "", "", "", fmt.Errorf("sin interfaz de red local con IPv4")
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

// nombrar pregunta al DNS de la casa cómo se llama cada
// vecino, en paralelo: el gateway conoce los nombres de
// sus clientes DHCP. El que no tenga nombre queda con su
// MAC por identidad, que es lo que manda en esta casa.
func nombrar(disp []contrato.DispositivoRed) {
	var wg sync.WaitGroup
	for i := range disp {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			nombres, err := net.LookupAddr(disp[i].IP)
			if err == nil && len(nombres) > 0 {
				disp[i].Nombre = nombres[0]
			}
		}(i)
	}
	wg.Wait()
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
	nombrar(disp)
	maquina, _ := os.Hostname()
	fecha := time.Now().Format(time.RFC3339)
	censo := red.ArmarCenso(fecha, maquina, interfaz, bloque, propia, disp)
	censo.Notas = append(censo.Notas,
		"El censo cuenta los dispositivos que respondieron al barrido; un aparato dormido o que no responde al ping no sale.")
	if err := os.MkdirAll(salida, 0o755); err != nil {
		return fmt.Errorf("crear la salida: %w", err)
	}
	crudo, err := json.MarshalIndent(censo, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar: %w", err)
	}
	nombre := remote.NombreCenso(fecha)
	if err := os.WriteFile(filepath.Join(salida, nombre), crudo, 0o644); err != nil {
		return fmt.Errorf("escribir el censo: %w", err)
	}
	fmt.Println(filepath.Join(salida, nombre))
	return nil
}
