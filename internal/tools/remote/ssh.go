// Ejecución en la Legion por SSH: solo con la aprobación de
// Esequiel registrada. Igor no tira la palanca solo; Esequiel
// ordena, Igor tira.
package remote

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// EjecutarSSH corre un comando en la máquina destino con la llave
// del sistema (BatchMode: nunca pide contraseña por el camino;
// si la llave no entra, falla y se anota). Esta función es la
// mano; quién la deja moverse es la puerta de seguridad, un piso
// más arriba.
func (b *Brazo) EjecutarSSH(ctx context.Context, comando string) (string, error) {
	if b.DestinoSSH == "" {
		return "", fmt.Errorf("sin destino SSH configurado")
	}
	if strings.TrimSpace(comando) == "" {
		return "", fmt.Errorf("comando vacío")
	}
	ctx2, cancelar := context.WithTimeout(ctx, 2*time.Minute)
	defer cancelar()
	cmd := exec.CommandContext(ctx2, "ssh",
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=10",
		"-o", "StrictHostKeyChecking=accept-new",
		b.DestinoSSH, comando)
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
