package remote

import (
	"context"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// Repasada alta 1: por herramienta tampoco se salta la
// puerta del correo: identidad de la casa para leer y
// fallo por lote citado para marcar/archivar.
func TestHerramientasCorreoExigenPuerta(t *testing.T) {
	r := tools.NuevoRegistro()
	(&Brazo{}).Registrar(r)
	ctx := context.Background()
	for _, nombre := range []string{"remoto.correo_listar", "remoto.correo_leer", "remoto.correo_marcar", "remoto.correo_archivar"} {
		args := tools.Argumentos{"buzon": "ezekiel", "uid": 7, "uids": "7", "autorizacion": "fallo por lote"}
		if _, err := r.Ejecutar(ctx, nombre, args); err == nil || !strings.Contains(err.Error(), "identidad") {
			t.Errorf("%s sin identidad: %v", nombre, err)
		}
		sistema := tools.ConPeticion(ctx, contrato.Peticion{Quien: contrato.QuienSistema})
		if _, err := r.Ejecutar(sistema, nombre, args); err == nil || !strings.Contains(err.Error(), "identidad") {
			t.Errorf("%s con sistema: %v", nombre, err)
		}
	}
	// Con identidad pero sin fallo citado, escribir no corre
	// ni llega al brazo (el error es de puerta, no de SSH).
	dueno := tools.ConPeticion(ctx, contrato.Peticion{Quien: contrato.QuienEsequiel})
	for _, nombre := range []string{"remoto.correo_marcar", "remoto.correo_archivar"} {
		if _, err := r.Ejecutar(dueno, nombre, tools.Argumentos{"uids": "7"}); err == nil || !strings.Contains(err.Error(), "autorizacion") {
			t.Errorf("%s sin autorizacion en esquema: %v", nombre, err)
		}
		// Autorización en blanco: la validación de esquema (bajas
		// familia 5) la rechaza antes de la puerta; en ningún
		// caso llega al brazo.
		if _, err := r.Ejecutar(dueno, nombre, tools.Argumentos{"uids": "7", "autorizacion": "  "}); err == nil || !(strings.Contains(err.Error(), "fallo por lote") || strings.Contains(err.Error(), "no puede venir vacío")) {
			t.Errorf("%s con autorizacion vacía: %v", nombre, err)
		}
	}
}
