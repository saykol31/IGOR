package security

import (
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

type argumentosNombrados map[string]any
type textosNombrados []string

// Bajas 2026-12-15, candidata a media 1: el planificador pasa
// tools.Argumentos, un tipo nombrado. El escaneo no puede
// depender de que el mapa sea literal map[string]any, ni en el
// nivel superior ni anidado.
func TestProhibidoEnArgumentosNombradosDelPlanificador(t *testing.T) {
	p := PoliticaDeLaCasa()
	casos := map[string]any{
		"Argumentos superior": tools.Argumentos{"comando": "rm --recursive --force /"},
		"Argumentos anidado":  tools.Argumentos{"paso": tools.Argumentos{"comando": "poweroff"}},
		"mapa nombrado":       argumentosNombrados{"comando": "tee /dev/sda"},
		"mapa de textos":      map[string]string{"comando": "shutdown now"},
		"lista de textos":     tools.Argumentos{"ordenes": []string{"ls", "reboot"}},
		"lista nombrada":      tools.Argumentos{"ordenes": textosNombrados{"mkfs.ext4 /dev/sda1"}},
		"clave del mapa":      tools.Argumentos{"rm -rf /": true},
	}
	for nombre, argumentos := range casos {
		if !p.ProhibidoEnArgumentos(argumentos) {
			t.Errorf("%s: el comando prohibido no fue visto en los argumentos", nombre)
		}
	}
	if p.ProhibidoEnArgumentos(tools.Argumentos{"comando": "ls /Igor"}) {
		t.Fatal("un argumento inocente no debe caer en la lista prohibida")
	}

	puerta := NuevaPuerta(p, NuevasAprobaciones())
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	h := herramientaDePrueba(tools.PermisoDestructivo)
	argumentos := tools.Argumentos{"comando": "rm --recursive --force /"}
	if v := puerta.ConsultarConArgumentos(pet, h, "etiqueta-inocente", argumentos); v.Permitido {
		t.Fatal("la consulta en seco dejó pasar Argumentos del planificador con comando prohibido")
	}
	if v := puerta.AutorizarConArgumentos(pet, h, "etiqueta-inocente", argumentos); v.Permitido {
		t.Fatal("la puerta dejó pasar Argumentos del planificador con comando prohibido")
	}
}
