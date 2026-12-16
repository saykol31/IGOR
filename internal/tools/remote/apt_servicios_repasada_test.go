package remote

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Repasada (2026-12-15): tres lecturas que fallaban en
// silencio — apt contado por la palabra localizada
// «upgradable», las unidades systemd leídas por posición
// y el CSV de la corriente sin cercar contra symlink.

// salidaAptEspanol es `apt list --upgradable` con locale
// español: la cabecera y el corchete se localizan
// («[actualizable desde: …]»); la línea nombre/suite no.
const salidaAptEspanol = "Listando... Hecho\n" +
	"libssl3/bookworm-security 3.0.14-1~deb12u2 amd64 [actualizable desde: 3.0.11-1~deb12u2]\n" +
	"openssl/bookworm-security 3.0.14-1~deb12u2 amd64 [actualizable desde: 3.0.11-1~deb12u2]\n" +
	"vim/bookworm 2:9.0.1378-2 amd64 [actualizable desde: 2:9.0.1378-1]\n"

const salidaAptIngles = "Listing... Done\n" +
	"libssl3/bookworm-security 3.0.14-1~deb12u2 amd64 [upgradable from: 3.0.11-1~deb12u2]\n" +
	"vim/bookworm 2:9.0.1378-2 amd64 [upgradable from: 2:9.0.1378-1]\n"

// aptFalso deja un apt (y apt-get) de mentira que imprime
// la salida dada, para correr las sondas tal cual en un
// shell local sin tocar el apt de la máquina.
func aptFalso(t *testing.T, salida string) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncat <<'EOF_APT'\n" + salida + "EOF_APT\n"
	for _, nombre := range []string{"apt", "apt-get"} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func correrSondaConAptFalso(t *testing.T, sonda, salidaApt string) string {
	t.Helper()
	cmd := exec.Command("sh", "-c", sonda)
	cmd.Env = []string{"PATH=" + aptFalso(t, salidaApt) + ":" + os.Getenv("PATH")}
	salida, err := cmd.Output()
	if err != nil {
		t.Fatalf("la sonda no corrió: %v", err)
	}
	return string(salida)
}

// fragmentoAptServicios recorta de la sonda de servicios
// su tramo de apt (el final), para correrlo solo: el
// resto de la sonda toca docker y puertos de la Legion.
func fragmentoAptServicios(t *testing.T) string {
	t.Helper()
	i := strings.LastIndex(SondaServicios, "a=$(apt list")
	if i < 0 {
		t.Fatal("la sonda de servicios no trae el fragmento de apt")
	}
	return SondaServicios[i:]
}

func TestSondaActualizacionesAptEnEspanol(t *testing.T) {
	salida := correrSondaConAptFalso(t, SondaActualizaciones, salidaAptEspanol)
	lista, err := interpretarActualizaciones(salida)
	if err != nil {
		t.Fatal(err)
	}
	esperados := []string{"libssl3", "openssl", "vim"}
	if len(lista) != len(esperados) {
		t.Fatalf("apt en español: %d paquetes, no cero ni otro número: salida %q lista %v",
			len(esperados), salida, lista)
	}
	for i, nombre := range esperados {
		if lista[i] != nombre {
			t.Fatalf("paquete %d: %q, esperaba %q (lista %v)", i, lista[i], nombre, lista)
		}
	}
}

func TestSondaServiciosAptEnEspanol(t *testing.T) {
	salida := correrSondaConAptFalso(t, fragmentoAptServicios(t), salidaAptEspanol)
	if strings.TrimSpace(salida) != "APT|3|2" {
		t.Fatalf("apt en español: APT|3|2 (3 pendientes, 2 de seguridad), no %q", salida)
	}
}

func TestSondasAptEnInglesYSinPendientes(t *testing.T) {
	salida := correrSondaConAptFalso(t, fragmentoAptServicios(t), salidaAptIngles)
	if strings.TrimSpace(salida) != "APT|2|1" {
		t.Fatalf("apt en inglés sigue contando: APT|2|1, no %q", salida)
	}
	salida = correrSondaConAptFalso(t, fragmentoAptServicios(t), "Listando... Hecho\n")
	if strings.TrimSpace(salida) != "APT|0|0" {
		t.Fatalf("sin pendientes en español: APT|0|0, no %q", salida)
	}
	salida = correrSondaConAptFalso(t, SondaActualizaciones, "Listando... Hecho\n")
	lista, err := interpretarActualizaciones(salida)
	if err != nil || len(lista) != 0 {
		t.Fatalf("sin pendientes: lista vacía sin error, no %v %v", lista, err)
	}
}

func buscarServicio(t *testing.T, salida, nombre string) (estado, detalle string) {
	t.Helper()
	for _, s := range interpretarServicios(salida) {
		if s.Nombre == nombre {
			return s.Estado, s.Detalle
		}
	}
	t.Fatalf("%s no está en la lista de %q", nombre, salida)
	return "", ""
}

