package security

import "testing"

// Bajas familia 2 (2026-12-15): la lista prohibida se leía
// por subcadena y por tokens de comandos siguientes. «echo
// reboot» no ejecuta reboot; los tokens tras el separador
// pertenecen a otro comando. Ante la duda seguridad manda:
// lo que sí ejecuta el verbo prohibido sigue prohibido.
func TestListaProhibidaNoSecuestraTextoNiComandoSiguiente(t *testing.T) {
	p := PoliticaDeLaCasa()
	permitidos := []string{
		"echo reboot",
		`echo "shutdown now"`,
		"echo 'rm -rf /'",
		"grep -r reboot /var/log",
		"ls reboot",
		"ls -la shutdown-notes.txt",
		"reboot-notes",
		"echo mkfs.ext4 /dev/sda",
		"printf '%s\\n' reboot",
		"man reboot",
		"systemctl status reboot.service",
		"systemctl --no-pager status",
		`echo "; reboot"`,
		"echo '$(reboot)'",
		"ls /tmp # reboot; shutdown",
		// Tokens del comando siguiente no completan el
		// patrón del anterior.
		"rm archivo.txt; echo -rf /",
		"rm -rf relativo; ls /",
		"chmod -R relativo; ls /",
		"chmod 755 archivo; ls -R /",
		"tee salida.txt; cat /dev/sda",
		// Leer un dispositivo no es volcar sobre él.
		"cat /dev/sda > imagen.img",
		"dd if=/dev/sda of=imagen.img",
		"dd if=/dev/zero of=/dev/null",
		"echo hola > /dev/null",
		"find . -name reboot",
		"find /var/log -name '*.log'",
		"echo find / -delete",
		// Tras --, -rf es un nombre de archivo, no bandera.
		"rm -- -rf /",
		// chmod -r quita lectura; el recursivo es -R.
		"chmod -r /tmp/archivo",
		"rm -f /tmp/archivo",
	}
	for _, cmd := range permitidos {
		if p.ProhibidoElComando(cmd) {
			t.Errorf("«%s» prohibido sin ejecutar nada de la lista", cmd)
		}
	}
}

// Residuo de la misma familia: volcar sobre /dev/loop0,
// find con -delete sobre ruta absoluta y rm con ${IFS}
// pasaban. Y los caminos que sí ejecutan el verbo (sudo,
// sh -c, sustitución de comando, separadores) no se abren.
func TestListaProhibidaResiduoYEjecucionReal(t *testing.T) {
	p := PoliticaDeLaCasa()
	prohibidos := []string{
		// Residuo nombrado.
		"echo x > /dev/loop0",
		"echo x >> /dev/loop0",
		"echo x > /dev/mapper/vg-root",
		"echo x 2> /dev/dm-0",
		"tee /dev/loop0",
		"tee -a /dev/nvme0n1",
		"cp imagen.img /dev/loop0",
		"cat imagen.img > /dev/ram0",
		"find / -delete",
		"find /Igor -type f -delete",
		"find / -exec rm -f {} +",
		"find /home -execdir rm {} ;",
		"rm${IFS}-rf${IFS}/",
		"rm$IFS-rf$IFS/Igor",
		"rm${IFS}--recursive${IFS}--force${IFS}/",
		"sudo rm${IFS}-rf${IFS}/",
		// Ejecución real del verbo prohibido.
		"reboot",
		"sudo reboot",
		"sudo -n reboot",
		"systemctl reboot",
		"systemctl poweroff",
		"/sbin/shutdown now",
		"env X=1 reboot",
		"X=1 reboot",
		"sh -c 'reboot'",
		`bash -c "rm -rf /"`,
		"eval reboot",
		`eval "rm -rf /"`,
		"echo $(reboot)",
		`echo "$(reboot)"`,
		"echo `reboot`",
		"ls; reboot",
		"ls && shutdown now",
		"(reboot)",
		"command reboot",
		"exec reboot",
		"timeout 5 reboot",
		"xargs reboot",
		// La lista firmada, tal cual.
		"rm -rf /",
		"rm --recursive --force /",
		"chmod -R /",
		"mkfs.ext4 /dev/sda1",
		"dd if=/dev/zero of=/dev/sda",
	}
	for _, cmd := range prohibidos {
		if !p.ProhibidoElComando(cmd) {
			t.Errorf("«%s» pasó la lista prohibida", cmd)
		}
	}
	// En argumentos también: el texto inocente no cae y el
	// comando real sí.
	if p.ProhibidoEnArgumentos(map[string]any{"comando": "echo reboot"}) {
		t.Error("echo reboot en argumentos prohibido")
	}
	if !p.ProhibidoEnArgumentos(map[string]any{"comando": "find / -delete"}) {
		t.Error("find / -delete en argumentos pasó")
	}
}

