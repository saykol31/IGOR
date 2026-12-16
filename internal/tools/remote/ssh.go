// Ejecución en la Legion por SSH: solo con la aprobación de
// Esequiel registrada. Igor no tira la palanca solo; Esequiel
// ordena, Igor tira.
package remote

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// verificarHuella comprueba, antes de abrir ssh, que la llave
// guardada en el known_hosts propio de Igor para la máquina
// destino tiene EXACTAMENTE la huella fijada en la configuración
// (la de HOUSE.md). La identidad de la máquina se verifica antes
// de conectar, no en la primera visita (R-3): sin huella fijada,
// sin archivo o sin casar, no hay SSH.
func (b *Brazo) verificarHuella() error {
	if b.HuellaSSH == "" {
		return fmt.Errorf("sin huella SSH fijada (IGOR_SSH_HUELLA): no se sale sin identidad verificada")
	}
	if b.ArchivoHosts == "" {
		return fmt.Errorf("sin known_hosts propio configurado (IGOR_SSH_KNOWN_HOSTS)")
	}
	crudo, err := os.ReadFile(b.ArchivoHosts)
	if err != nil {
		return fmt.Errorf("leer el known_hosts propio: %w", err)
	}
	maquina := b.DestinoSSH
	if i := strings.LastIndex(maquina, "@"); i >= 0 {
		maquina = maquina[i+1:]
	}
	maquina = strings.ToLower(strings.Trim(maquina, "[]"))
	esperada := strings.TrimRight(b.HuellaSSH, "=")
	for _, linea := range strings.Split(string(crudo), "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		campos := strings.Fields(linea)
		marcador := ""
		if strings.HasPrefix(campos[0], "@") {
			marcador, campos = campos[0], campos[1:]
		}
		if len(campos) < 3 || marcador == "@cert-authority" {
			continue
		}
		// campos[0]: máquinas (lista por comas, comodines,
		// negaciones, [host]:puerto o hash |1|…); campos[2]:
		// la llave pública en base64.
		if !hostCoincide(campos[0], maquina) {
			continue
		}
		llave, err := base64.StdEncoding.DecodeString(campos[2])
		if err != nil {
			continue
		}
		suma := sha256.Sum256(llave)
		huella := strings.TrimRight("SHA256:"+base64.StdEncoding.EncodeToString(suma[:]), "=")
		if marcador == "@revoked" && huella == esperada {
			return fmt.Errorf("la llave fijada de %s consta revocada en el known_hosts propio: conexión rechazada", maquina)
		}
		if marcador == "" && huella == esperada {
			return nil
		}
	}
	return fmt.Errorf("la llave de %s en el known_hosts propio no tiene la huella fijada: conexión rechazada", maquina)
}

// hostCoincide dice si la lista de máquinas de una línea de
// known_hosts nombra a la destino: comodines * y ?, negación
// con ! (manda sobre el positivo, como en OpenSSH), forma
// [host]:puerto (solo casa el 22, que es el puerto que el
// brazo usa) y hash |1|sal|HMAC-SHA1 (bajas familia 6: el
// lector solo entendía el nombre pelado).
func hostCoincide(lista, maquina string) bool {
	if strings.HasPrefix(lista, "|1|") {
		partes := strings.Split(lista, "|")
		if len(partes) != 4 {
			return false
		}
		sal, err1 := base64.StdEncoding.DecodeString(partes[2])
		esperado, err2 := base64.StdEncoding.DecodeString(partes[3])
		if err1 != nil || err2 != nil {
			return false
		}
		for _, candidato := range []string{maquina, "[" + maquina + "]:22"} {
			mac := hmac.New(sha1.New, sal)
			mac.Write([]byte(candidato))
			if hmac.Equal(mac.Sum(nil), esperado) {
				return true
			}
		}
		return false
	}
	positivo := false
	for _, patron := range strings.Split(lista, ",") {
		negado := strings.HasPrefix(patron, "!")
		patron = strings.TrimPrefix(patron, "!")
		if strings.HasPrefix(patron, "[") {
			cierre := strings.Index(patron, "]:")
			if cierre < 0 || patron[cierre+2:] != "22" {
				continue
			}
			patron = patron[1:cierre]
		}
		if patronHost(strings.ToLower(patron), maquina) {
			if negado {
				return false
			}
			positivo = true
		}
	}
	return positivo
}

// patronHost casa un patrón de known_hosts con * y ? contra
// el nombre, sin que * se detenga en los puntos.
func patronHost(patron, nombre string) bool {
	p, n, estrella, marca := 0, 0, -1, 0
	for n < len(nombre) {
		switch {
		case p < len(patron) && (patron[p] == '?' || patron[p] == nombre[n]):
			p++
			n++
		case p < len(patron) && patron[p] == '*':
			estrella, marca = p, n
			p++
		case estrella >= 0:
			p = estrella + 1
			marca++
			n = marca
		default:
			return false
		}
	}
	for p < len(patron) && patron[p] == '*' {
		p++
	}
	return p == len(patron)
}

// EjecutarSSH corre un comando en la máquina destino (BatchMode:
// nunca pide contraseña por el camino; si la llave no entra,
// falla y se anota). El canal va cercado (T-01): sin reenvío
// de agente ni de X11, sin túneles, y con la llave dedicada
// de Igor cuando está configurada. Antes de conectar
// verifica la huella de la máquina contra la fijada (R-3) y ssh
// comprueba en modo estricto contra el known_hosts propio. Esta
// función es la mano; quién la deja moverse es la puerta de
// seguridad, un piso más arriba.
func (b *Brazo) EjecutarSSH(ctx context.Context, comando string) (string, error) {
	if b.DestinoSSH == "" {
		return "", fmt.Errorf("sin destino SSH configurado")
	}
	if strings.TrimSpace(comando) == "" {
		return "", fmt.Errorf("comando vacío")
	}
	if err := b.verificarHuella(); err != nil {
		return "", err
	}
	ctx2, cancelar := context.WithTimeout(ctx, 2*time.Minute)
	defer cancelar()
	// -F none: ssh no lee la config del usuario ni la del
	// sistema; un ProxyCommand o un Host plantado en
	// ~/.ssh/config no desvía el brazo (bajas familia 6).
	args := []string{
		"-F", "none",
		"-o", "BatchMode=yes",
		"-o", "ProxyCommand=none",
		"-o", "ProxyJump=none",
		"-o", "PermitLocalCommand=no",
		"-o", "ControlMaster=no",
		"-o", "ConnectTimeout=10",
		"-o", "StrictHostKeyChecking=yes",
		"-o", "UserKnownHostsFile=" + b.ArchivoHosts,
		"-o", "GlobalKnownHostsFile=/dev/null",
		"-o", "ForwardAgent=no",
		"-o", "ForwardX11=no",
		"-o", "ClearAllForwardings=yes",
	}
	if b.LlaveSSH != "" {
		args = append(args, "-i", b.LlaveSSH, "-o", "IdentitiesOnly=yes")
	}
	args = append(args, "--", b.DestinoSSH, comando)
	cmd := exec.CommandContext(ctx2, "ssh", args...)
	salida, err := salidaConTope(cmd, cancelar)
	if err != nil {
		return salida, fmt.Errorf("ssh a %s: %w", b.DestinoSSH, err)
	}
	return salida, nil
}

// Alcanzable comprueba que la máquina destino responde por SSH
// con un comando inocuo.
func (b *Brazo) Alcanzable(ctx context.Context) bool {
	_, err := b.EjecutarSSH(ctx, "true")
	return err == nil
}
