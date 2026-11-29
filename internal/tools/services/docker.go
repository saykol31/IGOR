// Estado de Docker y sus contenedores.
package services

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"time"
)

// Contenedor resume un contenedor de Docker.
type Contenedor struct {
	Nombre string `json:"nombre"`
	Imagen string `json:"imagen"`
	Estado string `json:"estado"`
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
	var contenedores []Contenedor
	for _, linea := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		if linea == "" {
			continue
		}
		var l lineaDocker
		if err := json.Unmarshal([]byte(linea), &l); err != nil {
			continue
		}
		estado := l.State
		if l.Status != "" {
			estado = l.Status
		}
		contenedores = append(contenedores, Contenedor{Nombre: l.Names, Imagen: l.Image, Estado: estado})
	}
	return contenedores, nil
}
