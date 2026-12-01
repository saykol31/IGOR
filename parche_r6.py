#!/usr/bin/env python3
# Parche R-6 — Integración OMV (plan_rebanadas_revision.md).
# Se aplica DESPUÉS de parche_r5.py.
#
# 1) Salud() incorpora los servicios que el monitor vigila:
#    Jellyfin por su HTTP (el adaptador ChequeoJellyfin, que
#    existía sin llamantes) y Docker, Samba y poste en la Legion
#    por el brazo SSH (ServiciosRemotos, lectura pura). Sin brazo
#    o sin pulso, cada servicio se declara desconocido.
# 2) Las alertas de las instantáneas se publican en el difusor:
#    el coordinador gana FijarAvisador (el mismo patrón que el
#    monitor) y main.go lo conecta; ProcesarInstantanea avisa
#    cada alerta además de registrarla como hecho.
# 3) Unidades systemd .timer en deploy/ para el recolector de la
#    Legion: corta cada 5 días y larga mensual, persistentes.
#    Escriben en /Igor/instantaneas, lo que el brazo lee.
# 4) PlanRevisionCasa crece: paso de instantáneas pendientes
#    (remoto.instantaneas) y un paso SMART por disco local
#    descubierto (discos.smart con su disco nombrado). El SMART
#    de la Legion viaja dentro de sus instantáneas.
#
# Uso: python3 parche_r6.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "internal/core/igor.go": [
        (
            """\tCfg     *Config
\tLog     *Bitacora
\tMemoria *memory.Almacen""",
            """\tCfg     *Config
\tLog     *Bitacora
\tMemoria *memory.Almacen
\t// URLJellyfin es la dirección del Jellyfin de la casa para
\t// el pulso de salud (R-6).
\tURLJellyfin string""",
        ),
        (
            """\tif i.ClienteQwen != nil {
\t\textremo, despierto := i.ClienteQwen.Salud(ctx)
\t\tif despierto {
\t\t\ts.Cerebro = extremo
\t\t}
\t}
\treturn s
}""",
            """\tif i.ClienteQwen != nil {
\t\textremo, despierto := i.ClienteQwen.Salud(ctx)
\t\tif despierto {
\t\t\ts.Cerebro = extremo
\t\t}
\t}
\t// Los servicios que el monitor vigila (R-6): Jellyfin por su
\t// HTTP y los de la Legion por el brazo — Docker, Samba y el
\t// contenedor de poste. Sin brazo, solo va Jellyfin.
\ts.Servicios = append(s.Servicios, monitor.ChequeoJellyfin(ctx, i.URLJellyfin))
\tif i.Brazo != nil {
\t\ts.Servicios = append(s.Servicios, i.Brazo.ServiciosRemotos(ctx)...)
\t}
\treturn s
}""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """\t\tCerebro: cerebro, ClienteQwen: cliente, Arrendamiento: arrend,
\t\tRegistro: registro, Brazo: brazo, Puerta: puerta, Aprobaciones: aprobaciones,""",
            """\t\tCerebro: cerebro, ClienteQwen: cliente, Arrendamiento: arrend,
\t\tURLJellyfin: urlJellyfin,
\t\tRegistro:    registro, Brazo: brazo, Puerta: puerta, Aprobaciones: aprobaciones,""",
        ),
    ],
    "internal/core/coordinator.go": [
        (
            """\t// El arrendamiento del cerebro (R-5): qué extremo de Qwen es
\t// el cerebro con autoridad y con qué época escribe.
\tarrend *Arrendamiento
\tepoca  uint64
}""",
            """\t// El arrendamiento del cerebro (R-5): qué extremo de Qwen es
\t// el cerebro con autoridad y con qué época escribe.
\tarrend *Arrendamiento
\tepoca  uint64