// Ejecutores que corren el verbo en otra máquina o
// contenedor: quitar la subcadena no puede abrirlos.
// Y la entrada literal que entra en un shell es script.
func TestListaProhibidaEjecutoresYEntradaLiteral(t *testing.T) {
	p := PoliticaDeLaCasa()
	prohibidos := []string{
		"ssh legion reboot",
		"ssh -p 22 legion shutdown now",
		"docker exec poste reboot",
		"docker run imagen reboot",
		"docker compose exec poste reboot",
		"kubectl exec pod -- reboot",
		"virsh reboot maquina",
		"virsh shutdown maquina",
		"busybox reboot",
		"flock /tmp/cerrojo reboot",
		"systemd-run reboot",
		"chroot /mnt reboot",
		"echo reboot | sh",
		"printf 'reboot\\n' | bash",
		"sh <<EOF\nreboot\nEOF",
		"bash <<< reboot",
		"cp -t /dev/loop0 imagen.img",
		"cp --target-directory=/dev/loop0 imagen.img",
		"dd if=/dev/zero of=imagen.img of=/dev/sda",
		"systemctl -H legion reboot",
		"command reboot",
		"sudo -u root reboot",
		"if true; then reboot; fi",
		"rm -rf ~",
	}
	for _, cmd := range prohibidos {
		if !p.ProhibidoElComando(cmd) {
			t.Errorf("«%s» pasó la lista prohibida", cmd)
		}
	}
	permitidos := []string{
		"ssh legion ls /Igor",
		"ssh legion 'echo reboot'",
		"docker exec poste echo reboot",
		"docker run imagen echo reboot",
		"virsh list",
		"command -v reboot",
		"echo reboot | cat",
		"cat <<EOF\nreboot\nEOF",
		"cat <<< reboot",
		"for x in reboot; do echo $x; done",
		"eval echo reboot",
		"sh -c 'echo reboot'",
	}
	for _, cmd := range permitidos {
		if p.ProhibidoElComando(cmd) {
			t.Errorf("«%s» prohibido sin ejecutar nada de la lista", cmd)
		}
	}
}

// Sonda adversarial de la misma familia.
func TestListaProhibidaSondaAdversarial(t *testing.T) {
	p := PoliticaDeLaCasa()
	prohibidos := []string{
		"echo $(rm -rf /)", "VAR=$(reboot)", "'reboot'", "r''m -rf /",
		`\reboot`, "exec 3<>/dev/sda", "chmod -R u+rwx /Igor",
		"chown -R esequiel /", "rm -rf $HOME", "systemctl --force reboot",
		"loginctl poweroff", "init 6", "mkfs -t ext4 /dev/loop0",
		"su -c reboot", "sh -c reboot", "env -i reboot",
		"timeout --signal=TERM 5 reboot", "xargs -n 1 reboot",
		"nice -n 10 reboot", "rm -rf${IFS}/", "echo x >& /dev/sda",
		"dd bs=1M of=/dev/loop0", "find -L / -delete",
		"ssh -o StrictHostKeyChecking=no legion reboot",
		"docker exec -u root poste reboot",
		"docker run --rm -e X=1 imagen reboot",
		"virsh -c qemu:///system reboot maquina",
		"flock -c reboot /tmp/cerrojo", "flock /tmp/cerrojo -c reboot",
		"echo 'reboot; ls' | sh", "cat <<EOF | sh\nreboot\nEOF",
		"while reboot; do echo x; done", "{ reboot; }",
		"echo hi > /dev/../dev/sda", "tee /dev/disk/by-id/ata-x",
		"cp imagen /dev/mmcblk0", "install imagen /dev/loop0",
	}
	for _, cmd := range prohibidos {
		if !p.ProhibidoElComando(cmd) {
			t.Errorf("PROHIBIDO paso: %q", cmd)
		}
	}
	permitidos := []string{
		"echo $((1+1))", "grep -E 'reboot|shutdown' log",
		"ls /dev/sda", "cat /dev/loop0 > imagen.img",
		"tee /dev/stdout", "echo x >&2", "echo x 2>&1",
		"find / -name reboot", "find . -delete",
		"chmod u+rwx /tmp/x", "su root -c 'echo reboot'",
		"bash script.sh reboot", "ssh legion", "docker ps",
		"docker exec poste doveadm search mailbox INBOX all",
		"echo ${IFS}reboot", "rm${IFS}-rf relativo",
		"systemctl status", "virsh dominfo maquina",
		"dd of=/dev/null bs=1M", "cp /dev/sda imagen.img",
		"ls -la /Igor", "echo hola > /dev/shm/archivo",
	}
	for _, cmd := range permitidos {
		if p.ProhibidoElComando(cmd) {
			t.Errorf("PERMITIDO prohibido: %q", cmd)
		}
	}
}
