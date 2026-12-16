// El inventario de fotos: lógica cerrada y determinista.
// Mirar qué hay, comparar por hash, clasificar con reglas —
// ningún número sale de un modelo. Este paquete no toca el
// disco ni la red: recibe lo recogido y arma el inventario,
// para que cada regla se pruebe sin la casa delante.
package fotos

import (
	"path/filepath"
	"strings"

	"igor/internal/contrato"
)

// UmbralLetras es la cantidad de caracteres que el OCR de
// Immich tiene que haber leído en una foto para llamarla
// documento: una foto con un letrero trae palabras sueltas;
// un documento trae párrafos.
const UmbralLetras = 200

// Registro es lo que la base de Immich sabe de un activo:
// su ruta, su hash y lo que sus ojos ya vieron en él.
type Registro struct {
	Ruta     string // ruta relativa a la biblioteca (library/…)
	Checksum string // SHA-1 en hexadecimal, el de la base
	Caras    int    // rostros detectados por Immich
	Letras   int    // caracteres OCR leídos por Immich
	Camara   bool   // la EXIF trae fabricante o modelo de cámara
	Bytes    uint64 // tamaño en disco, si se conoce
}

// Archivo es un archivo visto en el disco de la biblioteca.
type Archivo struct {
	Ruta  string // ruta relativa a la biblioteca
	Bytes uint64
}

// Listas son los nombres, por clase de huérfana, que van al
// archivo de detalle: el informe cuenta; el detalle nombra.
type Listas struct {
	Duplicadas []string
	Unicas     []string
	Raras      []string
	SinHash    []string
}

// EsCaptura aplica la regla de la casa para los pantallazos:
// PNG y sin cámara que lo haya hecho. Un pantallazo de
// teléfono es PNG y no trae EXIF de cámara; una foto de
// cámara, aunque pierda la EXIF, no se fuerza a esta clase:
// lo dudoso cae a por clasificar, no a una clase falsa.
func EsCaptura(ruta string, camara bool) bool {
	return !camara && strings.HasSuffix(strings.ToLower(ruta), ".png")
}

// ClaseDeRegistrada clasifica un activo registrado con la
// precedencia fallada: rostro manda (familia), después
// captura, después documento. Paisajes, ciudades y trabajo
// piden la pasada semántica: sin clase en esta pasada se
// devuelve "", que el inventario cuenta como por clasificar.
func ClaseDeRegistrada(r Registro) string {
	switch {
	case r.Caras > 0:
		return "familia"
	case EsCaptura(r.Ruta, r.Camara):
		return "capturas"
	case r.Letras >= UmbralLetras:
		return "documentos"
	default:
		return ""
	}
}

var extensionesMedio = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".heic": true,
	".heif": true, ".webp": true, ".gif": true, ".mp4": true,
	".mov": true, ".m4v": true, ".avi": true, ".mkv": true,
}

// EsMedio dice si el archivo es foto o video por su
// extensión. Lo que no es medio y vive pegado en la
// biblioteca es una rareza del copiar y pegar.
func EsMedio(ruta string) bool {
	return extensionesMedio[strings.ToLower(filepath.Ext(ruta))]
}

// Armar cruza el disco contra la base y clasifica. hashes
// trae el SHA-1 (hex) de cada huérfana, calculado por la
// mano; las registradas no se hashean: su hash vive en la
// base y ya es el oráculo.
func Armar(fecha, maquina, detalle string, registros []Registro, archivos []Archivo, hashes map[string]string) (contrato.InventarioFotos, Listas) {
	inv := contrato.InventarioFotos{Fecha: fecha, Maquina: maquina, Detalle: detalle}
	var listas Listas

	enBase := make(map[string]bool, len(registros))
	hashEnBase := make(map[string]bool, len(registros))
	bytesEnDisco := make(map[string]uint64, len(archivos))
	for _, a := range archivos {
		bytesEnDisco[a.Ruta] = a.Bytes
		inv.EnDisco++
		inv.EnDiscoBytes += a.Bytes
	}
	conteo := map[string]*contrato.ConteoClase{}
	for _, r := range registros {
		enBase[r.Ruta] = true
		if r.Checksum != "" {
			hashEnBase[r.Checksum] = true
		}
		inv.Registradas++
		clase := ClaseDeRegistrada(r)
		if clase == "" {
			inv.PorClasificar++
			continue
		}
		c, ok := conteo[clase]
		if !ok {
			c = &contrato.ConteoClase{Clase: clase}
			conteo[clase] = c
		}
		c.Cantidad++
		c.Bytes += bytesEnDisco[r.Ruta]
	}
	for _, clase := range []string{"familia", "capturas", "documentos"} {
		if c, ok := conteo[clase]; ok {
			inv.Clases = append(inv.Clases, *c)
		}
	}

	hashVisto := map[string]bool{}
	for _, a := range archivos {
		if enBase[a.Ruta] {
			continue
		}
		inv.Huerfanas++
		inv.HuerfanasBytes += a.Bytes
		if !EsMedio(a.Ruta) {
			inv.Raras++
			inv.RarasBytes += a.Bytes
			listas.Raras = append(listas.Raras, a.Ruta)
			continue
		}
		h := hashes[a.Ruta]
		switch {
		case h == "":
			// Sin hash no hay unicidad demostrada: su
			// clase es no saber, y el ingreso no la lee
			// (medias repasada 2026-12-15).
			inv.SinHash++
			inv.SinHashBytes += a.Bytes
			listas.SinHash = append(listas.SinHash, a.Ruta)
		case hashEnBase[h]:
			inv.Duplicadas++
			inv.DuplicadasBytes += a.Bytes
			listas.Duplicadas = append(listas.Duplicadas, a.Ruta)
		default:
			inv.Unicas++
			inv.UnicasBytes += a.Bytes
			listas.Unicas = append(listas.Unicas, a.Ruta)
		}
		if h != "" {
			if hashVisto[h] {
				inv.Repetidas++
			}
			hashVisto[h] = true
		}
	}
	return inv, listas
}
