// El modo servicios del recolector: la sonda del pulso
// de los servicios, corrida AQUÍ, en la propia Legion,
// por el recolector de root — y su salida dejada como
// instantánea vigente para que el brazo la lea. Es el
// sellado del grupo docker (2026-12-05): la cuenta SSH
// del brazo consultaba Docker con un grupo que equivale
// a root en el anfitrión; desde esta pieza, la Legion
// se mira a sí misma y el brazo solo lee el archivo.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"igor/internal/utilidades"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"igor/internal/contrato"
	"igor/internal/tools/remote"
)

// sondaServicios ejecuta la sonda del pulso en la
// máquina local y devuelve su salida cruda. Es una
// variable para que las pruebas la sustituyan.
var sondaServicios = func(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", remote.SondaServicios)
	salida, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("la sonda de servicios: %w", err)
	}
	return string(salida), nil
}

// correrServicios toma el pulso y lo deja como
// instantánea vigente en la carpeta de salida: el
// mismo archivo siempre, pisado en cada corrida.
func correrServicios(dirSalida string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	salida, err := sondaServicios(ctx)
	if err != nil {
		return err
	}
	maquina, _ := os.Hostname()
	inst := contrato.InstantaneaServicios{
		Fecha:   time.Now().Format(time.RFC3339),
		Maquina: maquina,
		Salida:  salida,
	}
	if err := utilidades.AsegurarDirectorioPrivado(dirSalida); err != nil {
		return fmt.Errorf("crear la salida: %w", err)
	}
	crudo, err := json.MarshalIndent(inst, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar: %w", err)
	}
	ruta := filepath.Join(dirSalida, remote.NombreServiciosVigente)
	if err := escribirParte(dirSalida, ruta, crudo); err != nil {
		return fmt.Errorf("escribir: %w", err)
	}
	fmt.Println(ruta)
	return nil
}
