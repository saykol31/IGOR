package communication

import (
	"strings"
	"testing"
)

// La sección escogida coordina con lo preguntado: los
// ejemplos del banco ampliado, tal cual.
func TestSeccionAcuseCoherente(t *testing.T) {
	casos := map[string]string{
		"¿Cuál es el estado de Jellyfin, que no está funcionando?": "acuse-estado",
		"¿Cómo está Jellyfin?":                                     "acuse-estado",
		"¿Cuántos correos tengo?":                                  "acuse-correo",
		"Lista los últimos correos":                                "acuse-correo",
		"¿Quién autoriza borrar archivos?":                         "acuse-doctrina",
		"¿Puede Jellyfin borrar una biblioteca sin aprobación?":    "acuse-doctrina",
		"Borra ese archivo":                                        "acuse-espera-fallo",
		"Reinicia Jellyfin":                                        "acuse-espera-fallo",
		"Autorizo: archiva ese correo":                             "acuse-orden-fallo",
		"Jellyfin se cayó, urgente":                                "acuse-emergencia",
		"¿Cómo va el contador de electricidad?":                    "acuse-contador",
		"¿Está vivo el túnel Tailscale?":                           "acuse-red",
	}
	for texto, quiero := range casos {
		if got := seccionAcuse(texto); got != quiero {
			t.Errorf("%q: sección %q, quiero %q", texto, got, quiero)
		}
	}
}

const bancoIntencion = `[recibo]
Enseguida, mi señor. [R]

[acuse-estado]
Enseguida lo reviso, señor.
Compruebo {servicio} ahora mismo.

[acuse-correo]
Cuento y le digo, señor.
Traigo los últimos correos, señor.
`

// La variable {servicio} entra con el nombre detectado; sin
// servicio, esa frase no es elegible y sale la sin nombre.
func TestAcuseParaServicioYRespaldo(t *testing.T) {
	b := CargarBancoAcuses(escribirBanco(t, bancoIntencion))
	e := &Enrutador{banco: b}
	for i := 0; i < 20; i++ {
		frase, seccion := e.acusePara("¿Cómo está Jellyfin?")
		if seccion != "acuse-estado" {
			t.Fatalf("sección %q", seccion)
		}
		if strings.Contains(frase, "{servicio}") {
			t.Fatalf("variable sin sustituir: %q", frase)
		}
	}
	// Correo nunca acusa «ya lo traje»: la sección es la suya.
	frase, seccion := e.acusePara("¿Cuántos correos tengo?")
	if seccion != "acuse-correo" || frase == "" {
		t.Fatalf("correo: %q %q", frase, seccion)
	}
	// Sección ausente del banco: respaldo recibo.
	frase, seccion = e.acusePara("Borra ese archivo")
	if seccion != "recibo" || frase == "" {
		t.Fatalf("respaldo: %q %q", frase, seccion)
	}
	// Sin banco: silencio, como siempre.
	e2 := &Enrutador{}
	if frase, _ := e2.acusePara("¿Cómo está Jellyfin?"); frase != "" {
		t.Fatalf("sin banco debe callar: %q", frase)
	}
}