// Sin línea de docker, smbd y los contenedores no se
// desplazan: cada unidad se lee por su clave UNIDAD|.
func TestInterpretarServiciosSinLineaDockerNoDesplaza(t *testing.T) {
	salida := "UNIDAD|smbd|active\nposte|running\njellyfin|running\n" +
		"SHARE|global\nSHARE|G-DRIVE\nHEALTH|healthy\nMAIL|220 mail.penabarro.com ESMTP\nAPT|0|0\n"
	if estado, _ := buscarServicio(t, salida, "docker"); estado != "desconocido" {
		t.Fatalf("sin línea docker: desconocido, no %q", estado)
	}
	if estado, detalle := buscarServicio(t, salida, "samba"); estado != "activo" ||
		!strings.Contains(detalle, "G-DRIVE") {
		t.Fatalf("smbd no se desplaza: activo con compartidos, no %q %q", estado, detalle)
	}
	if estado, _ := buscarServicio(t, salida, "poste"); estado != "activo" {
		t.Fatalf("el contenedor poste no se desplaza: activo, no %q", estado)
	}
	// Sin línea de smbd y docker caído: caído el que lo
	// dice, desconocida la ausente, nada inventado.
	salida = "UNIDAD|docker|failed\nposte|exited\n"
	if estado, _ := buscarServicio(t, salida, "docker"); estado != "caido" {
		t.Fatalf("docker failed: caido, no %q", estado)
	}
	if estado, _ := buscarServicio(t, salida, "samba"); estado != "desconocido" {
		t.Fatalf("sin línea smbd: desconocido, no %q", estado)
	}
	if estado, _ := buscarServicio(t, salida, "poste"); estado != "caido" {
		t.Fatalf("poste exited: caido, no %q", estado)
	}
	// Unidad etiquetada pero sin respuesta de systemd:
	// desconocida, y la otra no se mueve.
	salida = "UNIDAD|docker|\nUNIDAD|smbd|active\nSHARE|global\nSHARE|G-DRIVE\n"
	if estado, _ := buscarServicio(t, salida, "docker"); estado != "desconocido" {
		t.Fatalf("docker sin respuesta: desconocido, no %q", estado)
	}
	if estado, _ := buscarServicio(t, salida, "samba"); estado != "activo" {
		t.Fatalf("samba sigue activa: no %q", estado)
	}
}

func TestSondaServiciosEtiquetaUnidades(t *testing.T) {
	for _, clave := range []string{"UNIDAD|docker|", "UNIDAD|smbd|"} {
		if !strings.Contains(SondaServicios, clave) {
			t.Fatalf("la sonda etiqueta cada unidad con %q", clave)
		}
	}
	if strings.HasPrefix(SondaServicios, "systemctl is-active") {
		t.Fatal("la sonda ya no abre con líneas posicionales sin etiqueta")
	}
}

// El CSV de la corriente cercado como los partes: un
// symlink que sale del directorio no se lee; el normal
// y el que apunta dentro, sí.
func TestLeerDatosCorrienteSymlinkFueraSeRechaza(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	fuera := t.TempDir()
	if err := os.WriteFile(filepath.Join(fuera, "secreto.csv"), []byte("FUERA\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fuera, "secreto.csv"),
		filepath.Join(dir, NombreDatosCorriente)); err != nil {
		t.Fatal(err)
	}
	b := &Brazo{Local: true, DirInstantaneas: dir}
	if datos, err := b.LeerDatosCorriente(ctx); err == nil {
		t.Fatalf("symlink fuera leído: %q", datos)
	}
	// Symlink que apunta dentro: se lee.
	if err := os.Remove(filepath.Join(dir, NombreDatosCorriente)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "copia.csv"), []byte("DENTRO\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("copia.csv", filepath.Join(dir, NombreDatosCorriente)); err != nil {
		t.Fatal(err)
	}
	datos, err := b.LeerDatosCorriente(ctx)
	if err != nil || string(datos) != "DENTRO\n" {
		t.Fatalf("symlink dentro debe leerse: %q %v", datos, err)
	}
}

// La rama remota manda el comando cercado de los partes,
// no un cat pelado: se captura el comando por la costura
// de tests y se corre en un shell local contra el
// symlink que sale.
func TestLeerDatosCorrienteRemotoCercaSymlink(t *testing.T) {
	dir := t.TempDir()
	fuera := t.TempDir()
	if err := os.WriteFile(filepath.Join(fuera, "secreto.csv"), []byte("FUERA\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fuera, "secreto.csv"),
		filepath.Join(dir, NombreDatosCorriente)); err != nil {
		t.Fatal(err)
	}
	var comando string
	b := &Brazo{DirInstantaneas: dir, ejecutarFn: func(_ context.Context, c string) (string, error) {
		comando = c
		salida, err := exec.Command("sh", "-c", c).CombinedOutput()
		return string(salida), err
	}}
	if datos, err := b.LeerDatosCorriente(context.Background()); err == nil {
		t.Fatalf("remoto leyó fuera con %q: %q", comando, datos)
	}
	if comando != comandoLeerParte(dir, NombreDatosCorriente) {
		t.Fatalf("el comando remoto es el cercado de partes, no %q", comando)
	}
	// Archivo normal: el mismo comando lo lee.
	if err := os.Remove(filepath.Join(dir, NombreDatosCorriente)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, NombreDatosCorriente), []byte("DENTRO\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	datos, err := b.LeerDatosCorriente(context.Background())
	if err != nil || string(datos) != "DENTRO\n" {
		t.Fatalf("remoto normal debe leerse: %q %v", datos, err)
	}
}
