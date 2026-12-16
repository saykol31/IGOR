package security

import (
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// Rebanada 4 de medias de la repasada (brain/security,
// 2026-12-15): la aprobación expresa de escritura se consume
// aunque la petición también traiga la bandera — doble vía
// no es doble ejecución.
func TestEscrituraDobleViaConsumeExpresa(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	h := herramientaDePrueba(tools.PermisoEscritura)
	ap.Conceder("prueba.herramienta", "lote-1", "una sola vez")

	// Consultar en seco no gasta.
	if v := p.Consultar(contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}, h, "lote-1"); !v.Permitido {
		t.Fatal("consultar con doble vía debe permitir en seco")
	}
	if n := p.AprobacionesDisponibles("prueba.herramienta", "lote-1", contrato.QuienEsequiel); n != 1 {
		t.Fatalf("consultar gastó la expresa: quedan %d", n)
	}
	// Ejecutar con bandera Y expresa: pasa y la expresa se gasta.
	if v := p.Autorizar(contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}, h, "lote-1"); !v.Permitido {
		t.Fatal("la primera ejecución con doble vía debe pasar")
	}
	if n := p.AprobacionesDisponibles("prueba.herramienta", "lote-1", contrato.QuienEsequiel); n != 0 {
		t.Fatalf("la expresa sobrevivió a la doble vía: quedan %d", n)
	}
	// Sin bandera ya no hay expresa que valga.
	if v := p.Autorizar(contrato.Peticion{Quien: contrato.QuienEsequiel}, h, "lote-1"); v.Permitido {
		t.Fatal("la segunda ejecución sin bandera pasó con la expresa ya gastada")
	}
}

// El registro purga las caducadas: el TTL caduca la vigencia
// y también la retención; el histórico no crece sin cota.
func TestRegistroPurgaCaducadas(t *testing.T) {
	ap := NuevasAprobaciones()
	ahora := time.Now()
	ap.solicitudes["vieja"] = &Solicitud{ID: "vieja", Herramienta: "x", Destinatario: "esequiel",
		Concedida: ahora.Add(-time.Hour), Expira: ahora.Add(-time.Minute)}
	ap.solicitudes["consumida-vieja"] = &Solicitud{ID: "consumida-vieja", Herramienta: "x",
		Destinatario: "esequiel", Consumida: true,
		Concedida: ahora.Add(-time.Hour), Expira: ahora.Add(-time.Minute)}
	ap.Conceder("prueba.herramienta", "lote-2", "viva")
	if len(ap.solicitudes) != 1 {
		t.Fatalf("el registro retiene %d solicitudes, esperaba solo la viva", len(ap.solicitudes))
	}
}

// Un ID repetido — colisión del azar o rand que falla —
// nunca sobrescribe una aprobación viva.
func TestIDRepetidoNoSobrescribe(t *testing.T) {
	original := generarID
	generarID = func() string { return "repetido" }
	defer func() { generarID = original }()
	ap := NuevasAprobaciones()
	una := ap.Conceder("prueba.herramienta", "lote-1", "primera")
	otra := ap.Conceder("prueba.herramienta", "lote-2", "segunda")
	if una.ID == otra.ID {
		t.Fatalf("dos concesiones con el mismo ID %q", una.ID)
	}
	if len(ap.solicitudes) != 2 || len(ap.Pendientes()) != 2 {
		t.Fatalf("una aprobación pisó a la otra: %d en el registro", len(ap.solicitudes))
	}
}