\t// avisador es el difusor del flujo 2 (R-6): por él salen las
\t// alertas de las instantáneas, como las del monitor.
\tavisador monitor.Avisador
}""",
        ),
        (
            """// ttlArrendamiento es la ventana del arrendamiento del cerebro:""",
            """// FijarAvisador conecta el difusor (el flujo 2): las alertas
// de las instantáneas salen por él, igual que las del monitor
// (R-6).
func (c *Coordinador) FijarAvisador(a monitor.Avisador) { c.avisador = a }

// ttlArrendamiento es la ventana del arrendamiento del cerebro:""",
        ),
        (
            """\tfor _, a := range alertas {
\t\t_ = c.memoria.Aprender(ctx, "alertas", a.Titulo+": "+a.Detalle, "umbrales")
\t}""",
            """\tfor _, a := range alertas {
\t\t_ = c.memoria.Aprender(ctx, "alertas", a.Titulo+": "+a.Detalle, "umbrales")
\t}
\t// Las alertas salen también al difusor (R-6): el flujo 2 no
\t// espera a que pregunten; Igor llama.
\tif c.avisador != nil {
\t\tfor _, a := range alertas {
\t\t\tc.avisador.Avisar(a)
\t\t}
\t}""",
        ),
    ],
    "cmd/igor/main.go": [
        (
            """\t// El monitor avisa por el difusor: el flujo 2 queda conectado.
\tdifusor := communication.NuevoDifusor()
\tig.Monitor.FijarAvisador(difusor)""",
            """\t// El monitor y el coordinador avisan por el difusor: el
\t// flujo 2 queda conectado (R-6).
\tdifusor := communication.NuevoDifusor()
\tig.Monitor.FijarAvisador(difusor)
\tig.Coordinador.FijarAvisador(difusor)""",
        ),
    ],
    "internal/planner/planner.go": [
        (
            """\t"igor/internal/brain"
\t"igor/internal/tools"
)""",
            """\t"igor/internal/brain"
\t"igor/internal/tools"
\t"igor/internal/tools/storage"
)""",
        ),
        (
            """// PlanRevisionCasa es el plan cerrado de vigilar la casa: leer la
// última instantánea y tomar los sentidos locales. Lo cerrado va
// a regla, no al modelo.
func PlanRevisionCasa() TareaPlan {
\treturn TareaPlan{
\t\tTitulo:   "Revisión de la casa",
\t\tObjetivo: "Observar el estado de la casa con los sentidos de solo lectura",
\t\tPasos: []Paso{
\t\t\t{Herramienta: "discos.lista", Descripcion: "Volúmenes y su espacio"},
\t\t\t{Herramienta: "sistema.cpu", Descripcion: "Uso de CPU"},
\t\t\t{Herramienta: "sistema.ram", Descripcion: "Uso de RAM"},
\t\t\t{Herramienta: "sistema.uptime", Descripcion: "Tiempo encendida y carga"},
\t\t\t{Herramienta: "servicios.docker", Descripcion: "Contenedores"},
\t\t},
\t}
}""",
            """// PlanRevisionCasa es el plan cerrado de vigilar la casa: tomar
// los sentidos locales, el SMART de los discos de esta máquina y
// las instantáneas que la Legion dejó por procesar. Lo cerrado
// va a regla, no al modelo.
func PlanRevisionCasa() TareaPlan {
\tpasos := []Paso{
\t\t{Herramienta: "discos.lista", Descripcion: "Volúmenes y su espacio"},
\t\t{Herramienta: "sistema.cpu", Descripcion: "Uso de CPU"},
\t\t{Herramienta: "sistema.ram", Descripcion: "Uso de RAM"},
\t\t{Herramienta: "sistema.uptime", Descripcion: "Tiempo encendida y carga"},
\t\t{Herramienta: "servicios.docker", Descripcion: "Contenedores"},
\t\t{Herramienta: "remoto.instantaneas", Descripcion: "Instantáneas de la Legion por procesar"},
\t}
\t// El SMART de los discos de esta máquina (R-6): un paso por
\t// disco descubierto, cada uno con su disco nombrado. El de
\t// la Legion viaja dentro de sus instantáneas y lo evalúa el
\t// coordinador al procesarlas.
\tfor _, disco := range storage.DiscosDelSistema() {
\t\tpasos = append(pasos, Paso{
\t\t\tHerramienta: "discos.smart",
\t\t\tArgumentos:  tools.Argumentos{"disco": disco},
\t\t\tDescripcion: "Salud SMART de " + disco,
\t\t})
\t}
\treturn TareaPlan{
\t\tTitulo:   "Revisión de la casa",
\t\tObjetivo: "Observar el estado de la casa con los sentidos de solo lectura",
\t\tPasos:    pasos,
\t}
}""",
        ),
    ],
}

