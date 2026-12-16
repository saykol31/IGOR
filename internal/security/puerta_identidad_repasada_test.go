package security

import (
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// Repasada alta 6: la lista prohibida reconoce variantes
// firmadas y mira los argumentos, no solo la etiqueta.
func TestListaProhibidaVariantesYArgumentos(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	h := herramientaDePrueba(tools.PermisoDestructivo)
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	for _, cmd := range []string{
		"rm --recursive --force /",
		"rm -r -f /Igor",
		"poweroff",
		"systemctl poweroff",
		"tee /dev/sda < imagen",
		"dd if=imagen of = /dev/sdb",
		"chmod --recursive 777 /Igor",
		"chown -R esequiel /",
	} {
		ap.Conceder(h.Nombre(), cmd, "no debe bastar")
		if v := p.Autorizar(pet, h, cmd); v.Permitido {
			t.Errorf("variante prohibida pasó: %q", cmd)
		}
	}
	// Etiqueta inocente, argumento prohibido: tampoco pasa.
	clave := ClaveAccionCanonica(h.Nombre(), "lote-1", map[string]any{"comando": "rm --recursive --force /"})
	ap.Conceder(h.Nombre(), clave, "no debe bastar")
	if v := p.AutorizarConArgumentos(pet, h, clave, map[string]any{"comando": "rm --recursive --force /"}); v.Permitido {
		t.Fatal("argumento prohibido pasó tras etiqueta inocente")
	}
	if v := p.ConsultarConArgumentos(pet, h, clave, map[string]any{"comando": "poweroff"}); v.Permitido {
		t.Fatal("consulta en seco no cazó argumento prohibido")
	}
}

// Repasada alta 5 (lado puerta): la clave canónica ata
// herramienta, etiqueta y argumentos exactos.
func TestClaveCanonicaAtaArgumentos(t *testing.T) {
	a := ClaveAccionCanonica("remoto.correo_archivar", "lote-1", map[string]any{"buzon": "ezekiel", "uids": "7"})
	b := ClaveAccionCanonica("remoto.correo_archivar", "lote-1", map[string]any{"uids": "7", "buzon": "ezekiel"})
	c := ClaveAccionCanonica("remoto.correo_archivar", "lote-1", map[string]any{"buzon": "ezekiel", "uids": "8"})
	d := ClaveAccionCanonica("remoto.correo_marcar", "lote-1", map[string]any{"buzon": "ezekiel", "uids": "7"})
	if a != b {
		t.Fatal("orden de claves JSON no cambia la acción")
	}
	if a == c || a == d {
		t.Fatal("argumentos u herramienta distintos no comparten aprobación")
	}
}
