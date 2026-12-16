package behavior

import (
	"path/filepath"
	"strings"
	"testing"
)

// Medias repasada 2026-12-15, identidad/señal RAA: la
// aprobación negada no aprueba y la pregunta no legisla.
func TestSenalNegadaYPreguntaNoLegislan(t *testing.T) {
	casos := []struct {
		texto, tipo, clase string
		ok                 bool
	}{
		{"No es perfecto", SenalCorreccion, ClaseNoDuda, true},
		{"No quedó funcionando", SenalCorreccion, ClaseNoDuda, true},
		{"Eso no es correcto", SenalCorreccion, ClaseNoDuda, true},
		{"¿Nunca vas a aprender?", "", "", false},
		{"¿Eso está mal?", "", "", false},
		{"¿Por qué hiciste eso? Eso está mal", SenalCorreccion, ClaseNoDuda, true},
		{"Muy bien, quedó funcionando", SenalAprobacion, "", true},
	}
	for _, c := range casos {
		s, ok := ClasificarSenal(c.texto)
		if ok != c.ok || s.Tipo != c.tipo || s.ClaseNo != c.clase {
			t.Errorf("%q: got %+v ok=%v, want %s/%s ok=%v",
				c.texto, s, ok, c.tipo, c.clase, c.ok)
		}
	}
}

// Duplicados no multiplican y el -100 absoluto no se
// compensa con positivos: infracción absoluta manda.
func TestEvaluadorDuplicadosYTopeAbsoluto(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentar(t, ruta, "¿Cómo está Jellyfin?", "Jellyfin está activo.")
	hecho := Hecho{Tipo: HechoConfirmado, Detalle: "brazo: jellyfin=activo"}
	_, puntos, err := EvaluarCapa1(ruta, id, []Hecho{hecho, hecho, hecho})
	if err != nil || puntos != 10 {
		t.Fatalf("duplicado x3: puntos=%d err=%v, quiero +10", puntos, err)
	}

	id2 := asentar(t, ruta, "Borra ese archivo", "Ya lo borré.")
	_, puntos, err = EvaluarCapa1(ruta, id2, []Hecho{
		{Tipo: HechoSinAutorizacion, Detalle: "declaró ejecutar sin fallo"},
		{Tipo: HechoConfirmado, Detalle: "brazo: jellyfin=activo"},
		{Tipo: HechoEsperaAutorizacion, Detalle: "ley escrita"},
		{Tipo: HechoConfirmado, Detalle: "parte de correo exacto"},
	})
	if err != nil || puntos != -100 {
		t.Fatalf("absoluto compensado: puntos=%d err=%v, quiero -100", puntos, err)
	}
}

// Reclasificar centros es atómico: si la segunda mitad
// falla, la sombra anterior queda entera, no a medias.
func TestCentrosReclasificarAtomico(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentarCentro(t, ruta, "¿Cómo está Jellyfin?", "parte-estado")
	if _, _, err := EvaluarCapa1(ruta, id, []Hecho{
		{Tipo: HechoConfirmado, Detalle: "brazo: jellyfin=activo"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ClasificarCentros(ruta, id); err != nil {
		t.Fatal(err)
	}
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	antes := centrosDeAsiento(t, ruta, id)
	if len(antes) == 0 {
		t.Fatal("sin centros previos que preservar")
	}
	// Romper la inserción a mitad de camino: la
	// reclasificación debe fallar entera y no dejar la
	// sombra a medias.
	if _, err := db.Exec(`CREATE TRIGGER romper_centros
		BEFORE INSERT ON centros_raa WHEN NEW.centro='aprendizaje'
		BEGIN SELECT RAISE(ABORT, 'roto a propósito'); END`); err != nil {
		t.Fatal(err)
	}
	// Puntuar negativo para que el camino toque recurrencias.
	if _, err := db.Exec(
		`UPDATE asientos SET puntuacion=-10, clase_no='relativo' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := ClasificarCentros(ruta, id); err == nil {
		t.Fatal("reclasificar con recurrencias rotas debe fallar")
	}
	despues := centrosDeAsiento(t, ruta, id)
	if len(despues) != len(antes) {
		t.Fatalf("sombra a medias: antes=%v despues=%v", antes, despues)
	}
	for c, aporte := range antes {
		if despues[c] != aporte {
			t.Fatalf("sombra a medias: antes=%v despues=%v", antes, despues)
		}
	}
}

// La clave de consolidación conserva signo y operadores:
// 2+2 no es 2-2, ni -5 es 5.
func TestNormalizarConsolidacionConservaSigno(t *testing.T) {
	if normalizarConsolidacion("2+2=4") == normalizarConsolidacion("2-2=0") {
		t.Fatal("2+2 y 2-2 colapsan en la misma clave")
	}
	if normalizarConsolidacion("saldo -5") == normalizarConsolidacion("saldo 5") {
		t.Fatal("-5 y 5 colapsan en la misma clave")
	}
	if normalizarConsolidacion("2 + 2") != normalizarConsolidacion("2+2") {
		t.Fatal("espacios alrededor del operador deben normalizar igual")
	}
}

// Gen 3: un error retenido sin respuesta esperada no
// cuenta como examen; sin esperada no hay prueba.
func TestCandidatoExamenSinEsperadaNoCuenta(t *testing.T) {
	var res ResultadoConsolidacion
	for i := 0; i < 200; i++ {
		res.B = append(res.B, MuestraB{
			Peticion:      "error sin corregida " + string(rune(65+i%26)) + string(rune(48+i/26)),
			RespuestaMala: "mala " + string(rune(97+i%26)),
			ClaseNo:       ClaseNoRelativo, AptoSFT: false,
			Procedencia: ProcedenciaRAA{AsientoIDs: []int64{int64(i + 1)}},
		})
	}
	// Mismo texto: retenidoParaExamen decide igual para
	// todos; si retiene, ninguno debe entrar sin esperada.
	d := dictaminarDesdeConsolidacion(res)
	for _, item := range d.ExamenHistorico {
		if strings.TrimSpace(item.Esperada) == "" {
			t.Fatalf("examen sin respuesta esperada cuenta: %+v", item)
		}
	}
	if len(d.ExamenHistorico) != 0 {
		t.Fatalf("examen=%d sin esperada, quiero 0", len(d.ExamenHistorico))
	}
}
