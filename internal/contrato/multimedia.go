// El inventario del multimedia de Jellyfin: el formato
// compartido entre el recolector que lo toma (la mano,
// contra la API de Jellyfin) e Igor, que lo procesa y
// fija su parte vigente. Espejo del inventario de fotos:
// mirar, contar y dejar el parte — nada se mueve.
package contrato

// BibliotecaJellyfin es una biblioteca del catálogo de
// Jellyfin con el conteo de sus elementos.
type BibliotecaJellyfin struct {
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"` // movies, tvshows, music, books, mixed…
	Elementos int    `json:"elementos"`
}

// InventarioMultimedia es la foto del catálogo de
// Jellyfin en un instante: los totales por clase y el
// desglose por biblioteca, tal como la API los cuenta.
type InventarioMultimedia struct {
	Version int    `json:"version,omitempty"` // ver VersionContrato
	Fecha   string `json:"fecha"`             // RFC 3339, la hora real de la corrida
	Maquina string `json:"maquina"`           // quién la tomó

	Bibliotecas []BibliotecaJellyfin `json:"bibliotecas"`

	Peliculas int `json:"peliculas"`
	Series    int `json:"series"`
	Episodios int `json:"episodios"`
	Canciones int `json:"canciones"`
	Videos    int `json:"videos"` // vídeos que no son película ni episodio
}
