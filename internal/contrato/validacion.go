package contrato

import (
	"fmt"
	"net"
	"path"
	"strings"
	"time"
	"unicode"
)

// Cotas de lista (bajas familia 3, 2026-12-15): generosas
// contra la casa real —una /24 tiene 254 vecinos, el diario
// se resume a 50 líneas, las clases son siete— pero finitas:
// un parte corrupto o hostil no cuelga al lector con millones
// de entradas. El archivo ya viene topado a 16 MiB en
// leerParte; esto juzga también fuera de esa puerta.
const (
	maxFallosIngreso   = 100000
	maxNotas           = 1000
	maxClases          = 1000
	maxBibliotecas     = 1000
	maxDispositivos    = 4096
	maxSMART           = 256
	maxVolumenes       = 1024
	maxServicios       = 4096
	maxErroresRegistro = 1000
)

func cota(nombre string, n, max int) error {
	if n > max {
		return fmt.Errorf("%s: %d entradas, cota %d", nombre, n, max)
	}
	return nil
}

func fechaMaquina(fecha, maquina string, version int) error {
	if version < 0 || version > VersionContrato {
		return fmt.Errorf("versión de contrato no soportada: %d (soportada hasta %d)", version, VersionContrato)
	}
	t, err := time.Parse(time.RFC3339, fecha)
	if err != nil {
		return fmt.Errorf("fecha no RFC3339: %q", fecha)
	}
	// Ventana real (bajas familia 3): la fecha es la hora de
	// la corrida. Antes de 2020 no existía Igor y un 0001 es
	// un reloj sin poner; más de 48 h en el futuro es un
	// reloj mal puesto en la mano, no una corrida. El pasado
	// dentro de la ventana se acepta: un parte atrasado se
	// procesa con la fecha que trae.
	if t.Before(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)) || t.After(time.Now().Add(48*time.Hour)) {
		return fmt.Errorf("fecha fuera de ventana real: %q", fecha)
	}
	if strings.TrimSpace(maquina) == "" || strings.IndexFunc(maquina, unicode.IsControl) >= 0 {
		return fmt.Errorf("máquina inválida")
	}
	return nil
}
func noNeg(nombre string, vals ...int) error {
	for _, v := range vals {
		if v < 0 {
			return fmt.Errorf("%s negativo", nombre)
		}
	}
	return nil
}
func nombreArchivo(n string) bool {
	// «..» y «.» pasan path.Base tal cual, pero no son
	// nombres de archivo: son directorios (medias repasada
	// 2026-12-15).
	return n == "" || (n != "." && n != ".." && path.Base(n) == n &&
		!strings.Contains(n, "\\") && strings.IndexFunc(n, unicode.IsControl) < 0)
}
func (i IngresoFotos) Validar() error {
	if err := fechaMaquina(i.Fecha, i.Maquina, i.Version); err != nil {
		return err
	}
	if err := cota("fallos de ingreso", len(i.Fallos), maxFallosIngreso); err != nil {
		return err
	}
	if err := cota("notas de ingreso", len(i.Notas), maxNotas); err != nil {
		return err
	}
	if i.Inventario == "" || !nombreArchivo(i.Inventario) || !nombreArchivo(i.Detalle) {
		return fmt.Errorf("nombre de archivo inválido")
	}
	if err := noNeg("conteo ingreso", i.Intentadas, i.Subidas, i.YaEstaban, i.Fallidas); err != nil {
		return err
	}
	if i.Fallidas != len(i.Fallos) || i.Intentadas != i.Subidas+i.YaEstaban+i.Fallidas {
		return fmt.Errorf("cuenta de ingreso inconsistente")
	}
	for _, f := range i.Fallos {
		if f.Ruta == "" || f.Motivo == "" {
			return fmt.Errorf("fallo de ingreso incompleto")
		}
	}
	return nil
}
func (i InventarioFotos) Validar() error {
	if err := fechaMaquina(i.Fecha, i.Maquina, i.Version); err != nil {
		return err
	}
	if err := cota("clases de inventario", len(i.Clases), maxClases); err != nil {
		return err
	}
	if err := cota("notas de inventario", len(i.Notas), maxNotas); err != nil {
		return err
	}
	if !nombreArchivo(i.Detalle) {
		return fmt.Errorf("detalle inválido")
	}
	if err := noNeg("conteo inventario", i.Registradas, i.EnDisco, i.Huerfanas, i.Duplicadas, i.Unicas, i.Repetidas, i.Raras, i.SinHash, i.PorClasificar); err != nil {
		return err
	}
	if i.Huerfanas != i.Duplicadas+i.Unicas+i.Raras+i.SinHash || i.Huerfanas > i.EnDisco || i.Repetidas > i.Huerfanas {
		return fmt.Errorf("cuenta de inventario inconsistente")
	}
	suma := i.PorClasificar
	for _, c := range i.Clases {
		if c.Clase == "" || c.Cantidad < 0 {
			return fmt.Errorf("clase inválida")
		}
		suma += c.Cantidad
	}
	if suma != i.Registradas {
		return fmt.Errorf("clases no suman registradas")
	}
	return nil
}
func (i InventarioMultimedia) Validar() error {
	if err := fechaMaquina(i.Fecha, i.Maquina, i.Version); err != nil {
		return err
	}
	if err := cota("bibliotecas", len(i.Bibliotecas), maxBibliotecas); err != nil {
		return err
	}
	if err := noNeg("conteo multimedia", i.Peliculas, i.Series, i.Episodios, i.Canciones, i.Videos); err != nil {
		return err
	}
	for _, b := range i.Bibliotecas {
		if b.Nombre == "" || b.Tipo == "" || b.Elementos < 0 {
			return fmt.Errorf("biblioteca inválida")
		}
	}
	return nil
}
func (c CensoRed) Validar() error {
	if err := fechaMaquina(c.Fecha, c.Maquina, c.Version); err != nil {
		return err
	}
	if err := cota("dispositivos de censo", len(c.Dispositivos), maxDispositivos); err != nil {
		return err
	}
	if err := cota("notas de censo", len(c.Notas), maxNotas); err != nil {
		return err
	}
	if c.Interfaz == "" || c.Total != len(c.Dispositivos) {
		return fmt.Errorf("censo inconsistente")
	}
	if _, _, err := net.ParseCIDR(c.Red); err != nil {
		return fmt.Errorf("red inválida")
	}
	if net.ParseIP(c.Propia) == nil {
		return fmt.Errorf("IP propia inválida")
	}
	for _, d := range c.Dispositivos {
		if net.ParseIP(d.IP) == nil {
			return fmt.Errorf("IP inválida %q", d.IP)
		}
		if _, err := net.ParseMAC(d.MAC); err != nil {
			return fmt.Errorf("MAC inválida %q", d.MAC)
		}
		if d.Estado == "" {
			return fmt.Errorf("estado vacío")
		}
	}
	return nil
}
func (i InstantaneaServicios) Validar() error {
	if err := fechaMaquina(i.Fecha, i.Maquina, i.Version); err != nil {
		return err
	}
	if len(i.Salida) > 1<<20 {
		return fmt.Errorf("salida de servicios demasiado larga")
	}
	return nil
}
func (i Instantanea) Validar() error {
	if err := fechaMaquina(i.Fecha, i.Maquina, i.Version); err != nil {
		return err
	}
	for _, lista := range []struct {
		nombre string
		n, max int
	}{
		{"SMART", len(i.SMART), maxSMART},
		{"volúmenes", len(i.Volumenes), maxVolumenes},
		{"servicios", len(i.Servicios), maxServicios},
		{"errores del registro", len(i.ErroresDelRegistro), maxErroresRegistro},
		{"notas de instantánea", len(i.Notas), maxNotas},
	} {
		if err := cota(lista.nombre, lista.n, lista.max); err != nil {
			return err
		}
	}
	if i.Corrida != "corta" && i.Corrida != "larga" {
		return fmt.Errorf("corrida inválida %q", i.Corrida)
	}
	for _, d := range i.SMART {
		// DesgastePct es el percentage_used NVMe, un byte del
		// firmware: puede pasar de 100 en un disco gastado,
		// pero no salir de 0..255 (bajas familia 3).
		fuera := func(p *int, min, max int) bool { return p != nil && (*p < min || *p > max) }
		if d.Dispositivo == "" || (d.Salud != "PASSED" && d.Salud != "FAILED" && d.Salud != "desconocida") ||
			fuera(d.TemperaturaC, -50, 150) || fuera(d.HorasEncendido, 0, 1<<31-1) ||
			fuera(d.SectoresReasignados, 0, 1<<31-1) || fuera(d.SectoresPendientes, 0, 1<<31-1) ||
			fuera(d.DesgastePct, 0, 255) || fuera(d.RepuestosPct, 0, 100) {
			return fmt.Errorf("SMART inválido %+v", d)
		}
	}
	for _, v := range i.Volumenes {
		if v.Ruta == "" || v.LibreBytes > v.TotalBytes || v.UsadoPct < 0 || v.UsadoPct > 100 {
			return fmt.Errorf("volumen inválido %+v", v)
		}
	}
	for _, s := range i.Servicios {
		if s.Nombre == "" || (s.Estado != "activo" && s.Estado != "degradado" && s.Estado != "caido" && s.Estado != "desconocido") {
			return fmt.Errorf("servicio inválido %+v", s)
		}
	}
	return nil
}
