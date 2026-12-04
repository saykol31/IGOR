#!/usr/bin/env python3
"""Corte por servicio 4: poste con veredicto cruzado
(contenedor x su salud interna x su saludo SMTP). Requiere
aplicados antes los de OMV, Samba y Docker. En la raiz del
clon IGOR."""
import pathlib, sys

RAIZ = pathlib.Path(__file__).resolve().parent

PARES = [
    ('internal/tools/remote/servicios.go',
     '// destino: la propia máquina (omv) por su /proc, Docker como\n// unidad cruzada con su motor (docker info), Samba como unidad\n// cruzada con los compartidos que su configuración sirve\n// (testparm) y poste y jellyfin como contenedores. Es lectura\n// pura por SSH; si el brazo no llega, todos se declaran\n// desconocidos con el motivo — el hueco se registra, nunca se\n// disfraza (R-6).\nfunc (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {\n\tsalida, err := b.EjecutarSSH(ctx, "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format \'{{.Names}}|{{.State}}\'; echo \\"HOST|$(cut -d\' \' -f1 /proc/uptime)|$(cut -d\' \' -f1 /proc/loadavg)\\"; testparm -s 2>/dev/null | sed -n \'s/^\\\\[\\\\(.*\\\\)\\\\]$/SHARE|\\\\1/p\'; docker info --format \'ENGINE|{{.ServerVersion}}|{{.Containers}}|{{.ContainersRunning}}|{{.ContainersStopped}}\' 2>/dev/null")\n\tif err != nil && strings.TrimSpace(salida) == "" {\n\t\tdetalle := "sin pulso por SSH: " + err.Error()\n\t\treturn []contrato.Servicio{\n',
     '// destino: la propia máquina (omv) por su /proc, Docker como\n// unidad cruzada con su motor (docker info), Samba como unidad\n// cruzada con los compartidos que su configuración sirve\n// (testparm), poste como contenedor cruzado con su salud\n// interna y su saludo SMTP y jellyfin como contenedor con su\n// sonda. Es lectura pura por SSH; si el brazo no llega, todos\n// se declaran desconocidos con el motivo — el hueco se\n// registra, nunca se disfraza (R-6).\nfunc (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {\n\tsalida, err := b.EjecutarSSH(ctx, "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format \'{{.Names}}|{{.State}}\'; echo \\"HOST|$(cut -d\' \' -f1 /proc/uptime)|$(cut -d\' \' -f1 /proc/loadavg)\\"; testparm -s 2>/dev/null | sed -n \'s/^\\\\[\\\\(.*\\\\)\\\\]$/SHARE|\\\\1/p\'; docker info --format \'ENGINE|{{.ServerVersion}}|{{.Containers}}|{{.ContainersRunning}}|{{.ContainersStopped}}\' 2>/dev/null; docker inspect --format \'HEALTH|{{if .State.Health}}{{.State.Health.Status}}{{end}}\' poste 2>/dev/null; timeout 3 bash -c \'exec 3<>/dev/tcp/127.0.0.1/25; IFS= read -r l <&3; echo \\"MAIL|$l\\"\' 2>/dev/null")\n\tif err != nil && strings.TrimSpace(salida) == "" {\n\t\tdetalle := "sin pulso por SSH: " + err.Error()\n\t\treturn []contrato.Servicio{\n'),
    ('internal/tools/remote/servicios.go',
     '// interpretarServicios lee la salida del pulso: las dos primeras\n// líneas son las unidades (docker, samba), detrás vienen los\n// contenedores como nombre|estado, la línea HOST del servidor,\n// las líneas SHARE| de los compartidos de Samba y la línea\n// ENGINE| del motor Docker.\nfunc interpretarServicios(salida string) []contrato.Servicio {\n\tvar lineas []string\n\tfor _, l := range strings.Split(salida, "\\n") {\n',
     '// interpretarServicios lee la salida del pulso: las dos primeras\n// líneas son las unidades (docker, samba), detrás vienen los\n// contenedores como nombre|estado, la línea HOST del servidor,\n// las líneas SHARE| de los compartidos de Samba, la línea\n// ENGINE| del motor Docker y las líneas HEALTH| y MAIL| de\n// poste.\nfunc interpretarServicios(salida string) []contrato.Servicio {\n\tvar lineas []string\n\tfor _, l := range strings.Split(salida, "\\n") {\n'),
    ('internal/tools/remote/servicios.go',
     '\tservicios := []contrato.Servicio{\n\t\tcomponerDocker(docker, detDocker, lineas),\n\t\tcomponerSamba(samba, detSamba, lineas),\n\t\testadoContenedor(lineas, "poste"),\n\t\testadoContenedor(lineas, "jellyfin"),\n\t}\n\tif omv, ok := estadoServidor(lineas); ok {\n',
     '\tservicios := []contrato.Servicio{\n\t\tcomponerDocker(docker, detDocker, lineas),\n\t\tcomponerSamba(samba, detSamba, lineas),\n\t\tcomponerPoste(estadoContenedor(lineas, "poste"), lineas),\n\t\testadoContenedor(lineas, "jellyfin"),\n\t}\n\tif omv, ok := estadoServidor(lineas); ok {\n'),
    ('internal/tools/remote/servicios.go',
     '\t}\n\treturn "", 0, 0, 0, false\n}\n',
     '\t}\n\treturn "", 0, 0, 0, false\n}\n\n// componerPoste cruza el contenedor con la salud que poste se\n// da a sí mismo — su chequeo interno mira sus demonios (SMTP,\n// Dovecot, Rspamd, Redis…) — y con su saludo SMTP en el puerto\n// 25, donde el servidor de correo se presenta por su nombre.\n// Si su chequeo dice no sano, el caído lo dice él mismo; si el\n// contenedor corre pero ni su salud ni su SMTP contestan, es\n// desconocido: correr no es servir.\nfunc componerPoste(contenedor contrato.Servicio, lineas []string) contrato.Servicio {\n\tif contenedor.Estado != "activo" {\n\t\treturn contenedor\n\t}\n\ts := contenedor\n\tbanner := lineaBanner(lineas)\n\tswitch lineaSalud(lineas) {\n\tcase "unhealthy":\n\t\ts.Estado, s.Detalle = "caido", "su chequeo interno dice: no sano"\n\t\treturn s\n\tcase "starting":\n\t\ts.Estado, s.Detalle = "desconocido", "su chequeo interno aún está arrancando"\n\t\treturn s\n\tcase "healthy":\n\t\ts.Detalle = "sano por dentro"\n\t\tif banner != "" {\n\t\t\ts.Detalle += " · SMTP: " + banner\n\t\t}\n\t\treturn s\n\t}\n\tif banner != "" {\n\t\ts.Detalle = "SMTP: " + banner\n\t\treturn s\n\t}\n\ts.Estado, s.Detalle = "desconocido", "el contenedor corre pero ni su salud ni su SMTP contestaron"\n\treturn s\n}\n\n// lineaSalud lee la línea HEALTH|estado que el pulso trae del\n// chequeo interno de poste; sin línea, cadena vacía.\nfunc lineaSalud(lineas []string) string {\n\tfor _, l := range lineas {\n\t\tif resto, ok := strings.CutPrefix(l, "HEALTH|"); ok {\n\t\t\treturn resto\n\t\t}\n\t}\n\treturn ""\n}\n\n// lineaBanner lee la línea MAIL|saludo del pulso: solo vale el\n// saludo 220, con el que el SMTP se presenta.\nfunc lineaBanner(lineas []string) string {\n\tfor _, l := range lineas {\n\t\tif resto, ok := strings.CutPrefix(l, "MAIL|"); ok && strings.HasPrefix(resto, "220") {\n\t\t\treturn resto\n\t\t}\n\t}\n\treturn ""\n}\n'),
    ('internal/tools/remote/servicios_test.go',
     '// salida cruda: unidades systemd en las dos primeras líneas y\n// los contenedores detrás.\nfunc TestInterpretarServicios(t *testing.T) {\n\tsanos := interpretarServicios("active\\nactive\\njellyfin|running\\nposte|running\\nllama|running\\nSHARE|global\\nSHARE|G-DRIVE\\nENGINE|29.10.1|10|10|0\\n")\n\tif sanos[0].Estado != "activo" || sanos[1].Estado != "activo" || sanos[2].Estado != "activo" {\n\t\tt.Fatalf("todo activo: %+v", sanos)\n\t}\n',
     '// salida cruda: unidades systemd en las dos primeras líneas y\n// los contenedores detrás.\nfunc TestInterpretarServicios(t *testing.T) {\n\tsanos := interpretarServicios("active\\nactive\\njellyfin|running\\nposte|running\\nllama|running\\nSHARE|global\\nSHARE|G-DRIVE\\nENGINE|29.10.1|10|10|0\\nHEALTH|healthy\\nMAIL|220 mail.penabarro.com ESMTP Haraka ready\\n")\n\tif sanos[0].Estado != "activo" || sanos[1].Estado != "activo" || sanos[2].Estado != "activo" {\n\t\tt.Fatalf("todo activo: %+v", sanos)\n\t}\n'),
]

