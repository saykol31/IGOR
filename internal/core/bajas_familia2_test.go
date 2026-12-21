package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
	"igor/internal/tools/remote"
)

// Familia 2 de las bajas (repasada 2026-12-15): substrings
// que secuestran rutas. Cada hallazgo con su frase trampa y
// la frase legítima que hoy dispara y debe seguir.

func TestLlamadaNoEsLlama(t *testing.T) {
	for _, texto := range []string{
		"¿a qué hora fue la llamada?",
		"hubo una llamada perdida",
	} {
		if nombraServicioDeLaCasa(texto) {
			t.Errorf("%q no nombra un servicio: llamada no es llama", texto)
		}
		if clave, ok := servicioNombrado(texto); ok {
			t.Errorf("%q no nombra un servicio en concreto: %q", texto, clave)
		}
	}
	for _, texto := range []string{
		"¿cómo está llama?",
		"¿cómo está llama.cpp?",
		"¿cómo está el cerebro?",
	} {
		if !nombraServicioDeLaCasa(texto) {
			t.Errorf("%q debe seguir nombrando el servicio", texto)
		}
		if clave, ok := servicioNombrado(texto); !ok || clave != "llama" {
			t.Errorf("%q debe seguir clasificando como llama: %q %v", texto, clave, ok)
		}
	}
}

func TestTipoNoEsIPDeTunel(t *testing.T) {
	for _, texto := range []string{
		"¿qué tipo de conexión usa qbittorrent?",
		"¿qué equipo corre qbittorrent?",
	} {
		if preguntaDeTunel(texto) {
			t.Errorf("%q no pregunta por la IP de salida: tipo/equipo no es ip", texto)
		}
	}
	for _, texto := range []string{
		"¿por qué ip sale qbittorrent?",
		"qué ip de salida tiene qbittorrent",
		"¿cuál es la ip de qbittorrent?",
		"¿el túnel de qbittorrent está en pie?",
	} {
		if !preguntaDeTunel(texto) {
			t.Errorf("%q debe seguir siendo del túnel", texto)
		}
	}
}

func TestCredencialNoEsRedDeCenso(t *testing.T) {
	for _, texto := range []string{
		"¿qué credencial usan los equipos conectados?",
		"¿qué equipos hay en la pared?",
	} {
		if preguntaDeCenso(texto) {
			t.Errorf("%q no pregunta por la presencia en la red", texto)
		}
	}
	for _, texto := range []string{
		"¿qué equipos están inactivos en la red?",
		"¿quién está conectado a la red?",
		"¿qué dispositivos respondieron en el último censo?",
		"¿hay equipos en las redes de la casa?",
	} {
		if !preguntaDeCenso(texto) {
			t.Errorf("%q debe seguir siendo del censo", texto)
		}
	}
}

// «Luces» no es consumo del parte: el parte es el total
// TXU de la casa y «la luz» en singular es el servicio/la
// factura («consumo de luz», «gasté de luz», los sí de
// consumo_vigente_test.go); «luces» son las luminarias o
// su compra, y responder el total de la casa a «cuánto
// gasté en luces» sería un número de otra cosa.
func TestLucesNoEsConsumo(t *testing.T) {
	for _, texto := range []string{
		"¿cuánto gasté en luces este mes?",
		"¿cuánto se gastó en luces para el patio?",
		"¿cuánto gasté en el andaluz?",
	} {
		if preguntaDeConsumo(texto) {
			t.Errorf("%q no pregunta por el consumo de la corriente", texto)
		}
	}
	for _, texto := range []string{
		"¿cuál es el consumo de luz de ayer?",
		"¿cuánto gasté de luz este ciclo?",
		"¿cuánto gasté en la luz este mes?",
	} {
		if !preguntaDeConsumo(texto) {
			t.Errorf("%q debe seguir siendo del consumo", texto)
		}
	}
}

func TestRevisaCorreoNoSecuestraRevisionCasa(t *testing.T) {
	llamadas := 0
	c := coordinadorConTablero(t, &cerebroCapturador{}, &llamadas)
	c.cfg = &Config{BaseDir: t.TempDir()}
	brazo := &brazoMentira{correoLista: []remote.CorreoResumen{{
		UID: 7, De: "Avisos <avisos@ejemplo.com>", Asunto: "aviso de prueba",
		Fecha: time.Now().Format("2006-01-02") + " 09:00", Dominio: "ejemplo.com",
	}}}
	c.brazo = brazo
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0,
		"revisa el correo y dime los remitentes de hoy")
	if err != nil {
		t.Fatal(err)
	}
	// Fallo de Esequiel, 2026-12-20: pedir los remitentes
	// de hoy ya no trae el parte entero; trae los
	// remitentes de hoy agrupados. Sigue siendo del
	// correo, no de la revisión de la casa.
	if !brazo.llamo("ListarCorreo") || resp != "Hoy te escribieron: Avisos te envió 1 correo." {
		t.Fatalf("«revisa el correo… remitentes» es del correo, no de la revisión de la casa: %q", resp)
	}
	// La revisión de la casa legítima sigue siendo suya.
	resp, err = c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "revisa la casa")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(resp, "Lo importante sin leer") {
		t.Fatalf("«revisa la casa» no es del correo: %q", resp)
	}
}

func TestLibretaNoImportantesNoClasifica(t *testing.T) {
	dir := t.TempDir()
	contenido := "# Remitentes\n\n## No importantes\n- suelto.example.com\n\n" +
		"## Importantes\n- smart-tag.net\n\n## Ruido\n- spam.example.com\n\n" +
		"## No ruido\n- vecino.example.org\n"
	if err := os.WriteFile(filepath.Join(dir, "REMITENTES.md"), []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	imp, ruido, err := clasesRemitentes(dir)
	if err != nil {
		t.Fatal(err)
	}
	if imp["suelto.example.com"] || ruido["suelto.example.com"] {
		t.Errorf("«## No importantes» no mete en importantes ni en ruido: %v %v", imp, ruido)
	}
	if imp["vecino.example.org"] || ruido["vecino.example.org"] {
		t.Errorf("«## No ruido» no mete en ruido ni en importantes: %v %v", imp, ruido)
	}
	if !imp["smart-tag.net"] || !ruido["spam.example.com"] {
		t.Errorf("las secciones legítimas deben seguir clasificando: %v %v", imp, ruido)
	}
}

// Integración: sin motor, «revisa cuántos correos» es cuenta
// de correo, no revisión de la casa.
func TestDescerebradoRevisaCuentaCorreoNoEsRevision(t *testing.T) {
	c := coordinadorDescerebrado(t)
	registro := tools.NuevoRegistro()
	for _, nombre := range []string{"discos.lista", "sistema.cpu", "sistema.ram",
		"sistema.uptime", "remoto.instantaneas", "remoto.servicios", "discos.smart"} {
		registro.DebeRegistrar(tools.HerramientaFunc{
			NombreH: nombre, DescripcionH: "sustituto", PermisoH: tools.PermisoLectura,
			Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
				return tools.Resultado{Texto: "ok"}, nil
			},
		})
	}
	c.ejecutor = planner.NuevoEjecutor(registro,
		security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()),
		c.memoria, c.log)
	texto := "revisa cuántos correos tengo"
	resp, _ := c.reflejoDescerebrado(context.Background(), Peticion{}, texto, texto)
	if !strings.Contains(resp, "307 en total") {
		t.Fatalf("cuenta de correo sin su parte: %q", resp)
	}
}
