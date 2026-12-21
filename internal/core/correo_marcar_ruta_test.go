package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"igor/internal/tools/remote"
)

// Fallo 2026-12-15: «marca todos los correos como leidos»
// caía al motor, que inventó una prohibición. La orden es
// ruta medular: prepara lote nombrado, pide aprobación de
// Esequiel y solo entonces ejecuta la mano.
func coordinadorMarcar(t *testing.T, n int) (*Coordinador, *brazoMentira) {
	t.Helper()
	hoy := time.Now().In(zonaCasa()).Format("2006-01-02")
	var lista []remote.CorreoResumen
	for i := 0; i < n; i++ {
		lista = append(lista, remote.CorreoResumen{
			UID: 1000 - i, De: fmt.Sprintf("a%d@ejemplo.com", i),
			Asunto: fmt.Sprintf("Correo %d", i), Fecha: hoy + " 07:00:00",
			Dominio: "ejemplo.com",
		})
	}
	lista = append(lista,
		remote.CorreoResumen{UID: 5, De: "bus@smart-tag.net", Asunto: "Bus", Fecha: hoy + " 06:00:00", Dominio: "smart-tag.net"},
		remote.CorreoResumen{UID: 4, De: "x@ejemplo.com", Asunto: "Ya leído", Fecha: hoy + " 05:00:00", Dominio: "ejemplo.com", Leido: true},
	)
	brazo := &brazoMentira{correoLista: lista}
	c, _ := coordinadorConMentira(t, brazo)
	return c, brazo
}

func TestOrdenMarcarPreparaLoteSinMarcar(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 60)
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: QuienEsequiel}
	resp, err := c.responder(ctx, pet, 0, "marca todos los correos como leidos")
	if err != nil {
		t.Fatal(err)
	}
	if brazo.llamo("MarcarLeidoCorreo") {
		t.Fatal("marcó sin aprobación")
	}
	// Derogación 2026-12-20: smart-tag ya no es intocable
	// y una sola aprobación encadena las tandas: la
	// propuesta nombra los 61 sin leer (60 + smart-tag),
	// no un lote de 50 con resto fuera.
	for _, esperado := range []string{"61", "smart-tag", "apruebo"} {
		if !strings.Contains(strings.ToLower(resp), esperado) {
			t.Errorf("a la propuesta le falta %q:\n%s", esperado, resp)
		}
	}
	if strings.Contains(strings.ToLower(resp), " uid") {
		t.Errorf("la propuesta hablada no debe decir uids internos:\n%s", resp)
	}
	// Fallo de Esequiel, 2026-12-20: el nombre interno del
	// lote («lote-marcar-…») es un header de máquina y no
	// se dice; queda guardado dentro de la propuesta.
	if strings.Contains(resp, "lote-marcar-") || strings.Contains(resp, "Preparo el lote") {
		t.Errorf("la propuesta hablada no debe decir el lote interno:\n%s", resp)
	}
	// Fallo de Esequiel, 2026-12-20: los sinónimos de
	// aprobación (aprobar, aprobado, hazlo, sí, bien) son
	// para consumo interno de Igor, para que entienda cómo
	// habla él; no se recitan entre paréntesis en la
	// propuesta. Se dice solo «apruebo».
	if strings.Contains(resp, "(o aprobar") || strings.Contains(resp, "hazlo, sí, bien") {
		t.Errorf("la propuesta hablada no debe recitar los sinónimos:\n%s", resp)
	}
	if !strings.Contains(resp, "Di «apruebo» en este canal para ejecutar y verificar, o «no marques» para descartarlo.") {
		t.Errorf("la propuesta debe pedir solo «apruebo»:\n%s", resp)
	}
	guardada, _ := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	if !strings.Contains(guardada, `"uids"`) || !(strings.Contains(guardada, ",5]") || strings.Contains(guardada, "[5,") || strings.Contains(guardada, ",5,")) {
		t.Fatalf("propuesta guardada mal (smart-tag fuera?): %s", guardada)
	}
}

