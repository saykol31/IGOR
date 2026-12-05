// El modo ingresar del recolector: la mano que pasa las
// únicas a Immich por la puerta — la API oficial, como hace
// la app del teléfono. Trabaja desde el detalle del último
// inventario (nunca a ciegas): chequea cada hash contra
// Immich antes de subir, sube solo lo que falta y deja la
// cuenta cerrada en un ingreso-*.json. La subida COPIA: las
// pegadas no se tocan; su salida es otra orden, separada.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"igor/internal/contrato"
	"igor/internal/fotos"
	"igor/internal/tools/remote"
)

// clienteImmich es la puerta de Immich: su API con la llave
// de la cuenta. La llave se lee de un archivo solo-raíz en
// la Legion y nunca se imprime ni se anota.
type clienteImmich struct {
	base  string
	llave string
	http  *http.Client
}

func nuevoClienteImmich(base, llave string) *clienteImmich {
	return &clienteImmich{
		base:  strings.TrimSuffix(base, "/"),
		llave: llave,
		http:  &http.Client{Timeout: 15 * time.Minute},
	}
}

type itemChequeo struct {
	ID       string `json:"id"`
	Checksum string `json:"checksum"` // SHA-1 en hex: la API lo acepta tal cual
}

type resultadoChequeo struct {
	ID     string `json:"id"`
	Action string `json:"action"` // accept | reject
	Reason string `json:"reason"` // duplicate | unsupported-format
}

// Chequear pregunta a Immich, en tandas, qué hashes ya tiene.
// Devuelve el veredicto por id (la ruta relativa).
func (c *clienteImmich) Chequear(ctx context.Context, items []itemChequeo) (map[string]resultadoChequeo, error) {
	veredictos := make(map[string]resultadoChequeo, len(items))
	const tanda = 100
	for i := 0; i < len(items); i += tanda {
		fin := i + tanda
		if fin > len(items) {
			fin = len(items)
		}
		cuerpo, err := json.Marshal(map[string]any{"assets": items[i:fin]})
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			c.base+"/api/assets/bulk-upload-check", bytes.NewReader(cuerpo))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-api-key", c.llave)
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("chequear contra Immich: %w", err)
		}
		var salida struct {
			Results []resultadoChequeo `json:"results"`
		}
		err = func() error {
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("chequear contra Immich: HTTP %d", resp.StatusCode)
			}
			return json.NewDecoder(resp.Body).Decode(&salida)
		}()
		if err != nil {
			return nil, err
		}
		for _, r := range salida.Results {
			veredictos[r.ID] = r
		}
	}
	return veredictos, nil
}

// Subir pasa un archivo por la puerta y devuelve el estado
// que Immich declara: created o duplicate.
func (c *clienteImmich) Subir(ctx context.Context, rutaAbs string, info os.FileInfo) (string, error) {
	f, err := os.Open(rutaAbs)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// La subida va en streaming (H): el multipart se
	// escribe en un tubo mientras el HTTP lo va leyendo.
	// Antes se construía entero en un búfer: un archivo
	// grande — un vídeo — cargaba su tamaño completo en
	// la RAM de la Legion antes de enviar el primer byte.
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		fecha := info.ModTime().UTC().Format("2006-01-02T15:04:05.000Z")
		for campo, valor := range map[string]string{
			"fileCreatedAt":  fecha,
			"fileModifiedAt": fecha,
			"filename":       info.Name(),
		} {
			if err := mw.WriteField(campo, valor); err != nil {
				pw.CloseWithError(err)
				return
			}
		}
		parte, err := mw.CreateFormFile("assetData", info.Name())
		if err != nil {
			pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(parte, f); err != nil {
			pw.CloseWithError(err)
			return
		}
		pw.CloseWithError(mw.Close())
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/assets", pr)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("x-api-key", c.llave)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("subir a Immich: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("subir a Immich: HTTP %d", resp.StatusCode)
	}
	var salida struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&salida); err != nil {
		return "", fmt.Errorf("respuesta de Immich ilegible: %w", err)
	}
	return salida.Status, nil
}

// ultimoInventario encuentra el inventario más reciente de
// la carpeta de salida, con su nombre de detalle.
func ultimoInventario(salida string) (nombre, detalle string, err error) {
	entradas, err := os.ReadDir(salida)
	if err != nil {
		return "", "", fmt.Errorf("leer la salida: %w", err)
	}
	var nombres []string
	for _, e := range entradas {
		if remote.NombreInventarioValido(e.Name()) {
			nombres = append(nombres, e.Name())
		}
	}
	if len(nombres) == 0 {
		return "", "", fmt.Errorf("no hay ningún inventario en %s: primero la mano mira", salida)
	}
	sort.Strings(nombres)
	nombre = nombres[len(nombres)-1]
	crudo, err := os.ReadFile(filepath.Join(salida, nombre))
	if err != nil {
		return "", "", err
	}
	var inv contrato.InventarioFotos
	if err := json.Unmarshal(crudo, &inv); err != nil {
		return "", "", fmt.Errorf("inventario ilegible: %w", err)
	}
	if inv.Detalle == "" {
		return "", "", fmt.Errorf("el inventario %s no trae detalle", nombre)
	}
	return nombre, inv.Detalle, nil
}

// destinoVeredicto ordena lo que Immich contestó de un
// archivo en el chequeo.
type destinoVeredicto int

