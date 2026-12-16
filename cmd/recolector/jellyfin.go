// El modo multimedia del recolector: la mano que
// inventaría el catálogo de Jellyfin por su API. Lee
// las bibliotecas y los conteos con la llave de la
// casa y deja el inventario junto a las instantáneas,
// como el de fotos. No mueve, no borra, no edita nada
// en Jellyfin: mirar, contar y dejar el parte.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"igor/internal/utilidades"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"igor/internal/contrato"
	"igor/internal/tools/remote"
)

// techoCuerpoRecolector acota lo que el recolector lee de
// los servidores locales (Jellyfin, Immich): conteos,
// bibliotecas y veredictos son pequeños; sin techo, un
// servidor desbocado metía la respuesta entera en memoria
// (bajas familia 8).
const techoCuerpoRecolector = 16 << 20

// leerCuerpoConTecho lee el cuerpo hasta el techo; pasado,
// error declarado en vez de memoria sin cota.
func leerCuerpoConTecho(cuerpo io.Reader) ([]byte, error) {
	crudo, err := io.ReadAll(io.LimitReader(cuerpo, techoCuerpoRecolector+1))
	if err != nil {
		return nil, err
	}
	if len(crudo) > techoCuerpoRecolector {
		return nil, fmt.Errorf("respuesta pasa el techo de %d bytes", techoCuerpoRecolector)
	}
	return crudo, nil
}

// decodificarConTecho es leerCuerpoConTecho y desarmar el
// JSON: el Decode directo no tenía techo.
func decodificarConTecho(cuerpo io.Reader, destino any) error {
	crudo, err := leerCuerpoConTecho(cuerpo)
	if err != nil {
		return err
	}
	return json.Unmarshal(crudo, destino)
}

// clienteJellyfin es el mínimo cliente de la API: la
// llave viaja en la cabecera, nunca en la dirección.
type clienteJellyfin struct {
	base  string
	llave string
	http  *http.Client
}

func (c *clienteJellyfin) get(ctx context.Context, ruta string, destino any) error {
	if err := utilidades.ValidarValorCabecera(c.llave); err != nil {
		return fmt.Errorf("llave de Jellyfin no apta para cabecera: %w", err)
	}
	direccion, err := utilidades.UnirURLBase(c.base, ruta)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		return err
	}
	// Jellyfin 12 retiró X-Emby-Token y ?api_key= (401 en
	// todo, indistinguible de una llave mala): la llave
	// viaja en la cabecera Authorization con el esquema
	// MediaBrowser completo — verificado en vivo contra
	// el 12.4.0 de la casa el 2026-12-05.
	req.Header.Set("Authorization", "MediaBrowser Client=\"Igor Recolector\", Device=\"Legion\", DeviceId=\"igor-recolector\", Version=\"1.0\", Token=\""+c.llave+"\"")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", ruta, resp.Status)
	}
	return decodificarConTecho(resp.Body, destino)
}

type carpetaVirtual struct {
	Nombre string `json:"Name"`
	Tipo   string `json:"CollectionType"`
	ID     string `json:"ItemId"`
	IDAlt  string `json:"Id"`
}

type conteosJellyfin struct {
	Peliculas int `json:"MovieCount"`
	Series    int `json:"SeriesCount"`
	Episodios int `json:"EpisodeCount"`
	Canciones int `json:"SongCount"`
	Videos    int `json:"VideoCount"`
}

type listaElementos struct {
	Total int `json:"TotalRecordCount"`
}

// tomarMultimedia consulta la API y compone el
// inventario: los totales por clase y el desglose por
// biblioteca, con su fecha y su máquina.
func tomarMultimedia(ctx context.Context, base, llave string) (contrato.InventarioMultimedia, error) {
	cli := &clienteJellyfin{
		base:  strings.TrimSuffix(base, "/"),
		llave: llave,
		http:  &http.Client{Timeout: 15 * time.Second},
	}
	var carpetas []carpetaVirtual
	if err := cli.get(ctx, "/Library/VirtualFolders", &carpetas); err != nil {
		return contrato.InventarioMultimedia{}, fmt.Errorf("leer las bibliotecas de Jellyfin: %w", err)
	}
	var conteos conteosJellyfin
	if err := cli.get(ctx, "/Items/Counts", &conteos); err != nil {
		return contrato.InventarioMultimedia{}, fmt.Errorf("leer los conteos de Jellyfin: %w", err)
	}
	maquina, _ := os.Hostname()
	inv := contrato.InventarioMultimedia{
		Fecha:     time.Now().Format(time.RFC3339),
		Maquina:   maquina,
		Peliculas: conteos.Peliculas,
		Series:    conteos.Series,
		Episodios: conteos.Episodios,
		Canciones: conteos.Canciones,
		Videos:    conteos.Videos,
	}
	for _, carpeta := range carpetas {
		id := carpeta.ID
		if id == "" {
			id = carpeta.IDAlt
		}
		bib := contrato.BibliotecaJellyfin{Nombre: carpeta.Nombre, Tipo: carpeta.Tipo}
		if id != "" {
			var lista listaElementos
			consulta := url.Values{
				"ParentId":  {id},
				"Recursive": {"true"},
				"Limit":     {"0"},
			}
			ruta := "/Items?" + consulta.Encode()
			if err := cli.get(ctx, ruta, &lista); err != nil {
				return contrato.InventarioMultimedia{}, fmt.Errorf("contar la biblioteca «%s»: %w", carpeta.Nombre, err)
			}
			bib.Elementos = lista.Total
		}
		inv.Bibliotecas = append(inv.Bibliotecas, bib)
	}
	return inv, nil
}

// correrMultimedia es el modo completo: toma el
// inventario del catálogo y lo deja en la salida con
// su fecha, como el de fotos.
func correrMultimedia(salida, base, rutaLlave string) error {
	cruda, err := os.ReadFile(rutaLlave)
	if err != nil {
		return fmt.Errorf("leer la llave de Jellyfin: %w", err)
	}
	llave := strings.TrimSpace(string(cruda))
	if llave == "" {
		return fmt.Errorf("la llave de Jellyfin está vacía en %s", rutaLlave)
	}
	inv, err := tomarMultimedia(context.Background(), base, llave)
	if err != nil {
		return err
	}
	if err := utilidades.AsegurarDirectorioPrivado(salida); err != nil {
		return fmt.Errorf("crear la salida: %w", err)
	}
	crudo, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar: %w", err)
	}
	nombre := remote.NombreMultimedia(inv.Fecha)
	if err := escribirParte(salida, filepath.Join(salida, nombre), crudo); err != nil {
		return fmt.Errorf("escribir el inventario multimedia: %w", err)
	}
	fmt.Println(filepath.Join(salida, nombre))
	return nil
}
