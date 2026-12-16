package contrato

import (
	"testing"
	"time"
)

// Bajas familia 3 (2026-12-15): fecha fuera de ventana real,
// DesgastePct sin rango y listas sin cota pasaban Validar.

func TestValidarFechaFueraDeVentana(t *testing.T) {
	base := Instantanea{Fecha: "2026-12-15T10:00:00-06:00", Maquina: "legion", Corrida: "corta"}
	if err := base.Validar(); err != nil {
		t.Fatal(err)
	}
	for _, fecha := range []string{
		"0001-01-01T00:00:00Z",
		"2019-12-31T23:59:59Z",
		"2999-01-01T00:00:00Z",
		time.Now().Add(72 * time.Hour).Format(time.RFC3339),
	} {
		mal := base
		mal.Fecha = fecha
		if mal.Validar() == nil {
			t.Errorf("fecha %q aceptada, quiero rechazo", fecha)
		}
	}
}

func TestValidarDesgastePctRango(t *testing.T) {
	// percentage_used NVMe es un byte: puede pasar de 100 en un
	// disco gastado, pero no salir de 0..255.
	for _, pct := range []int{-1, 256, 100000} {
		inst := Instantanea{Fecha: "2026-12-15T10:00:00-06:00", Maquina: "legion", Corrida: "corta",
			SMART: []DatosSMART{{Dispositivo: "/dev/nvme0", Salud: "PASSED", DesgastePct: &pct}}}
		if inst.Validar() == nil {
			t.Errorf("desgaste %d aceptado, quiero rechazo", pct)
		}
	}
	pct := 101
	inst := Instantanea{Fecha: "2026-12-15T10:00:00-06:00", Maquina: "legion", Corrida: "corta",
		SMART: []DatosSMART{{Dispositivo: "/dev/nvme0", Salud: "PASSED", DesgastePct: &pct}}}
	if err := inst.Validar(); err != nil {
		t.Errorf("desgaste 101 (NVMe gastado) rechazado: %v", err)
	}
}

func TestValidarListasConCota(t *testing.T) {
	fecha := "2026-12-15T10:00:00-06:00"
	notas := make([]string, 1001)
	for i := range notas {
		notas[i] = "nota"
	}
	ing := IngresoFotos{Fecha: fecha, Maquina: "legion", Inventario: "inventario-20261215-100000.json", Notas: notas}
	if ing.Validar() == nil {
		t.Error("notas de ingreso sin cota")
	}
	fallos := make([]FalloIngreso, 100001)
	for i := range fallos {
		fallos[i] = FalloIngreso{Ruta: "a.jpg", Motivo: "x"}
	}
	ing = IngresoFotos{Fecha: fecha, Maquina: "legion", Inventario: "inventario-20261215-100000.json",
		Intentadas: len(fallos), Fallidas: len(fallos), Fallos: fallos}
	if ing.Validar() == nil {
		t.Error("fallos de ingreso sin cota")
	}
	clases := make([]ConteoClase, 1001)
	for i := range clases {
		clases[i] = ConteoClase{Clase: "familia"}
	}
	inv := InventarioFotos{Fecha: fecha, Maquina: "legion", Clases: clases}
	if inv.Validar() == nil {
		t.Error("clases de inventario sin cota")
	}
	bibs := make([]BibliotecaJellyfin, 1001)
	for i := range bibs {
		bibs[i] = BibliotecaJellyfin{Nombre: "b", Tipo: "movies"}
	}
	mul := InventarioMultimedia{Fecha: fecha, Maquina: "legion", Bibliotecas: bibs}
	if mul.Validar() == nil {
		t.Error("bibliotecas sin cota")
	}
	disp := make([]DispositivoRed, 4097)
	for i := range disp {
		disp[i] = DispositivoRed{IP: "192.168.1.2", MAC: "aa:bb:cc:dd:ee:ff", Estado: "REACHABLE"}
	}
	cen := CensoRed{Fecha: fecha, Maquina: "legion", Interfaz: "enp8s0", Red: "192.168.1.0/24",
		Propia: "192.168.1.72", Total: len(disp), Dispositivos: disp}
	if cen.Validar() == nil {
		t.Error("dispositivos de censo sin cota")
	}
	smart := make([]DatosSMART, 257)
	for i := range smart {
		smart[i] = DatosSMART{Dispositivo: "/dev/sda", Salud: "PASSED"}
	}
	vols := make([]Volumen, 1025)
	for i := range vols {
		vols[i] = Volumen{Ruta: "/"}
	}
	servs := make([]Servicio, 4097)
	for i := range servs {
		servs[i] = Servicio{Nombre: "docker", Estado: "activo"}
	}
	errores := make([]string, 1001)
	for i := range errores {
		errores[i] = "error"
	}
	for nombre, inst := range map[string]Instantanea{
		"smart":     {Fecha: fecha, Maquina: "legion", Corrida: "corta", SMART: smart},
		"volumenes": {Fecha: fecha, Maquina: "legion", Corrida: "corta", Volumenes: vols},
		"servicios": {Fecha: fecha, Maquina: "legion", Corrida: "corta", Servicios: servs},
		"errores":   {Fecha: fecha, Maquina: "legion", Corrida: "corta", ErroresDelRegistro: errores},
		"notas":     {Fecha: fecha, Maquina: "legion", Corrida: "corta", Notas: notas},
	} {
		if inst.Validar() == nil {
			t.Errorf("lista %s de instantánea sin cota", nombre)
		}
	}
}

func TestValidarVersionContrato(t *testing.T) {
	fecha := "2026-12-15T10:00:00-06:00"
	// 0 = parte viejo sin campo: se sigue leyendo. 1 = actual.
	// Mayor que la soportada o negativa: rechazo, no adivinanza.
	for _, v := range []int{0, VersionContrato} {
		inst := Instantanea{Version: v, Fecha: fecha, Maquina: "legion", Corrida: "corta"}
		if err := inst.Validar(); err != nil {
			t.Errorf("versión %d rechazada: %v", v, err)
		}
	}
	for _, v := range []int{-1, VersionContrato + 1, 99} {
		validos := []error{
			IngresoFotos{Version: v, Fecha: fecha, Maquina: "legion", Inventario: "inventario-20261215-100000.json"}.Validar(),
			InventarioFotos{Version: v, Fecha: fecha, Maquina: "legion"}.Validar(),
			InventarioMultimedia{Version: v, Fecha: fecha, Maquina: "legion"}.Validar(),
			CensoRed{Version: v, Fecha: fecha, Maquina: "legion", Interfaz: "enp8s0", Red: "192.168.1.0/24", Propia: "192.168.1.72"}.Validar(),
			Instantanea{Version: v, Fecha: fecha, Maquina: "legion", Corrida: "corta"}.Validar(),
			InstantaneaServicios{Version: v, Fecha: fecha, Maquina: "legion"}.Validar(),
		}
		for i, err := range validos {
			if err == nil {
				t.Errorf("versión %d aceptada en contrato %d", v, i)
			}
		}
	}
}
