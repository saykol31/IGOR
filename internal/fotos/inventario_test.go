package fotos

import "testing"

func TestClaseDeRegistradaPrecedencia(t *testing.T) {
	casos := []struct {
		nombre string
		reg    Registro
		want   string
	}{
		{"rostro manda sobre png", Registro{Ruta: "a.png", Caras: 2}, "familia"},
		{"rostro manda sobre letras", Registro{Ruta: "a.jpg", Caras: 1, Letras: 900}, "familia"},
		{"png sin camara es captura", Registro{Ruta: "IMG_1.PNG"}, "capturas"},
		{"png con camara no es captura", Registro{Ruta: "a.png", Camara: true}, ""},
		{"muchas letras es documento", Registro{Ruta: "a.jpg", Letras: UmbralLetras}, "documentos"},
		{"pocas letras no es documento", Registro{Ruta: "a.jpg", Letras: UmbralLetras - 1}, ""},
		{"foto corriente queda por clasificar", Registro{Ruta: "a.jpg", Camara: true}, ""},
	}
	for _, c := range casos {
		if got := ClaseDeRegistrada(c.reg); got != c.want {
			t.Errorf("%s: ClaseDeRegistrada = %q, quiero %q", c.nombre, got, c.want)
		}
	}
}

func TestArmarCruceYClases(t *testing.T) {
	registros := []Registro{
		{Ruta: "u1/2026/familia.jpg", Checksum: "aaa", Caras: 3, Bytes: 0},
		{Ruta: "u1/2026/doc.jpg", Checksum: "bbb", Letras: 500},
		{Ruta: "u1/2026/paisaje.jpg", Checksum: "ccc", Camara: true},
	}
	archivos := []Archivo{
		{Ruta: "u1/2026/familia.jpg", Bytes: 100},
		{Ruta: "u1/2026/doc.jpg", Bytes: 200},
		{Ruta: "u1/2026/paisaje.jpg", Bytes: 300},
		{Ruta: "pegada_dup.jpg", Bytes: 400},   // su hash ya está en la base
		{Ruta: "pegada_unica.jpg", Bytes: 500}, // su hash no está
		{Ruta: "pegada_unica2.jpg", Bytes: 500},
		{Ruta: "desktop.ini", Bytes: 10}, // rareza
	}
	hashes := map[string]string{
		"pegada_dup.jpg":    "aaa",
		"pegada_unica.jpg":  "zzz",
		"pegada_unica2.jpg": "zzz", // repetida entre huérfanas
	}
	inv, listas := Armar("2026-12-01T18:00:00-06:00", "OMV", "detalle.txt", registros, archivos, hashes)

	if inv.Registradas != 3 || inv.EnDisco != 7 {
		t.Errorf("registradas/en_disco = %d/%d, quiero 3/7", inv.Registradas, inv.EnDisco)
	}
	if inv.Huerfanas != 4 || inv.Duplicadas != 1 || inv.Unicas != 2 || inv.Raras != 1 {
		t.Errorf("huérfanas %d, duplicadas %d, únicas %d, raras %d; quiero 4/1/2/1",
			inv.Huerfanas, inv.Duplicadas, inv.Unicas, inv.Raras)
	}
	if inv.Repetidas != 1 {
		t.Errorf("repetidas = %d, quiero 1", inv.Repetidas)
	}
	if inv.DuplicadasBytes != 400 || inv.UnicasBytes != 1000 || inv.RarasBytes != 10 {
		t.Errorf("bytes: dup %d, únicas %d, raras %d; quiero 400/1000/10",
			inv.DuplicadasBytes, inv.UnicasBytes, inv.RarasBytes)
	}
	if inv.PorClasificar != 1 {
		t.Errorf("por clasificar = %d, quiero 1 (el paisaje)", inv.PorClasificar)
	}
	if len(inv.Clases) != 2 || inv.Clases[0].Clase != "familia" || inv.Clases[1].Clase != "documentos" {
		t.Errorf("clases = %+v, quiero [familia documentos]", inv.Clases)
	}
	if len(listas.Duplicadas) != 1 || listas.Duplicadas[0] != "pegada_dup.jpg" {
		t.Errorf("lista de duplicadas = %v", listas.Duplicadas)
	}
	if len(listas.Unicas) != 2 || len(listas.Raras) != 1 {
		t.Errorf("listas: únicas %d, raras %d; quiero 2/1", len(listas.Unicas), len(listas.Raras))
	}
}

func TestEsMedio(t *testing.T) {
	if !EsMedio("foto.HEIC") || !EsMedio("video.mov") || EsMedio("acceso.lnk") || EsMedio("copia.zip") {
		t.Error("EsMedio no separa medio de rareza como la casa manda")
	}
}
