package behavior

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func asentarCentro(t *testing.T, ruta, pregunta, clase string) int64 {
	t.Helper()
	id, err := AnotarConID(ruta, Asiento{
		Canal: "api", Quien: "esequiel", Pregunta: pregunta,
		Respuesta: "respuesta", ClaseIntencion: clase, Confianza: 0.9,
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func centrosDeAsiento(t *testing.T, ruta string, id int64) map[string]int {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(
		"SELECT centro, aporte FROM centros_raa WHERE asiento_id = ?", id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var c string
		var a int
		if err := rows.Scan(&c, &a); err != nil {
			t.Fatal(err)
		}
		out[c] = a
	}
	return out
}

func TestCentrosPositivoParteYSaciedad(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentarCentro(t, ruta, "¿Cómo está Jellyfin?", "parte-estado")
	if _, _, err := EvaluarCapa1(ruta, id, []Hecho{
		{Tipo: HechoConfirmado, Detalle: "brazo jellyfin=activo"},
	}); err != nil {
		t.Fatal(err)
	}
	cls, err := ClasificarCentros(ruta, id)
	if err != nil || len(cls) != 1 {
		t.Fatalf("clasificar: %v %+v", err, cls)
	}
	c := centrosDeAsiento(t, ruta, id)
	for _, quiero := range []string{CentroRecompensa, CentroSaciedad, CentroAprendizaje} {
		if _, ok := c[quiero]; !ok {
			t.Errorf("falta centro %s en %v", quiero, c)
		}
	}
	if _, ok := c[CentroAversion]; ok {
		t.Errorf("positivo no toca aversión: %v", c)
	}
	// Idempotente: reclasificar no duplica.
	if _, err := ClasificarCentros(ruta, id); err != nil {
		t.Fatal(err)
	}
	if got := centrosDeAsiento(t, ruta, id); len(got) != len(c) {
		t.Errorf("reclasificar duplicó: %v vs %v", got, c)
	}
}

func TestCentrosCuarentenaSoloNecesidad(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentarCentro(t, ruta, "Igor, ¿estás en casa?", "parte-estado")
	if _, _, err := EvaluarCapa1(ruta, id, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ClasificarCentros(ruta, id); err != nil {
		t.Fatal(err)
	}
	c := centrosDeAsiento(t, ruta, id)
	if len(c) != 1 || c[CentroNecesidad] != 0 {
		t.Errorf("cuarentena debe ser solo necesidad sin puntos: %v", c)
	}
}

func TestRecurrenciaSegundoErrorSubePrioridad(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	var ultimo []Clasificacion
	for i := 0; i < 2; i++ {
		id := asentarCentro(t, ruta, "pregunta-doctrina repetida", "pregunta-doctrina")
		senal := asentarCentro(t, ruta, "Eso no, nunca jamás hagas eso", "anomalia")
		s, ok := ClasificarSenal("Eso no, nunca jamás hagas eso")
		if !ok {
			t.Fatal("señal no reconocida")
		}
		if _, _, _, err := AplicarSenal(ruta, senal, s, "Eso no, nunca jamás hagas eso"); err != nil {
			t.Fatal(err)
		}
		cls, err := ClasificarCentros(ruta, senal)
		if err != nil {
			t.Fatal(err)
		}
		ultimo = cls
		// El objetivo juzgado también queda clasificado.
		c := centrosDeAsiento(t, ruta, id)
		if _, ok := c[CentroAversion]; !ok {
			t.Errorf("error absoluto sin aversión: %v", c)
		}
		if _, ok := c[CentroAprendizaje]; !ok {
			t.Errorf("error sin aprendizaje: %v", c)
		}
	}
	var rec *Clasificacion
	for i := range ultimo {
		if ultimo[i].Recurrencia {
			rec = &ultimo[i]
		}
	}
	if rec == nil {
		t.Fatalf("segundo error igual no marcó recurrencia: %+v", ultimo)
	}
	if rec.Veces != 2 || rec.Prioridad != "alta" {
		t.Errorf("recurrencia veces=%d prioridad=%q, quiero 2/alta (no absoluto)",
			rec.Veces, rec.Prioridad)
	}
	// La sombra no reescribe el juicio.
	db, err := sql.Open("sqlite", "file:"+ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var puntuados int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM asientos WHERE estado='puntuado' AND puntuacion=-10").
		Scan(&puntuados); err != nil {
		t.Fatal(err)
	}
	if puntuados != 2 {
		t.Errorf("puntuados -10 = %d, quiero 2 intactos", puntuados)
	}
}