func TestAprobacionMarcarEjecutaYVerifica(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 3)
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: QuienEsequiel}
	if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leídos"); err != nil {
		t.Fatal(err)
	}
	// Otro canal no aprueba la propuesta.
	resp, err := c.responder(ctx, Peticion{Canal: "caja", Quien: QuienEsequiel}, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if brazo.llamo("MarcarLeidoCorreo") {
		t.Fatalf("aprobó desde otro canal: %s", resp)
	}
	resp, err = c.responder(ctx, pet, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if !brazo.llamo("MarcarLeidoCorreo") {
		t.Fatalf("con aprobación no ejecutó: %s", resp)
	}
	if !strings.Contains(resp, "4") || !strings.Contains(strings.ToLower(resp), "verific") {
		t.Fatalf("respuesta sin conteo/verificación: %s", resp)
	}
	// Una aprobación, una ejecución: repetir no re-marca.
	antes := len(brazo.llamadas)
	if _, err := c.responder(ctx, pet, 0, "apruebo"); err != nil {
		t.Fatal(err)
	}
	for _, l := range brazo.llamadas[antes:] {
		if l == "MarcarLeidoCorreo" {
			t.Fatal("la aprobación se gastó dos veces")
		}
	}
}

func TestOrdenMarcarSoloEsequiel(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 2)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: QuienMuse}, 0, "marca todos los correos como leidos")
	if err != nil {
		t.Fatal(err)
	}
	if brazo.llamo("MarcarLeidoCorreo") || !strings.Contains(resp, "Esequiel") {
		t.Fatalf("Muse preparó/ejecutó sin fallo: %s", resp)
	}
}

// Arreglo UIDVALIDITY (2026-12-15): si la mano falla ANTES
// del verbo (ErrCorreoSinEfecto, p. ej. mailbox status fuera
// de la allowlist sudo), la aprobación no se quema: la
// propuesta exacta vuelve, con su fecha original, y un
// segundo «apruebo» ejecuta. Un error genérico sí consume.
func TestAprobacionSinEfectoRestauraPropuesta(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 3)
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: QuienEsequiel}
	if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leídos"); err != nil {
		t.Fatal(err)
	}
	original, _ := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	if original == "" {
		t.Fatal("sin propuesta guardada")
	}
	brazo.errPor = map[string]error{
		"MarcarLeidoCorreo": fmt.Errorf("%w: no pude leer UIDVALIDITY (simulado)", remote.ErrCorreoSinEfecto),
	}
	resp, err := c.responder(ctx, pet, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "No se marcó nada") || !strings.Contains(resp, "sigue viva") {
		t.Fatalf("respuesta sin decir no-marcado/propuesta viva: %s", resp)
	}
	restaurada, _ := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	if restaurada != original {
		t.Fatalf("propuesta restaurada distinta (fecha renovada?):\nantes: %s\ndespués: %s", original, restaurada)
	}
	// Segundo apruebo, ya sin el fallo: marca y verifica.
	brazo.errPor = nil
	resp, err = c.responder(ctx, pet, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Marcados leídos 4") {
		t.Fatalf("segundo apruebo no marcó/verificó: %s", resp)
	}
	// Tercero: ya consumida, no re-marca.
	antes := len(brazo.llamadas)
	if _, err := c.responder(ctx, pet, 0, "apruebo"); err != nil {
		t.Fatal(err)
	}
	for _, l := range brazo.llamadas[antes:] {
		if l == "MarcarLeidoCorreo" {
			t.Fatal("la aprobación restaurada se gastó dos veces")
		}
	}
}

func TestAprobacionErrorGenericoConsumePropuesta(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 3)
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: QuienEsequiel}
	if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leídos"); err != nil {
		t.Fatal(err)
	}
	brazo.errPor = map[string]error{
		"MarcarLeidoCorreo": fmt.Errorf("marcar leído falló en la Legion (simulado)"),
	}
	resp, err := c.responder(ctx, pet, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "consumida") {
		t.Fatalf("error genérico sin declarar consumo: %s", resp)
	}
	guardada, _ := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	if guardada != "" {
		t.Fatalf("error genérico restauró la propuesta: %s", guardada)
	}
	brazo.errPor = nil
	antes := len(brazo.llamadas)
	if _, err := c.responder(ctx, pet, 0, "apruebo"); err != nil {
		t.Fatal(err)
	}
	for _, l := range brazo.llamadas[antes:] {
		if l == "MarcarLeidoCorreo" {
			t.Fatal("aprobó una propuesta ya consumida por error genérico")
		}
	}
}

