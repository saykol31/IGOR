// Ejecución en la Legion por SSH: solo con la aprobación de
// Esequiel registrada. Igor no tira la palanca solo; Esequiel
// ordena, Igor tira.
package remote

import (
	"context"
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
	esperada := strings.TrimRight(b.HuellaSSH, "=")
	for _, linea := range strings.Split(string(crudo), "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") || strings.HasPrefix(linea, "@") {
			continue
		}
		campos := strings.Fields(linea)
		if len(campos) < 3 {
			continue
		}
		// campos[0]: las máquinas de la línea, separadas por
		// comas; campos[2]: la llave pública en base64.
		coincide := false
		for _, m := range strings.Split(campos[0], ",") {
			if m == maquina {
				coincide = true
			}
		}
		if !coincide {
			continue
		}
		llave, err := base64.StdEncoding.DecodeString(campos[2])
		if err != nil {
			continue
		}
		suma := sha256.Sum256(llave)
		huella := strings.TrimRight("SHA256:"+base64.StdEncoding.EncodeToString(suma[:]), "=")
		if huella == esperada {
			return nil
		}
	}
	return fmt.Errorf("la llave de %s en el known_hosts propio no tiene la huella fijada: conexión rechazada", maquina)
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
	args := []string{
		"-o", "BatchMode=yes",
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
	args = append(args, b.DestinoSSH, comando)
	cmd := exec.CommandContext(ctx2, "ssh", args...)
	salida, err := cmd.CombinedOutput()
	if err != nil {
		return string(salida), fmt.Errorf("ssh a %s: %w", b.DestinoSSH, err)
	}
	return string(salida), nil
}

// Alcanzable comprueba que la máquina destino responde por SSH
// con un comando inocuo.
func (b *Brazo) Alcanzable(ctx context.Context) bool {
	_, err := b.EjecutarSSH(ctx, "true")
	return err == nil
}
