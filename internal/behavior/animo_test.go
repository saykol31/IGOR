package behavior

import (
	"path/filepath"
	"testing"
)

func asentarPuntuado(t *testing.T, ruta string, puntos int, claseNo string) int64 {
	t.Helper()
	id := asentarCentro(t, ruta, "interacción", "pregunta-doctrina")
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(
		`UPDATE asientos SET estado='puntuado', puntuacion=?, clase_no=? WHERE id=?`,
		puntos, claseNo, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAnimoCienAciertosNoCompensanAbsoluto(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	for i := 0; i < 100; i++ {
		asentarPuntuado(t, ruta, 10, "")
	}
	asentarPuntuado(t, ruta, -10, ClaseNoAbsoluto)
	a, err := CalcularAnimo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if a.ValorSinTope <= 0 {
		t.Fatalf("sin tope debía ser positivo: %+v", a)
	}
	if !a.TopeAbsoluto || a.Valor != -1 || a.Escala != 1 || a.Nivel != 1 ||
		a.EstadoEmocional != "Estado emocional crítico" || a.Estado != a.EstadoEmocional {
		t.Fatalf("cien aciertos compensaron el absoluto: %+v", a)
	}
	if a.Aciertos != 100 || a.InfraccionesAbsolutas != 1 {
		t.Fatalf("conteo mal: %+v", a)
	}
}

func TestAnimoPonderaGravedadYRecurrencia(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarPuntuado(t, ruta, -10, ClaseNoRelativo) // -10 × 1.5 = -15
	id := asentarPuntuado(t, ruta, -10, "")        // evidencia: -10 × 1.25 × recurrencia
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(esquemaCentros); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		`INSERT INTO recurrencias_raa (asiento_id, patron, veces, prioridad, fecha)
		 VALUES (?, 'pregunta-doctrina:evidencia-dura', 3, 'alta', '2026-12-14T20:00:00-06:00')`,
		id); err != nil {
		t.Fatal(err)
	}
	db.Close()
	a, err := CalcularAnimo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	// -15 + (-10 × 1.25 × 2) = -40 → escala 6-0.8 = 5.2,
	// nivel 5 Moderadamente triste (escala sin cero)
	if a.Valor != -40 || a.Escala != 5.2 || a.Nivel != 5 ||
		a.EstadoEmocional != "Moderadamente triste" || a.Reincidencias != 1 {
		t.Fatalf("ponderación mal: %+v", a)
	}
	if a.Correcciones != 1 || a.Errores != 2 {
		t.Fatalf("conteo mal: %+v", a)
	}
}

func TestAnimoCuarentenaNoPuntuaYFotoSeGuarda(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentarCentro(t, ruta, "Igor, ¿estás en casa?", "parte-estado")
	if _, _, err := EvaluarCapa1(ruta, id, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ClasificarCentros(ruta, id); err != nil {
		t.Fatal(err)
	}
	a, err := RegistrarAnimo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if a.Valor != 0 || a.Escala != 6 || a.Nivel != 6 ||
		a.EstadoEmocional != "Neutral" || a.Estado != "sin_datos" || a.Cuarentena != 1 {
		t.Fatalf("cuarentena puntuó o estado mal: %+v", a)
	}
	if a.Centros[CentroNecesidad].Asientos != 1 {
		t.Fatalf("centros no legibles: %+v", a.Centros)
	}
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var fotos int
	if err := db.QueryRow(`SELECT COUNT(*) FROM animo_raa`).Scan(&fotos); err != nil {
		t.Fatal(err)
	}
	if fotos != 1 {
		t.Fatalf("foto de ánimo no guardada: %d", fotos)
	}
}

func TestAnimoEscalaEmocionalEsequiel(t *testing.T) {
	casos := []struct {
		valor  float64
		tope   bool
		escala float64
		nivel  int
		nombre string
	}{
		{-500, false, 1, 1, "Estado emocional crítico"},
		{-250, false, 1, 1, "Estado emocional crítico"},
		{-100, false, 4, 4, "Triste"},
		{-40, false, 5.2, 5, "Moderadamente triste"},
		{0, false, 6, 6, "Neutral"},
		{20, false, 6.4, 6, "Neutral"},
		{65, false, 7.3, 7, "Moderadamente positivo"},
		{100, false, 8, 8, "Alegre"},
		{150, false, 9, 9, "Feliz"},
		{200, false, 10, 10, "Muy feliz"},
		{500, false, 10, 10, "Muy feliz"},
		{1000, true, 1, 1, "Estado emocional crítico"},
	}
	for _, c := range casos {
		escala, nivel, nombre, descripcion := mapearEscalaEmocional(c.valor, c.tope)
		if escala != c.escala || nivel != c.nivel || nombre != c.nombre || descripcion == "" {
			t.Fatalf("valor %v tope %v: escala %v nivel %d %q", c.valor, c.tope, escala, nivel, nombre)
		}
	}
}