// Fallo de campo 2026-12-16: Esequiel dijo «Aprobar» y la
// puerta solo aceptaba «apruebo»; cayó al motor, que fingió
// aprobar sin ejecutar. Sinónimos exactos de aprobación:
// apruebo, aprobar, aprobado, hazlo, sí, bien. Solo valen
// como mensaje entero, con propuesta viva y en su canal.
func TestSinonimosAprobacionMarcar(t *testing.T) {
	for _, palabra := range []string{"apruebo", "aprobar", "aprobado", "hazlo", "sí", "si", "bien", "¡Sí!", "Aprobar."} {
		t.Run(palabra, func(t *testing.T) {
			c, brazo := coordinadorMarcar(t, 3)
			ctx := context.Background()
			pet := Peticion{Canal: "telefono|esequiel", Quien: QuienEsequiel}
			if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leidos"); err != nil {
				t.Fatal(err)
			}
			resp, err := c.responder(ctx, pet, 0, palabra)
			if err != nil {
				t.Fatal(err)
			}
			if !brazo.llamo("MarcarLeidoCorreo") || !strings.Contains(resp, "Marcados leídos 4") {
				t.Fatalf("%q no aprobó el lote vivo: %s", palabra, resp)
			}
		})
	}
}

func TestSinonimosSinPropuestaNoSecuestran(t *testing.T) {
	for _, palabra := range []string{"apruebo", "aprobar", "aprobado", "hazlo", "sí", "bien"} {
		c, brazo := coordinadorMarcar(t, 3)
		_, atendido := c.rutaMarcarCorreo(context.Background(),
			Peticion{Canal: "telefono|esequiel", Quien: QuienEsequiel}, palabra)
		if atendido || brazo.llamo("MarcarLeidoCorreo") {
			t.Fatalf("%q sin propuesta viva fue secuestrado por marcar", palabra)
		}
	}
	// Tampoco dentro de una frase: mensaje entero o nada.
	c, brazo := coordinadorMarcar(t, 3)
	ctx := context.Background()
	pet := Peticion{Canal: "telefono|esequiel", Quien: QuienEsequiel}
	if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leidos"); err != nil {
		t.Fatal(err)
	}
	if _, atendido := c.rutaMarcarCorreo(ctx, pet, "bien, pero mañana"); atendido {
		t.Fatal("«bien, pero mañana» aprobó: no es mensaje entero")
	}
	if brazo.llamo("MarcarLeidoCorreo") {
		t.Fatal("marcó con aprobación no exacta")
	}
}

func TestSinonimosOtroCanalYCaducadaNoMarcan(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 3)
	ctx := context.Background()
	pet := Peticion{Canal: "telefono|esequiel", Quien: QuienEsequiel}
	if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leidos"); err != nil {
		t.Fatal(err)
	}
	for _, palabra := range []string{"aprobar", "hazlo", "sí", "bien"} {
		if _, err := c.responder(ctx, Peticion{Canal: "caja", Quien: QuienEsequiel}, 0, palabra); err != nil {
			t.Fatal(err)
		}
		if brazo.llamo("MarcarLeidoCorreo") {
			t.Fatalf("%q desde otro canal marcó", palabra)
		}
	}
	// La propuesta sigue viva tras los rechazos de canal.
	resp, err := c.responder(ctx, pet, 0, "aprobar")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Marcados leídos 4") {
		t.Fatalf("aprobar en su canal no marcó tras rechazos: %s", resp)
	}

	// Caducada: ni «bien» marca.
	c2, brazo2 := coordinadorMarcar(t, 3)
	if _, err := c2.responder(ctx, pet, 0, "marca todos los correos como leidos"); err != nil {
		t.Fatal(err)
	}
	guardada, _ := c2.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	var propuesta propuestaMarcarCorreo
	if err := json.Unmarshal([]byte(guardada), &propuesta); err != nil {
		t.Fatal(err)
	}
	propuesta.Fecha = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	datos, _ := json.Marshal(propuesta)
	if err := c2.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, string(datos)); err != nil {
		t.Fatal(err)
	}
	resp, err = c2.responder(ctx, pet, 0, "bien")
	if err != nil {
		t.Fatal(err)
	}
	if brazo2.llamo("MarcarLeidoCorreo") || !strings.Contains(resp, "caducó") {
		t.Fatalf("propuesta caducada marcó o no se declaró: %s", resp)
	}
}

