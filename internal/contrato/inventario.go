// El inventario de fotos: el resultado de mirar la biblioteca
// de Immich sin tocarla. Es el contrato entre la mano que mira
// (el recolector de la Legion, en modo fotos) y la mesa de
// decisiones (Igor en la MSI): Igor lee inventarios, nunca
// números sueltos, y nada se mueve ni se borra con un
// inventario — el inventario es solo mirar, comparar y contar.
package contrato

// ConteoClase es el tamaño de una clase de la taxonomía de la
// casa: familia, capturas, paisajes, ciudades, documentos,
// trabajo, trash.
type ConteoClase struct {
	Clase    string `json:"clase"`
	Cantidad int    `json:"cantidad"`
	Bytes    uint64 `json:"bytes"`
}

// InventarioFotos es la foto completa de la biblioteca en un
// instante: lo registrado en Immich, lo que vive en el disco
// sin registro (las copias pegadas a mano) y la clasificación
// de lo registrado con los ojos del propio Immich.
type InventarioFotos struct {
	Version int    `json:"version,omitempty"` // ver VersionContrato
	Fecha   string `json:"fecha"`             // RFC 3339, la hora real de la corrida
	Maquina string `json:"maquina"`           // quién la tomó

	Registradas  int    `json:"registradas"` // activos vivos en la base de Immich
	EnDisco      int    `json:"en_disco"`    // archivos en la carpeta library/
	EnDiscoBytes uint64 `json:"en_disco_bytes"`

	// Las huérfanas: en el disco y no en la base. Immich no
	// las conoce: no salen en la app ni tienen registro.
	Huerfanas      int    `json:"huerfanas"`
	HuerfanasBytes uint64 `json:"huerfanas_bytes"`
	// Duplicadas: huérfanas cuyo hash ya vive en Immich.
	// Candidatas a trash, y solo con la orden de Esequiel.
	Duplicadas      int    `json:"duplicadas"`
	DuplicadasBytes uint64 `json:"duplicadas_bytes"`
	// Únicas: huérfanas que Immich no tiene. No se tocan:
	// son candidatas a ENTRAR por la puerta, nunca a salir.
	Unicas      int    `json:"unicas"`
	UnicasBytes uint64 `json:"unicas_bytes"`
	// Repetidas: copias de más entre las huérfanas mismas
	// (el mismo hash pegado dos veces fuera de Immich).
	Repetidas int `json:"repetidas"`
	// Raras: huérfanas que no son foto ni video (un .zip,
	// un .lnk, un .ini arrastrados por el copiar y pegar).
	// Candidatas a trash, y solo con la orden de Esequiel.
	Raras      int    `json:"raras"`
	RarasBytes uint64 `json:"raras_bytes"`
	// SinHash: huérfanas foto/video cuyo hash no se pudo
	// leer. No son únicas demostradas ni candidatas a nada:
	// sin hash no se afirma que Immich no las tenga
	// (medias repasada 2026-12-15).
	SinHash      int    `json:"sin_hash,omitempty"`
	SinHashBytes uint64 `json:"sin_hash_bytes,omitempty"`

	// Clases cuenta las REGISTRADAS por clase según los
	// ojos de Immich (rostros, OCR) y la regla de capturas.
	// Paisajes y ciudades piden la pasada semántica (CLIP),
	// que es otra pieza: lo que no cae en ninguna clase de
	// esta pasada queda en PorClasificar, sin forzar.
	Clases        []ConteoClase `json:"clases"`
	PorClasificar int           `json:"por_clasificar"`

	// Detalle es el nombre del archivo con las listas por
	// archivo (duplicadas, únicas, raras) en la Legion.
	Detalle string   `json:"detalle,omitempty"`
	Notas   []string `json:"notas,omitempty"`
}
