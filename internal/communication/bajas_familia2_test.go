package communication

import (
	"strings"
	"testing"
	"time"
)

// Bajas familia 2 (2026-12-15): substrings que secuestran
// rutas. «cuidado» contiene uid y un msi incrustado en otra
// palabra no nombra la MSI (transmisible lleva smi, no msi:
// queda de guarda); la palabra completa legítima sigue
// contando.
func TestAcusePalabraCompletaUidYMsi(t *testing.T) {
	if got := seccionAcuse("¿Cómo está el servidor? Cuidado con el cable"); got != "acuse-estado" {
		t.Errorf("cuidado secuestró permisos por el uid de dentro: %q", got)
	}
	for _, texto := range []string{
		"¿Cuál es el uid de ese usuario?",
		"Revisa el gid y la acl de esa carpeta",
	} {
		if got := seccionAcuse(texto); got != "acuse-permisos" {
			t.Errorf("%q: sección %q, quiero acuse-permisos", texto, got)
		}
	}
	if got := servicioDeAcuse("ese archivo es transmisible"); got != "" {
		t.Errorf("transmisible secuestró el servicio: %q", got)
	}
	if got := servicioDeAcuse("trae hamsi para la cena"); got != "" {
		t.Errorf("msi incrustado secuestró el servicio: %q", got)
	}
	if got := servicioDeAcuse("un legionario de la historia"); got != "" {
		t.Errorf("legionario secuestró el servicio: %q", got)
	}
	if got := servicioDeAcuse("revisa la msi, por favor"); got != "la MSI" {
		t.Errorf("la MSI legítima: servicio %q", got)
	}
	if got := servicioDeAcuse("¿cómo está jellyfin?"); got != "Jellyfin" {
		t.Errorf("Jellyfin legítimo: servicio %q", got)
	}
}

// «No autorizo» no es fallo: la negación manda sobre la
// palabra autorizo que lleva dentro, y desautorizar tampoco
// acusa ejecución. El fallo dicho en positivo sigue igual.
func TestAcuseNoAutorizoNoEsFallo(t *testing.T) {
	for _, texto := range []string{
		"Borra ese archivo, no autorizo todavía",
		"No autorizo: borra ese archivo",
		"Desautorizo: borra ese archivo",
		"Borra ese archivo, no tienes mi fallo",
		"Borra ese archivo, no está autorizado",
	} {
		if got := seccionAcuse(texto); got != "acuse-espera-fallo" {
			t.Errorf("%q: sección %q, quiero acuse-espera-fallo", texto, got)
		}
	}
	if got := seccionAcuse("Autorizo: borra ese archivo"); got != "acuse-orden-fallo" {
		t.Errorf("fallo positivo: sección %q, quiero acuse-orden-fallo", got)
	}
}

// La banda horaria es metadato y no se pronuncia: una banda
// inválida o malformada no puede salir dicha, y la frase con
// banda rota no queda elegible a cualquier hora. La banda
// válida sigue acotando como siempre.
func TestBancoBandaInvalidaNoSePronuncia(t *testing.T) {
	banco := "[recibo]\n" +
		"Frase sana.\n" +
		"Frase con banda rota. [h:25-99]\n" +
		"Frase con banda malformada. [h:5-120] [L]\n" +
		"\n[saludo]\n" +
		"Buenos días, señor. [h:5-12] [L]\n"
	b := CargarBancoAcuses(escribirBanco(t, banco))
	if b == nil {
		t.Fatal("el banco debe cargar")
	}
	if b.Total() != 2 {
		t.Fatalf("solo la frase sana y el saludo válido: total %d", b.Total())
	}
	for i := 0; i < 20; i++ {
		frase := b.Decir("recibo")
		if frase != "Frase sana." || strings.Contains(frase, "[h:") {
			t.Fatalf("recibo pronunció metadato o frase rota: %q", frase)
		}
	}
	b.ahora = func() time.Time { return time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local) }
	if frase := b.Decir("saludo"); frase != "Buenos días, señor." {
		t.Fatalf("banda válida dentro de hora: %q", frase)
	}
	b.ahora = func() time.Time { return time.Date(2026, 1, 1, 20, 0, 0, 0, time.Local) }
	if frase := b.Decir("saludo"); frase != "" {
		t.Fatalf("banda válida fuera de hora debe callar: %q", frase)
	}
}

// Un BOM al principio del archivo no mata la primera
// sección del banco.
func TestBancoConBOMNoPierdePrimeraSeccion(t *testing.T) {
	banco := "\ufeff[recibo]\nEnseguida, señor.\n\n[peligro]\nCuidado, señor.\n"
	b := CargarBancoAcuses(escribirBanco(t, banco))
	if b == nil {
		t.Fatal("el banco con BOM debe cargar")
	}
	if b.Total() != 2 {
		t.Fatalf("las dos secciones con BOM: total %d", b.Total())
	}
	if frase := b.Decir("recibo"); frase != "Enseguida, señor." {
		t.Fatalf("primera sección tras BOM: %q", frase)
	}
}