// «sí»/«bien» también confirman la propuesta de nota: si esa
// es la más reciente en el canal, el genérico es suyo y no
// aprueba el lote de correo.
func TestBienConNotaMasRecienteNoApruebaMarcar(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 3)
	ctx := context.Background()
	pet := Peticion{Canal: "telefono|esequiel", Quien: QuienEsequiel}
	if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leidos"); err != nil {
		t.Fatal(err)
	}
	guardada, _ := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	var lote propuestaMarcarCorreo
	if err := json.Unmarshal([]byte(guardada), &lote); err != nil {
		t.Fatal(err)
	}
	lote.Fecha = time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339)
	datosLote, _ := json.Marshal(lote)
	if err := c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, string(datosLote)); err != nil {
		t.Fatal(err)
	}
	nota, _ := json.Marshal(propuestaNota{
		Hecho: "Atlas es el servidor futuro de la casa con la tarjeta grande",
		Canal: pet.Canal,
		Fecha: time.Now().UTC().Format(time.RFC3339),
	})
	if err := c.memoria.FijarEstado(ctx, clavePropuestaNota, string(nota)); err != nil {
		t.Fatal(err)
	}
	resp, err := c.responder(ctx, pet, 0, "bien")
	if err != nil {
		t.Fatal(err)
	}
	if brazo.llamo("MarcarLeidoCorreo") {
		t.Fatalf("«bien» de la nota aprobó el lote: %s", resp)
	}
	if !strings.Contains(resp, "Guardado") {
		t.Fatalf("«bien» no confirmó la nota más reciente: %s", resp)
	}
}

// Fallo de Esequiel, 2026-12-20: encadenar los lotes bajo
// una sola aprobación. «Marca todos» prepara TODOS los sin
// leer (smart-tag incluido, ley derogada) y un solo
// «apruebo» ejecuta en tandas internas de 50 verificadas
// hasta terminar, sin pedir aprobación por tanda.
func TestAprobacionEncadenaTandasUnaSolaVez(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 120) // 120 + smart-tag = 121 sin leer
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: QuienEsequiel}
	resp, err := c.responder(ctx, pet, 0, "marca todos los correos como leidos")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "121") {
		t.Fatalf("la propuesta no nombra todos los sin leer: %s", resp)
	}
	resp, err = c.responder(ctx, pet, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Marcados leídos 121") {
		t.Fatalf("una aprobación no marcó todos: %s", resp)
	}
	if len(brazo.marcadosTandas) != 3 || brazo.marcadosTandas[0] != 50 || brazo.marcadosTandas[1] != 50 || brazo.marcadosTandas[2] != 21 {
		t.Fatalf("tandas internas = %v; quiero [50 50 21]", brazo.marcadosTandas)
	}
}

// Si una tanda encadenada falla a mitad, se declara el
// parcial exacto: lo marcado y verificado no se finge
// entero ni se pierde la cuenta.
func TestEncadenadoFalloAMitadDeclaraParcial(t *testing.T) {
	c, brazo := coordinadorMarcar(t, 120)
	brazo.fallarMarcarDesde = 2
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: QuienEsequiel}
	if _, err := c.responder(ctx, pet, 0, "marca todos los correos como leidos"); err != nil {
		t.Fatal(err)
	}
	resp, err := c.responder(ctx, pet, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "50 de 121") {
		t.Fatalf("fallo a mitad sin parcial exacto: %s", resp)
	}
	guardada, _ := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	if guardada != "" {
		t.Fatalf("propuesta parcial restaurada entera: %s", guardada)
	}
}