const (
	destinoSubir destinoVeredicto = iota
	destinoYaEstaba
	destinoFallo
)

// destinoDe clasifica el veredicto del chequeo (H): solo
// «accept» sube. «reject» es un no con motivo — duplicate
// cuenta como ya estaba — y cualquier otro valor,
// desconocido, vacío o futuro, es un fallo con nombre:
// nunca una subida por descarte, que era lo que pasaba
// cuando solo se detenía ante «reject».
func destinoDe(v resultadoChequeo) (destinoVeredicto, string) {
	switch v.Action {
	case "accept":
		return destinoSubir, ""
	case "reject":
		if v.Reason == "duplicate" {
			return destinoYaEstaba, ""
		}
		return destinoFallo, "Immich la rechaza: " + v.Reason
	default:
		return destinoFallo, "Immich devolvió un veredicto desconocido: " + v.Action
	}
}

// correrIngreso es el modo ingresar completo: lista del
// último inventario, chequeo por hash, subida de lo que
// falta y cuenta cerrada en el ingreso-*.json.
func correrIngreso(salida, biblioteca, baseAPI, rutaLlave string, limite int) error {
	ctx := context.Background()
	nombreInv, nombreDetalle, err := ultimoInventario(salida)
	if err != nil {
		return err
	}
	crudoDetalle, err := os.ReadFile(filepath.Join(salida, nombreDetalle))
	if err != nil {
		return fmt.Errorf("leer el detalle del inventario: %w", err)
	}
	unicas := fotos.LeerUnicas(crudoDetalle)
	if limite > 0 && len(unicas) > limite {
		unicas = unicas[:limite]
	}
	if len(unicas) == 0 {
		return fmt.Errorf("el inventario %s no trae únicas: nada que ingresar", nombreInv)
	}
	llaveCruda, err := os.ReadFile(rutaLlave)
	if err != nil {
		return fmt.Errorf("leer la llave de Immich: %w", err)
	}
	cliente := nuevoClienteImmich(baseAPI, strings.TrimSpace(string(llaveCruda)))
	maquina, _ := os.Hostname()
	fecha := time.Now().Format(time.RFC3339)
	nombre := remote.NombreIngreso(fecha)
	ing := contrato.IngresoFotos{
		Fecha:      fecha,
		Maquina:    maquina,
		Inventario: nombreInv,
		Detalle:    strings.TrimSuffix(nombre, ".json") + "-detalle.txt",
	}

	// Mirar antes de pasar: hash de cada única y chequeo.
	var items []itemChequeo
	porRuta := map[string]string{} // ruta -> hash
	for _, ruta := range unicas {
		ing.Intentadas++
		h, err := hashear(filepath.Join(biblioteca, filepath.FromSlash(ruta)))
		if err != nil {
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: "sin hash: " + err.Error()})
			continue
		}
		porRuta[ruta] = h
		items = append(items, itemChequeo{ID: ruta, Checksum: h})
	}
	veredictos, err := cliente.Chequear(ctx, items)
	if err != nil {
		return err
	}

	// Pasar: solo lo aceptado por el chequeo.
	var subidas []string
	for _, ruta := range unicas {
		if _, ok := porRuta[ruta]; !ok {
			continue // ya contó como fallo al hashear
		}
		v, ok := veredictos[ruta]
		if !ok {
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: "el chequeo no trajo veredicto"})
			continue
		}
		switch destino, motivo := destinoDe(v); destino {
		case destinoYaEstaba:
			ing.YaEstaban++
			continue
		case destinoFallo:
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: motivo})
			continue
		}
		rutaAbs := filepath.Join(biblioteca, filepath.FromSlash(ruta))
		info, err := os.Stat(rutaAbs)
		if err != nil {
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: "no está en el disco: " + err.Error()})
			continue
		}
		estado, err := cliente.Subir(ctx, rutaAbs, info)
		if err != nil {
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: err.Error()})
			continue
		}
		switch estado {
		case "created":
			ing.Subidas++
			subidas = append(subidas, ruta)
		case "duplicate":
			ing.YaEstaban++
		default:
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: "estado no esperado de Immich: " + estado})
		}
		if (ing.Subidas+ing.YaEstaban)%200 == 0 && ing.Subidas+ing.YaEstaban > 0 {
			fmt.Printf("ingreso: %d subidas, %d ya estaban, %d fallos\n", ing.Subidas, ing.YaEstaban, len(ing.Fallos))
		}
	}
	ing.Fallidas = len(ing.Fallos)

	crudo, err := json.MarshalIndent(ing, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar: %w", err)
	}
	if err := os.WriteFile(filepath.Join(salida, nombre), crudo, 0o644); err != nil {
		return fmt.Errorf("escribir el ingreso: %w", err)
	}
	var sb strings.Builder
	sb.WriteString("[subidas] " + fmt.Sprint(len(subidas)) + "\n")
	for _, r := range subidas {
		sb.WriteString(r + "\n")
	}
	sb.WriteString("\n[fallidas] " + fmt.Sprint(len(ing.Fallos)) + "\n")
	for _, f := range ing.Fallos {
		sb.WriteString(f.Ruta + " — " + f.Motivo + "\n")
	}
	if err := os.WriteFile(filepath.Join(salida, ing.Detalle), []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("escribir el detalle: %w", err)
	}
	fmt.Println(filepath.Join(salida, nombre))
	return nil
}