NUEVOS = [
    ('internal/tools/remote/poste_test.go', 'package remote\n\nimport (\n\t"testing"\n\n\t"igor/internal/contrato"\n)\n\n// Corte por servicio 4 — poste: el veredicto cruza el contenedor\n// con su chequeo interno de salud y con su saludo SMTP. Correr\n// no es servir.\nfunc TestComponerPoste(t *testing.T) {\n\tcorre := contrato.Servicio{Nombre: "poste", Estado: "activo"}\n\tsano := []string{"HEALTH|healthy", "MAIL|220 mail.penabarro.com ESMTP Haraka ready"}\n\ts := componerPoste(corre, sano)\n\tif s.Estado != "activo" || s.Detalle != "sano por dentro · SMTP: 220 mail.penabarro.com ESMTP Haraka ready" {\n\t\tt.Fatalf("sano y contestando: %+v", s)\n\t}\n\ts = componerPoste(corre, []string{"HEALTH|unhealthy"})\n\tif s.Estado != "caido" {\n\t\tt.Fatalf("su chequeo dice no sano: caído por su propia boca: %+v", s)\n\t}\n\ts = componerPoste(corre, []string{"HEALTH|starting"})\n\tif s.Estado != "desconocido" {\n\t\tt.Fatalf("arrancando su chequeo: desconocido: %+v", s)\n\t}\n\ts = componerPoste(corre, []string{"MAIL|220 mail.penabarro.com ESMTP Haraka ready"})\n\tif s.Estado != "activo" || s.Detalle != "SMTP: 220 mail.penabarro.com ESMTP Haraka ready" {\n\t\tt.Fatalf("sin chequeo, manda el saludo: %+v", s)\n\t}\n\ts = componerPoste(corre, []string{"poste|running"})\n\tif s.Estado != "desconocido" {\n\t\tt.Fatalf("corre y nadie contesta: desconocido: %+v", s)\n\t}\n\tcaido := contrato.Servicio{Nombre: "poste", Estado: "caido", Detalle: "el contenedor está exited"}\n\ts = componerPoste(caido, sano)\n\tif s.Estado != "caido" || s.Detalle != "el contenedor está exited" {\n\t\tt.Fatalf("el contenedor caído manda: %+v", s)\n\t}\n}\n\nfunc TestInterpretarServiciosPosteCruzado(t *testing.T) {\n\tsalida := "active\\nactive\\nposte|running\\njellyfin|running\\nHEALTH|healthy\\nMAIL|220 mail.penabarro.com ESMTP Haraka ready\\n"\n\tlista := interpretarServicios(salida)\n\tif lista[2].Nombre != "poste" || lista[2].Estado != "activo" || lista[2].Detalle != "sano por dentro · SMTP: 220 mail.penabarro.com ESMTP Haraka ready" {\n\t\tt.Fatalf("poste cruzado en el pulso: %+v", lista[2])\n\t}\n}\n'),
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
