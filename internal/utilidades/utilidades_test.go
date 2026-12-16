package utilidades

import "testing"

func TestGetenv(t *testing.T) {
	t.Setenv("IGOR_PRUEBA_UTIL", "valor")
	if got := Getenv("IGOR_PRUEBA_UTIL", "defecto"); got != "valor" {
		t.Fatalf("presente: %q", got)
	}
	t.Setenv("IGOR_PRUEBA_UTIL", "")
	if got := Getenv("IGOR_PRUEBA_UTIL", "defecto"); got != "defecto" {
		t.Fatalf("vacía cae al defecto: %q", got)
	}
	if got := Getenv("IGOR_PRUEBA_AUSENTE_X", "defecto"); got != "defecto" {
		t.Fatalf("ausente: %q", got)
	}
}

func TestContieneAlguno(t *testing.T) {
	if !ContieneAlguno("hay correo nuevo", "phishing", "correo") {
		t.Fatal("debía encontrar correo")
	}
	if ContieneAlguno("sin novedad", "phishing", "correo") {
		t.Fatal("no debía encontrar nada")
	}
	if ContieneAlguno("texto") {
		t.Fatal("sin agujas, falso")
	}
}
