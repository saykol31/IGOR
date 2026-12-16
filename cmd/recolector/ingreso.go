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
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"igor/internal/utilidades"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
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
	direccion, err := utilidades.UnirURLBase(c.base, "/api/assets/bulk-upload-check")
	if err != nil {
		return nil, err
	}
	if err := utilidades.ValidarValorCabecera(c.llave); err != nil {
		return nil, fmt.Errorf("llave de Immich no apta para cabecera: %w", err)
	}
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
			direccion, bytes.NewReader(cuerpo))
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
			return decodificarConTecho(resp.Body, &salida)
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
	return c.SubirArchivo(ctx, f, info)
}

// SubirArchivo sube un archivo ya abierto — por el asa de la
// biblioteca en el ingreso, para que ningún enlace lo saque
// de ella entre el chequeo y la subida (alta 24).
func (c *clienteImmich) SubirArchivo(ctx context.Context, f *os.File, info os.FileInfo) (string, error) {
	// La subida va en streaming (H): el multipart se
	// escribe en un tubo mientras el HTTP lo va leyendo.
	// El escritor se une siempre (medias repasada
	// 2026-12-15): sin done ni cierre del lector, una
	// salida temprana lo dejaba bloqueado para siempre y
	// un «created» sin consumir el cuerpo se daba por
	// éxito con el archivo a medio enviar.
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	direccion, err := utilidades.UnirURLBase(c.base, "/api/assets")
	if err != nil {
		pr.Close()
		pw.Close()
		return "", err
	}
	if err := utilidades.ValidarValorCabecera(c.llave); err != nil {
		pr.Close()
		pw.Close()
		return "", fmt.Errorf("llave de Immich no apta para cabecera: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, direccion, pr)
	if err != nil {
		pr.Close()
		pw.Close()
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("x-api-key", c.llave)
	hecho := make(chan error, 1)
	go func() {
		fecha := info.ModTime().UTC().Format("2006-01-02T15:04:05.000Z")
		for campo, valor := range map[string]string{
			"fileCreatedAt":  fecha,
			"fileModifiedAt": fecha,
			"filename":       info.Name(),
		} {
			if err := mw.WriteField(campo, valor); err != nil {
				pw.CloseWithError(err)
				hecho <- err
				return
			}
		}
		parte, err := mw.CreateFormFile("assetData", info.Name())
		if err != nil {
			pw.CloseWithError(err)
			hecho <- err
			return
		}
		if _, err := io.Copy(parte, f); err != nil {
			pw.CloseWithError(err)
			hecho <- err
			return
		}
		err = mw.Close()
		pw.CloseWithError(err)
		hecho <- err
	}()
	// terminar cierra el lector (desbloquea al escritor si
	// el servidor dejó de leer) y espera su veredicto.
	terminar := func() error {
		pr.Close()
		return <-hecho
	}
	resp, err := c.http.Do(req)
	if err != nil {
		_ = terminar()
		return "", fmt.Errorf("subir a Immich: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		_ = terminar()
		return "", fmt.Errorf("subir a Immich: HTTP %d", resp.StatusCode)
	}
	var salida struct {
		Status string `json:"status"`
	}
	if err := decodificarConTecho(resp.Body, &salida); err != nil {
		_ = terminar()
		return "", fmt.Errorf("respuesta de Immich ilegible: %w", err)
	}
	if err := terminar(); err != nil {
		return "", fmt.Errorf("el archivo no terminó de enviarse: %w", err)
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
	// El detalle es un nombre dentro de la salida, nunca una
	// ruta que escape de ella (alta 24).
	if filepath.Base(inv.Detalle) != inv.Detalle ||
		strings.ContainsAny(inv.Detalle, `/\`) ||
		strings.IndexFunc(inv.Detalle, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return "", "", fmt.Errorf("el inventario %s trae un detalle que escapa de la salida: %q", nombre, inv.Detalle)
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

// hashearEnBiblioteca hashea una única por el asa de la
// biblioteca: la ruta ya validada y el asa impiden que un
// enlace la saque fuera (alta 24). Solo archivos regulares.
func hashearEnBiblioteca(raiz *os.Root, ruta string) (string, error) {
	info, err := raiz.Stat(ruta)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("no es un archivo regular dentro de la biblioteca")
	}
	f, err := raiz.OpenFile(ruta, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("no es un archivo regular dentro de la biblioteca")
	}
	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// validarLimite declara el contrato del -limite: 0 = todas
// (lo documentado en main.go), positivo = máximo de únicas.
// Negativo no es «todas» en silencio (ampliación zona C,
// hallazgo zona B): es error declarado.
func validarLimite(limite int) error {
	if limite < 0 {
		return fmt.Errorf("limite negativo (%d): 0 = todas, positivo = máximo de únicas", limite)
	}
	return nil
}

// recortarUnicas aplica el -limite ya validado a la lista.
func recortarUnicas(unicas []string, limite int) ([]string, error) {
	if err := validarLimite(limite); err != nil {
		return nil, err
	}
	if limite > 0 && len(unicas) > limite {
		return unicas[:limite], nil
	}
	return unicas, nil
}

// correrIngreso es el modo ingresar completo: lista del
// último inventario, chequeo por hash, subida de lo que
// falta y cuenta cerrada en el ingreso-*.json.
func correrIngreso(salida, biblioteca, baseAPI, rutaLlave string, limite int) error {
	if err := validarLimite(limite); err != nil {
		return err
	}
	ctx := context.Background()
	nombreInv, nombreDetalle, err := ultimoInventario(salida)
	if err != nil {
		return err
	}
	crudoDetalle, err := os.ReadFile(filepath.Join(salida, nombreDetalle))
	if err != nil {
		return fmt.Errorf("leer el detalle del inventario: %w", err)
	}
	unicas, err := recortarUnicas(fotos.LeerUnicas(crudoDetalle), limite)
	if err != nil {
		return err
	}
	if len(unicas) == 0 {
		return fmt.Errorf("el inventario %s no trae únicas: nada que ingresar", nombreInv)
	}
	raizBiblioteca, err := os.OpenRoot(biblioteca)
	if err != nil {
		return fmt.Errorf("abrir la biblioteca: %w", err)
	}
	defer raizBiblioteca.Close()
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
		if !fotos.RutaDeBibliotecaValida(ruta) {
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: "ruta fuera de la biblioteca o con controles: no se toca"})
			continue
		}
		h, err := hashearEnBiblioteca(raizBiblioteca, ruta)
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
		archivo, err := raizBiblioteca.OpenFile(ruta, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: "no está en el disco: " + err.Error()})
			continue
		}
		info, err := archivo.Stat()
		if err != nil || !info.Mode().IsRegular() {
			archivo.Close()
			ing.Fallos = append(ing.Fallos, contrato.FalloIngreso{Ruta: ruta, Motivo: "no es un archivo regular dentro de la biblioteca"})
			continue
		}
		estado, err := cliente.SubirArchivo(ctx, archivo, info)
		archivo.Close()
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

	if err := utilidades.AsegurarDirectorioPrivado(salida); err != nil {
		return fmt.Errorf("crear la salida: %w", err)
	}
	crudo, err := json.MarshalIndent(ing, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar: %w", err)
	}
	if err := escribirParte(salida, filepath.Join(salida, nombre), crudo); err != nil {
		return fmt.Errorf("escribir el ingreso: %w", err)
	}
	var sb strings.Builder
	sb.WriteString("[subidas] " + fmt.Sprint(len(subidas)) + "\n")
	for _, r := range subidas {
		sb.WriteString(fotos.LineaDetalle(r) + "\n")
	}
	sb.WriteString("\n[fallidas] " + fmt.Sprint(len(ing.Fallos)) + "\n")
	for _, f := range ing.Fallos {
		sb.WriteString(fotos.LineaDetalle(f.Ruta) + " — " + strings.ReplaceAll(f.Motivo, "\n", " ") + "\n")
	}
	if err := escribirParte(salida, filepath.Join(salida, ing.Detalle), []byte(sb.String())); err != nil {
		return fmt.Errorf("escribir el detalle: %w", err)
	}
	fmt.Println(filepath.Join(salida, nombre))
	if ing.Fallidas > 0 {
		// El informe queda escrito y la cuenta es la que
		// es, pero la corrida no fue un éxito: salir 0 con
		// fallidas era éxito falso (medias repasada).
		return fmt.Errorf("ingreso con %d fallidas de %d intentadas (informe en %s)",
			ing.Fallidas, ing.Intentadas, nombre)
	}
	return nil
}
