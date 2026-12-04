#!/usr/bin/env python3
"""Corte por servicio 3: Docker con veredicto cruzado
(unidad dockerd x motor docker info). Requiere aplicados
antes los parches de OMV y Samba. Aplicar en la raiz del
clon IGOR."""
import pathlib, sys

RAIZ = pathlib.Path(__file__).resolve().parent

PARES = [
    ('internal/tools/remote/servicios.go',
     '\n// ServiciosRemotos toma el pulso de los servicios de la máquina\n// destino: la propia máquina (omv) por su /proc, Docker como\n// unidad de systemd, Samba como unidad cruzada con los\n// compartidos que su configuración sirve (testparm) y poste y\n// jellyfin como contenedores. Es lectura pura por SSH; si el\n// brazo no llega, todos se declaran desconocidos con el motivo\n// — el hueco se registra, nunca se disfraza (R-6).\nfunc (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {\n\tsalida, err := b.EjecutarSSH(ctx, "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format \'{{.Names}}|{{.State}}\'; echo \\"HOST|$(cut -d\' \' -f1 /proc/uptime)|$(cut -d\' \' -f1 /proc/loadavg)\\"; testparm -s 2>/dev/null | sed -n \'s/^\\\\[\\\\(.*\\\\)\\\\]$/SHARE|\\\\1/p\'")\n\tif err != nil && strings.TrimSpace(salida) == "" {\n\t\tdetalle := "sin pulso por SSH: " + err.Error()\n\t\treturn []contrato.Servicio{\n',
     '\n// ServiciosRemotos toma el pulso de los servicios de la máquina\n// destino: la propia máquina (omv) por su /proc, Docker como\n// unidad cruzada con su motor (docker info), Samba como unidad\n// cruzada con los compartidos que su configuración sirve\n// (testparm) y poste y jellyfin como contenedores. Es lectura\n// pura por SSH; si el brazo no llega, todos se declaran\n// desconocidos con el motivo — el hueco se registra, nunca se\n// disfraza (R-6).\nfunc (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {\n\tsalida, err := b.EjecutarSSH(ctx, "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format \'{{.Names}}|{{.State}}\'; echo \\"HOST|$(cut -d\' \' -f1 /proc/uptime)|$(cut -d\' \' -f1 /proc/loadavg)\\"; testparm -s 2>/dev/null | sed -n \'s/^\\\\[\\\\(.*\\\\)\\\\]$/SHARE|\\\\1/p\'; docker info --format \'ENGINE|{{.ServerVersion}}|{{.Containers}}|{{.ContainersRunning}}|{{.ContainersStopped}}\' 2>/dev/null")\n\tif err != nil && strings.TrimSpace(salida) == "" {\n\t\tdetalle := "sin pulso por SSH: " + err.Error()\n\t\treturn []contrato.Servicio{\n'),
    ('internal/tools/remote/servicios.go',
     '\n// interpretarServicios lee la salida del pulso: las dos primeras\n// líneas son las unidades (docker, samba), detrás vienen los\n// contenedores como nombre|estado, la línea HOST del servidor y\n// las líneas SHARE| de los compartidos de Samba.\nfunc interpretarServicios(salida string) []contrato.Servicio {\n\tvar lineas []string\n\tfor _, l := range strings.Split(salida, "\\n") {\n',
     '\n// interpretarServicios lee la salida del pulso: las dos primeras\n// líneas son las unidades (docker, samba), detrás vienen los\n// contenedores como nombre|estado, la línea HOST del servidor,\n// las líneas SHARE| de los compartidos de Samba y la línea\n// ENGINE| del motor Docker.\nfunc interpretarServicios(salida string) []contrato.Servicio {\n\tvar lineas []string\n\tfor _, l := range strings.Split(salida, "\\n") {\n'),
    ('internal/tools/remote/servicios.go',
     '\tdocker, detDocker := estadoUnidad(0)\n\tsamba, detSamba := estadoUnidad(1)\n\tservicios := []contrato.Servicio{\n\t\t{Nombre: "docker", Estado: docker, Detalle: detDocker},\n\t\tcomponerSamba(samba, detSamba, lineas),\n\t\testadoContenedor(lineas, "poste"),\n\t\testadoContenedor(lineas, "jellyfin"),\n',
     '\tdocker, detDocker := estadoUnidad(0)\n\tsamba, detSamba := estadoUnidad(1)\n\tservicios := []contrato.Servicio{\n\t\tcomponerDocker(docker, detDocker, lineas),\n\t\tcomponerSamba(samba, detSamba, lineas),\n\t\testadoContenedor(lineas, "poste"),\n\t\testadoContenedor(lineas, "jellyfin"),\n'),
    ('internal/tools/remote/servicios.go',
     '\t}\n\treturn nombres, contesto\n}\n',
     '\t}\n\treturn nombres, contesto\n}\n\n// componerDocker cruza la unidad dockerd con el motor mismo\n// (la línea ENGINE| del pulso, salida de docker info): que la\n// unidad corra no basta — el servicio es que el motor conteste\n// y lleve la cuenta de su flota. Unidad caída es caído; unidad\n// activa sin respuesta del motor es desconocido. Un contenedor\n// parado no tumba al motor: es el problema de su propio\n// servicio, y aquí solo se cuenta.\nfunc componerDocker(estadoUnidad, detUnidad string, lineas []string) contrato.Servicio {\n\ts := contrato.Servicio{Nombre: "docker", Estado: estadoUnidad, Detalle: detUnidad}\n\tif estadoUnidad != "activo" {\n\t\treturn s\n\t}\n\tversion, total, corriendo, parados, ok := lineaMotor(lineas)\n\tif !ok {\n\t\ts.Estado, s.Detalle = "desconocido", "la unidad corre pero el motor no contestó"\n\t\treturn s\n\t}\n\ts.Detalle = fmt.Sprintf("motor %s · %d contenedores: %d corriendo", version, total, corriendo)\n\tif parados > 0 {\n\t\ts.Detalle += fmt.Sprintf(", %d parados", parados)\n\t}\n\treturn s\n}\n\n// lineaMotor lee la línea ENGINE|versión|total|corriendo|\n// parados que el pulso trae de docker info.\nfunc lineaMotor(lineas []string) (version string, total, corriendo, parados int, ok bool) {\n\tfor _, l := range lineas {\n\t\tresto, es := strings.CutPrefix(l, "ENGINE|")\n\t\tif !es {\n\t\t\tcontinue\n\t\t}\n\t\tpartes := strings.Split(resto, "|")\n\t\tif len(partes) != 4 {\n\t\t\treturn "", 0, 0, 0, false\n\t\t}\n\t\tvar err error\n\t\tif total, err = strconv.Atoi(partes[1]); err != nil {\n\t\t\treturn "", 0, 0, 0, false\n\t\t}\n\t\tif corriendo, err = strconv.Atoi(partes[2]); err != nil {\n\t\t\treturn "", 0, 0, 0, false\n\t\t}\n\t\tif parados, err = strconv.Atoi(partes[3]); err != nil {\n\t\t\treturn "", 0, 0, 0, false\n\t\t}\n\t\treturn partes[0], total, corriendo, parados, true\n\t}\n\treturn "", 0, 0, 0, false\n}\n'),
    ('internal/tools/remote/servicios_test.go',
     '// salida cruda: unidades systemd en las dos primeras líneas y\n// los contenedores detrás.\nfunc TestInterpretarServicios(t *testing.T) {\n\tsanos := interpretarServicios("active\\nactive\\njellyfin|running\\nposte|running\\nllama|running\\nSHARE|global\\nSHARE|G-DRIVE\\n")\n\tif sanos[0].Estado != "activo" || sanos[1].Estado != "activo" || sanos[2].Estado != "activo" {\n\t\tt.Fatalf("todo activo: %+v", sanos)\n\t}\n',
     '// salida cruda: unidades systemd en las dos primeras líneas y\n// los contenedores detrás.\nfunc TestInterpretarServicios(t *testing.T) {\n\tsanos := interpretarServicios("active\\nactive\\njellyfin|running\\nposte|running\\nllama|running\\nSHARE|global\\nSHARE|G-DRIVE\\nENGINE|29.10.1|10|10|0\\n")\n\tif sanos[0].Estado != "activo" || sanos[1].Estado != "activo" || sanos[2].Estado != "activo" {\n\t\tt.Fatalf("todo activo: %+v", sanos)\n\t}\n'),
]

