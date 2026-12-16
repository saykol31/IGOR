package remote

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/contrato"
)

// Bajas familia 6 (2026-12-15): sondas y métricas remotas.
// Ausente o contradictorio = desconocido declarado, nunca
// un cero ni un activo inventados.

func TestF6VigiliaSoloSiExacto(t *testing.T) {
	for _, salida := range []string{"sin proceso\n", "no\n", "ruido si ruido\n", "si\nno\n", ""} {
		if InterpretarVigilia(salida) {
			t.Errorf("InterpretarVigilia(%q) = true, quiero false", salida)
		}
	}
	if !InterpretarVigilia("si\n") {
		t.Error("«si» exacto es corriendo")
	}
	b := &Brazo{ejecutarFn: func(context.Context, string) (string, error) {
		return "sin proceso\n", nil
	}}
	if _, err := b.RecolectorCorriendo(context.Background(), true); err == nil {
		t.Error("vigilia ilegible debió ser error (desconocido), no un sí/no inventado")
	}
	if err := comprobarArranque("123\nruido arrancado ruido\n", "x.log"); err == nil {
		t.Error("«arrancado» dentro de ruido no prueba arranque")
	}
	if err := comprobarArranque("123\narrancado\n", "x.log"); err != nil {
		t.Errorf("arranque exacto rechazado: %v", err)
	}
}

func huellaDePrueba(llave []byte) string {
	suma := sha256.Sum256(llave)
	return "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(suma[:]), "=")
}

