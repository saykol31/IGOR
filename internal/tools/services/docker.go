// Estado de Docker y sus contenedores.
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Contenedor resume un contenedor de Docker. Estado es el de
// máquina de Docker (running, exited, ...), el que otros
// pueden comparar; Detalle guarda el texto humano de Status
// («Up 2 hours (healthy)»), que es para leer, no para parsear
// (bajas familia 6).
type Contenedor struct {
	Nombre  string `json:"nombre"`
	Imagen  string `json:"imagen"`
	Estado  string `json:"estado"`
	Detalle string `json:"detalle,omitempty"`
}

// lineaDocker es el JSON que docker ps emite por contenedor.
type lineaDocker struct {
	Names  string `json:"Names"`
	Image  string `json:"Image"`
	State  string `json:"State"`
	Status string `json:"Status"`
}

// Contenedores lista los contenedores con `docker ps -a --format json`.
// Si Docker no está, devuelve error: el llamador decide cómo contarlo.
func Contenedores(ctx context.Context) ([]Contenedor, error) {
	if _, err := exec.LookPath("docker"); err != nil {
		return nil, err
	}
	ctx2, cancelar := context.WithTimeout(ctx, 15*time.Second)
	defer cancelar()
	salida, err := exec.CommandContext(ctx2, "docker", "ps", "-a", "--format", "{{json .}}").Output()
	if err != nil {
		return nil, err
	}
	return parsearContenedores(salida)
}

// estadosDocker son los State que Docker emite; cualquier otro
// se declara desconocido en vez de reenviarse crudo.
var estadosDocker = map[string]bool{
	"created": true, "running": true, "paused": true,
	"restarting": true, "removing": true, "exited": true, "dead": true,
}

// parsearContenedores interpreta la salida de docker ps. Una
// línea ilegible es error, no un contenedor que desaparece de
// la cuenta en silencio (bajas familia 6): con la línea saltada
// el resto podía salir «todos en pie» faltando el caído.
func parsearContenedores(salida []byte) ([]Contenedor, error) {
	contenedores := []Contenedor{}
	for _, linea := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		if linea == "" {
			continue
		}
		var l lineaDocker
		if err := json.Unmarshal([]byte(linea), &l); err != nil {
			return nil, fmt.Errorf("línea de docker ps ilegible: %w", err)
		}
		if l.Names == "" || l.State == "" {
			return nil, fmt.Errorf("línea de docker ps sin nombre o estado: %q", linea)
		}
		estado := strings.ToLower(l.State)
		if !estadosDocker[estado] {
			estado = "desconocido"
		}
		contenedores = append(contenedores, Contenedor{
			Nombre: l.Names, Imagen: l.Image, Estado: estado, Detalle: l.Status,
		})
	}
	return contenedores, nil
}