NUEVOS = {
    "internal/tools/remote/servicios.go": '''// El pulso de los servicios de la Legion por el brazo.
package remote

import (
	"context"
	"strings"

	"igor/internal/contrato"
)

// ServiciosRemotos toma el pulso de los servicios de la máquina
// destino: Docker y Samba como unidades de systemd y poste como
// contenedor. Es lectura pura por SSH; si el brazo no llega, los
// tres se declaran desconocidos con el motivo — el hueco se
// registra, nunca se disfraza (R-6).
func (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {
	salida, err := b.EjecutarSSH(ctx, "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format '{{.Names}}|{{.State}}'")
	if err != nil && strings.TrimSpace(salida) == "" {
		detalle := "sin pulso por SSH: " + err.Error()
		return []contrato.Servicio{
			{Nombre: "docker", Estado: "desconocido", Detalle: detalle},
			{Nombre: "samba", Estado: "desconocido", Detalle: detalle},
			{Nombre: "poste", Estado: "desconocido", Detalle: detalle},
		}
	}
	return interpretarServicios(salida)
}

// interpretarServicios lee la salida del pulso: las dos primeras
// líneas son las unidades (docker, samba) y detrás vienen los
// contenedores como nombre|estado.
func interpretarServicios(salida string) []contrato.Servicio {
	var lineas []string
	for _, l := range strings.Split(salida, "\\n") {
		if l = strings.TrimSpace(l); l != "" {
			lineas = append(lineas, l)
		}
	}
	estadoUnidad := func(i int) (string, string) {
		if i >= len(lineas) {
			return "desconocido", ""
		}
		switch lineas[i] {
		case "active":
			return "activo", ""
		case "inactive", "failed":
			return "caido", "la unidad no está activa"
		default:
			return "desconocido", "systemd dice " + lineas[i]
		}
	}
	docker, detDocker := estadoUnidad(0)
	samba, detSamba := estadoUnidad(1)
	poste := contrato.Servicio{Nombre: "poste", Estado: "desconocido", Detalle: "sin contenedor poste"}
	for _, l := range lineas {
		nombre, estado, ok := strings.Cut(l, "|")
		if !ok || nombre != "poste" {
			continue
		}
		switch estado {
		case "running":
			poste.Estado, poste.Detalle = "activo", ""
		case "exited", "dead", "paused":
			poste.Estado, poste.Detalle = "caido", "el contenedor está "+estado
		default:
			poste.Detalle = "el contenedor está " + estado
		}
	}
	return []contrato.Servicio{
		{Nombre: "docker", Estado: docker, Detalle: detDocker},
		{Nombre: "samba", Estado: samba, Detalle: detSamba},
		poste,
	}
}
''',
    "internal/tools/remote/servicios_test.go": '''package remote

import "testing"

// R-6: el pulso de servicios de la Legion se interpreta desde la
// salida cruda: unidades systemd en las dos primeras líneas y
// los contenedores detrás.
func TestInterpretarServicios(t *testing.T) {
	sanos := interpretarServicios("active\\nactive\\njellyfin|running\\nposte|running\\nllama|running\\n")
	if sanos[0].Estado != "activo" || sanos[1].Estado != "activo" || sanos[2].Estado != "activo" {
		t.Fatalf("todo activo: %+v", sanos)
	}
	caidos := interpretarServicios("active\\ninactive\\nposte|exited\\n")
	if caidos[1].Estado != "caido" || caidos[2].Estado != "caido" {
		t.Fatalf("samba y poste caídos: %+v", caidos)
	}
	sinPoste := interpretarServicios("active\\nactive\\n")
	if sinPoste[2].Estado != "desconocido" {
		t.Fatalf("sin contenedor poste: desconocido: %+v", sinPoste[2])
	}
}
''',
    "internal/planner/plans_test.go": '''package planner

import "testing"

// R-6: la revisión de la casa incluye las instantáneas de la
// Legion y un paso SMART por disco descubierto, cada uno con su
// disco nombrado.
func TestPlanRevisionCasaCrece(t *testing.T) {
	plan := PlanRevisionCasa()
	var instantaneas bool
	for _, p := range plan.Pasos {
		if p.Herramienta == "remoto.instantaneas" {
			instantaneas = true
		}
		if p.Herramienta == "discos.smart" && p.Argumentos.Texto("disco") == "" {
			t.Fatal("todo paso SMART nombra su disco")
		}
	}
	if !instantaneas {
		t.Fatal("la revisión debe mirar las instantáneas de la Legion")
	}
}
''',
    "deploy/igor-recolector-corta.service": '''# Recolector de Igor en la Legion: corrida corta.
# Instalar junto a su temporizador:
#   sudo cp deploy/igor-recolector-corta.service deploy/igor-recolector-corta.timer /etc/systemd/system/
#   sudo systemctl enable --now igor-recolector-corta.timer
[Unit]
Description=Igor — recolector de la Legion, corrida corta
After=network-online.target docker.service
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/recolector -salida /Igor/instantaneas
''',
    "deploy/igor-recolector-corta.timer": '''# Cada 5 días, y recupera lo perdido si la Legion estaba apagada.
[Unit]
Description=Recolector de Igor: corrida corta cada 5 días

[Timer]
OnBootSec=15min
OnUnitActiveSec=5d
Persistent=true
Unit=igor-recolector-corta.service

[Install]
WantedBy=timers.target
''',
    "deploy/igor-recolector-larga.service": '''# Recolector de Igor en la Legion: corrida larga (diario de 30 días).
# Instalar junto a su temporizador:
#   sudo cp deploy/igor-recolector-larga.service deploy/igor-recolector-larga.timer /etc/systemd/system/
#   sudo systemctl enable --now igor-recolector-larga.timer
[Unit]
Description=Igor — recolector de la Legion, corrida larga
After=network-online.target docker.service
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/recolector -salida /Igor/instantaneas -larga
''',
    "deploy/igor-recolector-larga.timer": '''# Una vez al mes, y recupera lo perdido si la Legion estaba apagada.
[Unit]
Description=Recolector de Igor: corrida larga mensual

[Timer]
OnBootSec=30min
OnUnitActiveSec=30d
Persistent=true
Unit=igor-recolector-larga.service

[Install]
WantedBy=timers.target
''',
}


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    fallos = 0
    for ruta_rel, pares in PARES.items():
        ruta = raiz / ruta_rel
        texto = ruta.read_text(encoding="utf-8")
        tocado = False
        for i, (viejo, nuevo) in enumerate(pares, 1):
            n = texto.count(viejo)
            if n != 1:
                print(f"FALLO {ruta_rel} par {i}: {n} ocurrencias (se exige 1)")
                fallos += 1
                continue
            texto = texto.replace(viejo, nuevo)
            tocado = True
            print(f"ok    {ruta_rel} par {i}")
        if tocado and fallos == 0:
            ruta.write_text(texto, encoding="utf-8")
    for ruta_rel, contenido in NUEVOS.items():
        ruta = raiz / ruta_rel
        if ruta.exists():
            if ruta.read_text(encoding="utf-8") == contenido:
                print(f"ok    {ruta_rel} (nuevo, ya estaba idéntico)")
            else:
                print(f"FALLO {ruta_rel}: ya existe con otro contenido")
                fallos += 1
        else:
            ruta.write_text(contenido, encoding="utf-8")
            print(f"ok    {ruta_rel} (nuevo, creado)")
    if fallos:
        print(f"\n{fallos} pares sin aplicar: revisar antes de seguir.")
        return 1
    print("\nR-6 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
