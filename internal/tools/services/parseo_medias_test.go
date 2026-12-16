package services

import "testing"

func TestUnidadSinOpciones(t *testing.T) {
	for _, u := range []string{"--help", "-H", "docker;id", "../docker.service", ""} {
		if validarUnidad(u) {
			t.Errorf("aceptó %q", u)
		}
	}
	if !validarUnidad("docker.service") {
		t.Error("docker")
	}
}
