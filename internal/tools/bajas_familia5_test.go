package tools

import (
	"strings"
	"testing"
)

// Bajas familia 5 (herramientas): un tipo de esquema que la
// validación no conoce no valida todo en silencio: rechaza con
// error que nombra el argumento y el tipo declarado, venga el
// valor que venga, y también si el argumento opcional falta
// (el esquema mismo está mal declarado).
func TestValidarTipoDesconocidoRechaza(t *testing.T) {
	for _, tipo := range []string{"fecha", "TEXTO", ""} {
		esquema := []ArgumentoSpec{{Nombre: "cuando", Tipo: tipo}}
		for _, v := range []any{"2026-12-15", 42, true, nil} {
			err := (Argumentos{"cuando": v}).Validar(esquema)
			if err == nil {
				t.Errorf("Validar aceptó el tipo desconocido %q con valor %v", tipo, v)
				continue
			}
			if !strings.Contains(err.Error(), "cuando") {
				t.Errorf("el error por tipo %q no nombra el argumento: %v", tipo, err)
			}
			if tipo != "" && !strings.Contains(err.Error(), tipo) {
				t.Errorf("el error no nombra el tipo desconocido %q: %v", tipo, err)
			}
		}
	}
	// Opcional y ausente tampoco salva un esquema mal declarado.
	esquema := []ArgumentoSpec{{Nombre: "cuando", Tipo: "fecha", Opcional: true}}
	if err := (Argumentos{}).Validar(esquema); err == nil {
		t.Error("Validar aceptó un esquema con tipo desconocido por ser opcional y faltar")
	}
	// Los tipos conocidos siguen validando lo suyo.
	sano := []ArgumentoSpec{
		{Nombre: "ruta", Tipo: ArgTexto},
		{Nombre: "veces", Tipo: ArgEntero},
		{Nombre: "forzar", Tipo: ArgLogico},
	}
	if err := (Argumentos{"ruta": "/tmp", "veces": 2, "forzar": true}).Validar(sano); err != nil {
		t.Errorf("Validar rechazó un esquema sano: %v", err)
	}
}

// Bajas familia 5: el texto requerido vacío (o solo espacios)
// no pasa como si viniera: es un argumento que falta en
// sustancia y se rechaza nombrándolo. El opcional vacío sí
// pasa: es la forma de pedir el valor por defecto.
func TestValidarTextoRequeridoVacioRechaza(t *testing.T) {
	esquema := []ArgumentoSpec{{Nombre: "ruta", Tipo: ArgTexto}}
	for _, v := range []string{"", "   ", "\t\n"} {
		err := (Argumentos{"ruta": v}).Validar(esquema)
		if err == nil {
			t.Errorf("Validar aceptó el texto requerido vacío %q", v)
			continue
		}
		if !strings.Contains(err.Error(), "ruta") {
			t.Errorf("el error por texto vacío no nombra el argumento: %v", err)
		}
	}
	if err := (Argumentos{"ruta": " /tmp "}).Validar(esquema); err != nil {
		t.Errorf("Validar rechazó un texto requerido con contenido: %v", err)
	}
	opcional := []ArgumentoSpec{{Nombre: "buzon", Tipo: ArgTexto, Opcional: true}}
	for _, v := range []string{"", "   "} {
		if err := (Argumentos{"buzon": v}).Validar(opcional); err != nil {
			t.Errorf("Validar rechazó el texto opcional vacío %q: %v", v, err)
		}
	}
}

// Bajas familia 5: un permiso desconocido o negativo no es
// lectura libre: necesita aprobación (denegar por defecto),
// igual que escritura y destructivo. Solo la lectura conocida
// es libre.
func TestPermisoDesconocidoNecesitaAprobacion(t *testing.T) {
	for _, p := range []Permiso{Permiso(-1), Permiso(-100), Permiso(3), Permiso(99)} {
		if !p.NecesitaAprobacion() {
			t.Errorf("Permiso(%d).NecesitaAprobacion() = false: tratado como lectura libre", int(p))
		}
		if p.String() != "desconocido" {
			t.Errorf("Permiso(%d).String() = %q, debió ser «desconocido»", int(p), p.String())
		}
	}
	if PermisoLectura.NecesitaAprobacion() {
		t.Error("la lectura conocida no debe necesitar aprobación")
	}
	for _, p := range []Permiso{PermisoEscritura, PermisoDestructivo} {
		if !p.NecesitaAprobacion() {
			t.Errorf("%s debe necesitar aprobación", p)
		}
	}
}