func brazoHuella(t *testing.T, destino, contenido string) *Brazo {
	t.Helper()
	archivo := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(archivo, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return &Brazo{DestinoSSH: destino, HuellaSSH: huellaDePrueba([]byte("llave-publica-de-prueba")), ArchivoHosts: archivo}
}

func TestF6KnownHostsHashPuertoComodines(t *testing.T) {
	llave := base64.StdEncoding.EncodeToString([]byte("llave-publica-de-prueba"))
	salt := []byte("sal-de-prueba-1234")
	mac := hmac.New(sha1.New, salt)
	mac.Write([]byte("omv"))
	hash := "|1|" + base64.StdEncoding.EncodeToString(salt) + "|" +
		base64.StdEncoding.EncodeToString(mac.Sum(nil))
	casos := []struct {
		nombre, destino, linea string
		pasa                   bool
	}{
		{"hash", "igor@omv", hash + " ssh-ed25519 " + llave, true},
		{"comodin", "igor@omv.casa.example", "*.casa.example ssh-ed25519 " + llave, true},
		{"negacion", "igor@omv.casa.example", "!omv.casa.example,*.casa.example ssh-ed25519 " + llave, false},
		{"puerto22", "igor@omv", "[omv]:22 ssh-ed25519 " + llave, true},
		{"puerto2222", "igor@omv", "[omv]:2222 ssh-ed25519 " + llave, false},
		{"mayusculas", "igor@OMV", "omv ssh-ed25519 " + llave, true},
		{"revocada", "igor@omv", "@revoked omv ssh-ed25519 " + llave + "\nomv ssh-ed25519 " + llave, false},
	}
	for _, c := range casos {
		err := brazoHuella(t, c.destino, c.linea+"\n").verificarHuella()
		if c.pasa && err != nil {
			t.Errorf("%s: rechazado: %v", c.nombre, err)
		}
		if !c.pasa && err == nil {
			t.Errorf("%s: aceptado, quiero rechazo", c.nombre)
		}
	}
}

func TestF6SSHNoLeeConfigDelUsuario(t *testing.T) {
	dir := t.TempDir()
	registro := filepath.Join(dir, "args.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + registro + "\"\necho ok\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	llave := base64.StdEncoding.EncodeToString([]byte("llave-publica-de-prueba"))
	b := brazoHuella(t, "igor@omv", "omv ssh-ed25519 "+llave+"\n")
	if _, err := b.EjecutarSSH(context.Background(), "true"); err != nil {
		t.Fatal(err)
	}
	args, _ := os.ReadFile(registro)
	if !strings.Contains(string(args), "-F\nnone\n") {
		t.Fatalf("ssh debe salir con -F none (sin config del usuario ni del sistema):\n%s", args)
	}
}

func TestF6CorreoCuentasImposiblesYBuzonFantasma(t *testing.T) {
	for nombre, salida := range map[string]string{
		"fantasma":    "BUZON|*|0|0|0\n",
		"hoy>total":   "BUZON|ezekiel|2|5|0\n",
		"sinleer>tot": "BUZON|ezekiel|2|0|9\n",
		"negativo":    "BUZON|ezekiel|-1|0|0\n",
		"duplicado":   "BUZON|ezekiel|2|0|0\nBUZON|ezekiel|3|0|0\n",
		"roto":        "BUZON|ezekiel|x|1|1\n",
	} {
		b := &Brazo{ejecutarFn: func(context.Context, string) (string, error) { return salida, nil }}
		if _, err := b.ContarCorreo(context.Background()); err == nil {
			t.Errorf("%s: cuenta imposible aceptada (%q)", nombre, salida)
		}
	}
	if !strings.Contains(SondaCorreo, `[ -d "$d" ]`) {
		t.Error("la sonda debe saltar el glob que no casa, no inventar el buzón *")
	}
}

func TestF6RemitentesSoloCabecera(t *testing.T) {
	if strings.Contains(SondaRemitentes, `grep -i -h -m1 "^From:"`) {
		t.Error("grep ^From: por todo el archivo toma el remitente del cuerpo si falta la cabecera")
	}
	if !strings.Contains(SondaRemitentes, "nextfile") {
		t.Error("la sonda debe parar en la línea en blanco que cierra las cabeceras")
	}
	b := &Brazo{ejecutarFn: func(context.Context, string) (string, error) {
		return "REMITENTES_ERROR|sin buzones\n", nil
	}}
	if _, err := b.ContarRemitentes(context.Background()); err == nil {
		t.Error("sin buzones la cuenta es desconocida, no cero remitentes")
	}
}

func TestF6CorreoFormFeedEnCuerpoNoParte(t *testing.T) {
	salida := "uid: 7\nhdr.from: X <x@ejemplo.com>\nhdr.subject: Hola\n" +
		"date.received: 2026-12-15 10:00:00\nflags: \nbody: primera\n\f\nsegunda tras form-feed\n"
	bloques := interpretarFetch(salida)
	if len(bloques) != 1 || !strings.Contains(bloques[0]["body"], "segunda tras form-feed") {
		t.Fatalf("el \\f del cuerpo partió el bloque: %+v", bloques)
	}
	// Y el separador entre mensajes sin cuerpo sigue separando.
	dos := "uid: 1\nhdr.from: A <a@ejemplo.com>\n\f\nuid: 2\nhdr.from: B <b@ejemplo.com>\n"
	if bloques := interpretarFetch(dos); len(bloques) != 2 {
		t.Fatalf("separador entre bloques roto: %d bloques", len(bloques))
	}
}

func TestF6CabeceraCharset(t *testing.T) {
	// Ya sano: encoded-word ISO-8859-1 lo decodifica la stdlib.
	if got := decodificarCabecera("=?ISO-8859-1?Q?Jos=E9?="); got != "José" {
		t.Errorf("ISO-8859-1 encoded-word: %q", got)
	}
	if got := decodificarCabecera("=?windows-1252?Q?=93Hola=94?="); got != "“Hola”" {
		t.Errorf("windows-1252 encoded-word crudo: %q", got)
	}
	// Bytes latin-1 crudos (sin encoded-word): no deben salir
	// como UTF-8 inválido.
	if got := decodificarCabecera("Jos\xe9 <j@ejemplo.com>"); got != "José <j@ejemplo.com>" {
		t.Errorf("latin-1 crudo: %q", got)
	}
}

func TestF6ListarCorreoListaCortaDeclarada(t *testing.T) {
	b := &Brazo{ejecutarFn: func(_ context.Context, comando string) (string, error) {
		if strings.Contains(comando, "search") {
			return "1\n2\n3\n", nil
		}
		return "uid: 3\nhdr.from: B <b@ejemplo.com>\nhdr.subject: Hola\ndate.received: 2026-12-15 09:00:00\nflags: \n", nil
	}}
	if _, err := b.ListarCorreo(context.Background(), "ezekiel", 30); err == nil {
		t.Error("pidió 3 uids y volvió 1: la lista corta debe declararse, no servirse en silencio")
	}
}

func TestF6LeerCorreoMIMEBase64YCharset(t *testing.T) {
	cuerpo64 := base64.StdEncoding.EncodeToString([]byte("Hola Jos\xe9, esto es el cuerpo.\n"))
	salida := "uid: 7\nhdr.from: X <x@ejemplo.com>\nhdr.subject: Hola\n" +
		"date.received: 2026-12-15 10:00:00\nflags: \n" +
		"hdr.content-type: text/plain; charset=ISO-8859-1\n" +
		"hdr.content-transfer-encoding: base64\n" +
		"body: " + cuerpo64 + "\n"
	b := &Brazo{ejecutarFn: func(context.Context, string) (string, error) { return salida, nil }}
	leido, err := b.LeerCorreo(context.Background(), "ezekiel", 7)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(leido.Cuerpo, "Hola José") || strings.Contains(leido.Cuerpo, cuerpo64) {
		t.Fatalf("MIME crudo servido tal cual: %q", leido.Cuerpo)
	}
}

func TestF6LeerCorreoMultipartSinBase64Crudo(t *testing.T) {
	adjunto := base64.StdEncoding.EncodeToString([]byte("bytes-del-adjunto"))
	salida := "uid: 7\nhdr.from: X <x@ejemplo.com>\nhdr.subject: Hola\n" +
		"date.received: 2026-12-15 10:00:00\nflags: \n" +
		"hdr.content-type: multipart/mixed; boundary=\"LIMITE\"\n" +
		"body: --LIMITE\nContent-Type: text/plain; charset=utf-8\n\nTexto visible.\n" +
		"--LIMITE\nContent-Type: application/pdf; name=\"factura.pdf\"\n" +
		"Content-Transfer-Encoding: base64\n\n" + adjunto + "\n--LIMITE--\n"
	b := &Brazo{ejecutarFn: func(context.Context, string) (string, error) { return salida, nil }}
	leido, err := b.LeerCorreo(context.Background(), "ezekiel", 7)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(leido.Cuerpo, "Texto visible.") ||
		strings.Contains(leido.Cuerpo, adjunto) ||
		!strings.Contains(leido.Cuerpo, "factura.pdf") {
		t.Fatalf("multipart mal servido: %q", leido.Cuerpo)
	}
}

func TestF6ArchivadoDevuelveEstadoFresco(t *testing.T) {
	lecturasInbox := 0
	b := &Brazo{ejecutarFn: func(_ context.Context, comando string) (string, error) {
		switch {
		case strings.Contains(comando, "mailbox status"):
			return "INBOX uidvalidity=123\n", nil
		case strings.Contains(comando, "search mailbox Archive"):
			return "99\n", nil
		case strings.Contains(comando, "fetch") && strings.Contains(comando, "mailbox Archive"):
			return "uid: 99\nguid: guid-7\nhdr.from: Alguien <a@ejemplo.com>\nhdr.subject: Hola\ndate.received: 2026-12-15 10:00:00\nflags: \\Seen\n", nil
		case strings.Contains(comando, "fetch"):
			// Revisión previa: en INBOX sin leer. Verificación:
			// la segunda lectura de INBOX ya no lo trae; el
			// guion distingue por el orden con una marca en
			// el propio comando no, así que se usa estado.
			lecturasInbox++
			if lecturasInbox == 1 {
				return "uid: 7\nguid: guid-7\nhdr.from: Alguien <a@ejemplo.com>\nhdr.subject: Hola\ndate.received: 2026-12-15 10:00:00\nflags: \n", nil
			}
			return "", nil
		default:
			return "", nil
		}
	}}
	lista, err := b.ArchivarCorreo(context.Background(), "ezekiel", []int{7})
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 || lista[0].UID != 99 || !lista[0].Leido {
		t.Fatalf("archivado devolvió el estado viejo de INBOX: %+v", lista)
	}
}

func TestF6ServiciosDuplicadosContradictorios(t *testing.T) {
	base := "UNIDAD|docker|active\nUNIDAD|smbd|active\nSHARE|global\nSHARE|G-DRIVE\nENGINE|29.10.1|10|10|0\n"
	casos := []struct{ nombre, salida, servicio string }{
		{"contenedor", base + "poste|running\nposte|exited\nHEALTH|healthy\nMAIL|220 x\n", "poste"},
		{"unidad", "UNIDAD|docker|active\nUNIDAD|docker|failed\nENGINE|29.10.1|10|10|0\n", "docker"},
		{"salud poste", base + "poste|running\nHEALTH|healthy\nHEALTH|unhealthy\nMAIL|220 x\n", "poste"},
		{"apt", base + "APT|0|0\nAPT|5|1\n", "actualizaciones"},
		{"panel", base + "qbittorrent|running\ngluetun|running\nVPN|healthy\nTUNEL|95.173.217.40\nPANEL|200\nPANEL|401\n", "qbittorrent"},
		{"tunel", base + "qbittorrent|running\ngluetun|running\nVPN|healthy\nTUNEL|95.173.217.40\nTUNEL|95.173.217.41\nPANEL|200\n", "qbittorrent"},
		{"host", base + "HOST|100|0.10\nHOST|200|0.20\n", "omv"},
	}
	for _, c := range casos {
		estado, detalle := buscarServicio(t, c.salida, c.servicio)
		if estado != "desconocido" || !strings.Contains(detalle, "contradictori") {
			t.Errorf("%s duplicado contradictorio: %s %q, quiero desconocido declarado", c.nombre, estado, detalle)
		}
	}
	// Idénticos: se deduplican, no se castigan.
	estado, detalle := buscarServicio(t, base+"SHARE|G-DRIVE\nposte|running\nposte|running\nHEALTH|healthy\nMAIL|220 x\n", "samba")
	if estado != "activo" || strings.Count(detalle, "G-DRIVE") != 1 {
		t.Errorf("SHARE duplicado idéntico: %s %q", estado, detalle)
	}
	// Composición: jellyfin duplicado contradictorio y otro
	// servicio duplicado no salen dos veces ni gana el último.
	remotos := []contrato.Servicio{
		{Nombre: "docker", Estado: "activo"},
		{Nombre: "docker", Estado: "caido"},
		{Nombre: "jellyfin", Estado: "activo"},
		{Nombre: "jellyfin", Estado: "caido", Detalle: "el contenedor está exited"},
	}
	lista := componerServicios(remotos, contrato.Servicio{Nombre: "jellyfin", Estado: "caido"})
	conteo := map[string]int{}
	for _, s := range lista {
		conteo[s.Nombre]++
		if s.Estado != "desconocido" {
			t.Errorf("duplicado contradictorio %s salió %s", s.Nombre, s.Estado)
		}
	}
	if conteo["docker"] != 1 || conteo["jellyfin"] != 1 {
		t.Errorf("servicios duplicados en la composición: %v", conteo)
	}
}

func TestF6PosteSinBannerYPanel401(t *testing.T) {
	corre := contrato.Servicio{Nombre: "poste", Estado: "activo"}
	if s := componerPoste(corre, []string{"HEALTH|healthy"}); s.Estado != "desconocido" {
		t.Errorf("poste sano por dentro pero sin saludo SMTP: %s %q, quiero desconocido", s.Estado, s.Detalle)
	}
	if s := componerPoste(corre, []string{"HEALTH|healthy", "MAIL|554 rechazado"}); s.Estado != "caido" {
		t.Errorf("SMTP contesta 554: %s %q, quiero caido", s.Estado, s.Detalle)
	}
	if s := componerPoste(corre, []string{"HEALTH|healthy", "MAIL|2200 no es saludo"}); s.Estado == "activo" {
		t.Errorf("«2200» no es el saludo 220: %+v", s)
	}
	s := componerQbittorrent([]string{"qbittorrent|running", "gluetun|running", "VPN|healthy",
		"TUNEL|95.173.217.40", "PANEL|401"})
	if s.Estado != "desconocido" || !strings.Contains(s.Detalle, "401") ||
		strings.Contains(s.Detalle, "panel no contesta") {
		t.Errorf("panel 401 contesta y exige autenticación, no «no contesta»: %+v", s)
	}
	s = componerQbittorrent([]string{"qbittorrent|running", "gluetun|running", "VPN|starting",
		"TUNEL|95.173.217.40", "PANEL|200"})
	if s.Estado != "desconocido" {
		t.Errorf("gluetun aún arrancando su chequeo: %+v", s)
	}
}

func TestF6JSONPorParseoNoSubcadena(t *testing.T) {
	// Con espacios tras los dos puntos sigue siendo el mismo JSON.
	s := componerLlama([]string{"llama|running", "LLAMA|healthy", `CEREBRO|{"status": "ok"}`})
	if s.Estado != "activo" {
		t.Errorf("cerebro ok con espacios en el JSON: %+v", s)
	}
	s = componerLlama([]string{"llama|running", "LLAMA|healthy", `CEREBRO|{"error":"\"status\":\"ok\""}`})
	if s.Estado == "activo" {
		t.Errorf("la subcadena dentro de un error no es status ok: %+v", s)
	}
	piezas := []string{"immich_server|running", "immich_postgres|running",
		"immich_machine_learning|running", "immich_redis|running"}
	if s := componerImmich(append(piezas, `PING|{"res": "pong"}`)); s.Estado != "activo" {
		t.Errorf("ping pong con espacios: %+v", s)
	}
	if s := componerImmich(append(piezas, `PING|{"error":"pong"}`)); s.Estado == "activo" {
		t.Errorf("pong dentro de un error no es ping: %+v", s)
	}
	if s := componerNwaku([]string{"nwaku-casa|running", `WAKU|{"nodeHealth": "Ready"}`}); s.Estado != "activo" {
		t.Errorf("nodo Ready con espacios: %+v", s)
	}
	if s := componerNwaku([]string{"nwaku-casa|running", `WAKU|{"error":"\"nodeHealth\":\"Ready\""}`}); s.Estado == "activo" {
		t.Errorf("Ready dentro de un error no es listo: %+v", s)
	}
	// INFO|tcp/600000 no confirma la escucha en el 60000.
	s = componerNwaku([]string{"nwaku-casa|running", `WAKU|{"nodeHealth":"Ready"}`, "INFO|tcp/600000"})
	if strings.Contains(s.Detalle, "escuchando en el 60000") {
		t.Errorf("600000 no es 60000: %+v", s)
	}
}

func TestF6MetricasImposibles(t *testing.T) {
	if estado, _ := buscarServicio(t, "APT|-1|0\n", "actualizaciones"); estado != "desconocido" {
		t.Errorf("APT negativo: %s", estado)
	}
	if estado, _ := buscarServicio(t, "APT|2|5\n", "actualizaciones"); estado != "desconocido" {
		t.Errorf("más de seguridad que pendientes: %s", estado)
	}
	if s := componerDocker("activo", "", []string{"ENGINE|29.10.1|10|11|0"}); s.Estado != "desconocido" {
		t.Errorf("más corriendo que contenedores: %+v", s)
	}
	if estado, detalle := buscarServicio(t, "HOST|-5|basura\n", "omv"); estado != "desconocido" || detalle == "" {
		t.Errorf("HOST imposible debe declararse desconocido, no omitirse ni activo: %s %q", estado, detalle)
	}
}

func TestF6GibNoTruncaNiInventaCero(t *testing.T) {
	if got := gib(1); got == "0,0 GiB" {
		t.Errorf("1 byte no es 0,0 GiB: %q", got)
	}
	if got := gib(512 * 1024 * 1024); got != "512,0 MiB" {
		t.Errorf("512 MiB: %q", got)
	}
	// 1,99 GiB redondea a 2,0, no se trunca a 1,9.
	if got := gib(2136746229); got != "2,0 GiB" {
		t.Errorf("redondeo GiB: %q", got)
	}
	// Ya sano en remote.go: ErrorDisponible no suprime FAILED.
	resumen := Resumen(contrato.Instantanea{SMART: []contrato.DatosSMART{
		{Dispositivo: "/dev/sda", Salud: "FAILED", ErrorDisponible: "sin smartctl"},
	}})
	if !strings.Contains(resumen, "FAILED") {
		t.Errorf("FAILED suprimido por ErrorDisponible: %q", resumen)
	}
}