NUEVOS = [
    ('internal/tools/remote/docker_test.go', 'package remote\n\nimport "testing"\n\n// Corte por servicio 3 — Docker: el veredicto cruza la unidad\n// dockerd con el motor mismo (docker info). La unidad corriendo\n// no basta: el servicio es que el motor conteste.\nfunc TestComponerDocker(t *testing.T) {\n\tconMotor := []string{"active", "ENGINE|29.10.1|10|10|0"}\n\ts := componerDocker("activo", "", conMotor)\n\tif s.Estado != "activo" || s.Detalle != "motor 29.10.1 · 10 contenedores: 10 corriendo" {\n\t\tt.Fatalf("motor contestando: %+v", s)\n\t}\n\tconParados := []string{"active", "ENGINE|29.10.1|10|9|1"}\n\ts = componerDocker("activo", "", conParados)\n\tif s.Estado != "activo" || s.Detalle != "motor 29.10.1 · 10 contenedores: 9 corriendo, 1 parados" {\n\t\tt.Fatalf("un parado se cuenta, no tumba al motor: %+v", s)\n\t}\n\ts = componerDocker("activo", "", []string{"active", "active"})\n\tif s.Estado != "desconocido" {\n\t\tt.Fatalf("sin respuesta del motor: desconocido: %+v", s)\n\t}\n\ts = componerDocker("caido", "la unidad no está activa", conMotor)\n\tif s.Estado != "caido" || s.Detalle != "la unidad no está activa" {\n\t\tt.Fatalf("la unidad manda cuando está caída: %+v", s)\n\t}\n}\n\nfunc TestInterpretarServiciosDockerCruzado(t *testing.T) {\n\tsalida := "active\\nactive\\nposte|running\\njellyfin|running\\nENGINE|29.10.1|10|10|0\\n"\n\tlista := interpretarServicios(salida)\n\tif lista[0].Nombre != "docker" || lista[0].Estado != "activo" || lista[0].Detalle != "motor 29.10.1 · 10 contenedores: 10 corriendo" {\n\t\tt.Fatalf("docker cruzado en el pulso: %+v", lista[0])\n\t}\n}\n'),
]

fallos = 0
for ruta, viejo, nuevo in PARES:
    p = RAIZ / ruta
    datos = p.read_bytes()
    crlf = b"\r\n" in datos
    texto = datos.decode("utf-8")
    if crlf:
        texto = texto.replace("\r\n", "\n")
    n = texto.count(viejo)
    if n != 1:
        print(f"FALLO {ruta}: {n} ocurrencias del texto viejo")
        fallos += 1
        continue
    texto = texto.replace(viejo, nuevo)
    if crlf:
        texto = texto.replace("\n", "\r\n")
    p.write_bytes(texto.encode("utf-8"))
    print(f"OK  {ruta} (1 pares)")
for ruta, contenido in NUEVOS:
    p = RAIZ / ruta
    if p.exists():
        print(f"FALLO {ruta}: ya existe, no lo sobrescribo")
        fallos += 1
        continue
    p.write_bytes(contenido.encode("utf-8"))
    print(f"OK  {ruta} (nuevo)")
if fallos:
    print(f"Parche con {fallos} fallos: NO aplicado del todo.")
    sys.exit(1)
print("Parche aplicado sin errores.")
