package behavior

import (
	"os"
	"path/filepath"
	"testing"
)

// Bajas familia 1 (2026-12-15): secretos, permisos y forja.
// Los valores de abajo son falsos, con la forma de cada
// familia de llave, para probar el filtro sin tocar una real.

func TestSecretoProbableFormasConocidas(t *testing.T) {
	secretos := []string{
		"la llave es sk-1234567890abcdefghij",
		"token ghp_1234567890abcdefghijklmnopqrstuv",
		"aws AKIA1234567890ABCDEF en el parte",
		"jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV",
		"mi clave es cazador2",
		"mi contraseña es cazador2",
		"url postgres://igor:cazador2@127.0.0.1/igor",
		"slack xoxb-1234567890-abcdefghij",
		"google AIza1234567890abcdefghijklmnopqrstu",
	}
	for _, s := range secretos {
		if !contieneSecretoProbable(s) {
			t.Errorf("secreto probable no detectado: %q", s)
		}
	}
	limpios := []string{
		"la clave del éxito es constancia",
		"Jellyfin está activo y el disco va bien",
		"revisa el parte de la corriente de hoy",
	}
	for _, s := range limpios {
		if contieneSecretoProbable(s) {
			t.Errorf("falso positivo de secreto: %q", s)
		}
	}
}

func procedenciaValidaFamilia1() ProcedenciaRAA {
	return ProcedenciaRAA{
		Version: VersionConsolidacionRAA, AsientoIDs: []int64{1},
		Ocurrencias: 1, Capas: []string{"capa1"},
		Evidencia:   []string{"capa1 confirmado (+10)"},
		Autoridades: []string{"evaluador-capa1"},
	}
}

func TestValidarConsolidacionFiltraEvidenciaCorregidaYPorQue(t *testing.T) {
	secreto := "sk-1234567890abcdefghij"
	base := func() ResultadoConsolidacion {
		return ResultadoConsolidacion{
			Manifiesto: ManifiestoConsolidacion{
				Version: VersionConsolidacionRAA, MuestrasA: 1,
				MuestrasB: 1, MuestrasC: 1, HuellaContenido: "abc",
			},
			A: []MuestraA{{Peticion: "p", Respuesta: "r", PuntuacionTotal: 10,
				Procedencia: procedenciaValidaFamilia1()}},
			B: []MuestraB{{Peticion: "p", RespuestaMala: "mala",
				PuntuacionTotal: -10, TipoError: "inventado",
				Procedencia: procedenciaValidaFamilia1()}},
			C: []MuestraC{{Peticion: "p", Rechazada: "mala", Elegida: "buena",
				PorQue: "porque sí", Procedencia: procedenciaValidaFamilia1()}},
		}
	}
	if err := ValidarConsolidacion(base()); err != nil {
		t.Fatalf("la base limpia debe validar: %v", err)
	}
	casos := map[string]func(*ResultadoConsolidacion){
		"evidencia": func(r *ResultadoConsolidacion) {
			r.A[0].Procedencia.Evidencia = []string{"visto " + secreto}
		},
		"corregida": func(r *ResultadoConsolidacion) {
			r.B[0].RespuestaCorregida = "usa " + secreto
		},
		"porque": func(r *ResultadoConsolidacion) {
			r.C[0].PorQue = "porque " + secreto
		},
	}
	for nombre, mutar := range casos {
		res := base()
		mutar(&res)
		if err := ValidarConsolidacion(res); err == nil {
			t.Errorf("secreto en %s pasó la validación", nombre)
		}
	}
}

func TestLibroRutaRaraYPermisos(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "con ?#% espacios")
	ruta := filepath.Join(dir, "libro.db")
	if err := Anotar(ruta, Asiento{Pregunta: "hola", Respuesta: "buenas"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o750 {
		t.Fatalf("directorio del libro: %v %v", info, err)
	}
	for _, sufijo := range []string{"", "-wal", "-shm"} {
		info, err := os.Stat(ruta + sufijo)
		if err != nil {
			continue
		}
		if info.Mode().Perm()&0o027 != 0 {
			t.Errorf("%s con permisos flojos: %o", ruta+sufijo, info.Mode().Perm())
		}
	}
	// La ruta con ? no debe colar parámetros: el asiento se lee.
	db, err := abrirLibroSoloLectura(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM asientos").Scan(&n); err != nil || n != 1 {
		t.Fatalf("asientos = %d, err = %v", n, err)
	}
}
