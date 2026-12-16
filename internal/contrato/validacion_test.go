package contrato

import "testing"

func TestContratosValidar(t *testing.T) {
	ok := IngresoFotos{Fecha: "2026-12-15T10:00:00-06:00", Maquina: "legion", Inventario: "inventario-20261215-100000.json", Intentadas: 2, Subidas: 1, Fallidas: 1, Fallos: []FalloIngreso{{Ruta: "a.jpg", Motivo: "x"}}}
	if err := ok.Validar(); err != nil {
		t.Fatal(err)
	}
	mal := ok
	mal.Fecha = "ayer"
	if mal.Validar() == nil {
		t.Error("fecha")
	}
	mal = ok
	mal.Detalle = "../fuera.txt"
	if mal.Validar() == nil {
		t.Error("traversal")
	}
	mal = ok
	mal.Subidas = 2
	if mal.Validar() == nil {
		t.Error("suma")
	}
	inv := InventarioFotos{Fecha: ok.Fecha, Maquina: "legion", Registradas: 1, EnDisco: 2, Huerfanas: 1, Unicas: 1, PorClasificar: 1}
	if err := inv.Validar(); err != nil {
		t.Fatal(err)
	}
	inv.Huerfanas = 2
	if inv.Validar() == nil {
		t.Error("huérfanas")
	}
	cen := CensoRed{Fecha: ok.Fecha, Maquina: "legion", Interfaz: "enp8s0", Red: "192.168.1.0/24", Propia: "192.168.1.72", Total: 1, Dispositivos: []DispositivoRed{{IP: "192.168.1.2", MAC: "aa:bb:cc:dd:ee:ff", Estado: "REACHABLE"}}}
	if err := cen.Validar(); err != nil {
		t.Fatal(err)
	}
	cen.Total = 2
	if cen.Validar() == nil {
		t.Error("total")
	}
	inst := Instantanea{Fecha: ok.Fecha, Maquina: "legion", Corrida: "corta", SMART: []DatosSMART{{Dispositivo: "/dev/sda", Salud: "PASSED"}}, Volumenes: []Volumen{{Ruta: "/", TotalBytes: 10, LibreBytes: 5, UsadoPct: 50}}, Servicios: []Servicio{{Nombre: "docker", Estado: "activo"}}}
	if err := inst.Validar(); err != nil {
		t.Fatal(err)
	}
	inst.Servicios[0].Estado = "inventado"
	if inst.Validar() == nil {
		t.Error("enum")
	}
}
