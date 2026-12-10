// ============================================================
// EL EXAMEN DE LOS PESOS — REBANADA 3.
//
// El viaje de ida y vuelta por el disco no puede cambiar
// ni un veredicto, y un archivo tocado no puede cargar:
// magia, versión y suma se verifican antes de construir
// pieza alguna. Lo que no cuadra, no entra.
// ============================================================

package brain

import (
	"os"
	"path/filepath"
	"testing"
)

// filaPuerta es una fila de la tabla de Esequiel con su
// acontecimiento canónico: la misma puerta de siempre.
type filaPuerta struct {
	nombre string
	ev     Evento
	clase  string
	avisa  bool
	motor  bool
}

func filasPuerta() []filaPuerta {
	return []filaPuerta{
		{"NAS funcionando normalmente",
			Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"},
			ClaseNormal, false, false},
		{"Correo recibido",
			Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de Newegg"},
			ClaseCorreo, false, false},
		{"Disco próximo al límite",
			Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 77%"},
			ClaseDiscoLimite, true, false},
		{"Servicio autorizado caído",
			Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "La Legion no responde"},
			ClaseServicioCaido, true, false},
		{"Anomalía importante",
			Evento{Tipo: "orden", Origen: "ventana", Texto: "¿qué hago con el disco de 10 TB?"},
			ClaseAnomalia, true, true},
		{"Qwen principal caído",
			Evento{Tipo: "motor", Origen: "failover", Texto: "Qwen principal caído"},
			ClaseMotorCaido, true, false},
	}
}

func transformerEnsenadoPesos() *ClasificadorTransformer {
	c := NuevoClasificadorTransformer(0.5)
	c.Aprender(corpusSemilla())
	return c
}

// TestPesosViajeDeIdaYVuelta: guardar y cargar no cambia
// ni un veredicto — clase y bits idénticos en las seis
// filas, aunque el cuerpo viaje en float32.
func TestPesosViajeDeIdaYVuelta(t *testing.T) {
	antes := transformerEnsenadoPesos()
	ruta := filepath.Join(t.TempDir(), "pesos.prim")
	if err := antes.GuardarPRIM(ruta); err != nil {
		t.Fatalf("guardar: %v", err)
	}
	despues, err := CargarPRIM(ruta)
	if err != nil {
		t.Fatalf("cargar: %v", err)
	}
	for _, f := range filasPuerta() {
		va := antes.Clasificar(f.ev)
		vd := despues.Clasificar(f.ev)
		if va.Clase != vd.Clase || va.Avisa != vd.Avisa || va.Motor != vd.Motor {
			t.Errorf("%s: el viaje cambió el veredicto: antes %+v, después %+v", f.nombre, va, vd)
		}
	}
}

// TestPesosCargadoPasaLaTabla: el clasificador que nace
// del disco, sin entrenar una sola época, pasa la tabla
// de Esequiel entera. Esto es lo que hace honesto el
// float32 del formato.
func TestPesosCargadoPasaLaTabla(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pesos.prim")
	if err := transformerEnsenadoPesos().GuardarPRIM(ruta); err != nil {
		t.Fatalf("guardar: %v", err)
	}
	cargado, err := CargarPRIM(ruta)
	if err != nil {
		t.Fatalf("cargar: %v", err)
	}
	for _, f := range filasPuerta() {
		v := cargado.Clasificar(f.ev)
		if v.Clase != f.clase || v.Avisa != f.avisa || v.Motor != f.motor {
			t.Errorf("%s: veredicto = %+v, la tabla manda clase=%s avisa=%v motor=%v",
				f.nombre, v, f.clase, f.avisa, f.motor)
		}
	}
}

// TestPesosManipulados: un archivo tocado no carga. Ni un
// byte volteado en el cuerpo, ni la magia corrupta, ni un
// papel cortado: error siempre, pánico nunca.
func TestPesosManipulados(t *testing.T) {
	dir := t.TempDir()
	sano := filepath.Join(dir, "sano.prim")
	if err := transformerEnsenadoPesos().GuardarPRIM(sano); err != nil {
		t.Fatalf("guardar: %v", err)
	}
	datos, err := os.ReadFile(sano)
	if err != nil {
		t.Fatalf("leer el sano: %v", err)
	}
	manipular := func(nombre string, tocar func([]byte) []byte) {
		ruta := filepath.Join(dir, nombre)
		if err := os.WriteFile(ruta, tocar(append([]byte(nil), datos...)), 0644); err != nil {
			t.Fatalf("escribir %s: %v", nombre, err)
		}
		if _, err := CargarPRIM(ruta); err == nil {
			t.Errorf("%s: cargó un archivo manipulado; debía dar error", nombre)
		}
	}
	manipular("volteado.prim", func(d []byte) []byte {
		d[len(d)/2] ^= 0xFF
		return d
	})
	manipular("magia.prim", func(d []byte) []byte {
		d[0] = 0x58
		return d
	})
	manipular("cortado.prim", func(d []byte) []byte {
		return d[:len(d)/2]
	})
	manipular("casi.prim", func(d []byte) []byte {
		return d[:len(d)-1]
	})
}

// TestPesosSinEntrenarNoSeGuarda: el ruido de la semilla
// no se escribe como si fuera un cerebro.
func TestPesosSinEntrenarNoSeGuarda(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vacio.prim")
	if err := NuevoClasificadorTransformer(0.5).GuardarPRIM(ruta); err == nil {
		t.Error("guardó un clasificador sin entrenar; debía dar error")
	}
}
