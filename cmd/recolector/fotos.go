// El modo fotos del recolector: la mano que inventaría la
// biblioteca de Immich. Mira el disco, lee el catálogo por la
// base de datos (solo lectura, por docker exec contra el
// postgres de Immich) y hashea las huérfanas — las registradas
// no se tocan: su hash vive en la base y es el oráculo.
// No mueve, no borra, no ingresa: mirar, comparar y contar.
package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"igor/internal/utilidades"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"igor/internal/contrato"
	"igor/internal/fotos"
	"igor/internal/tools/remote"
)

// consultaInventario trae de la base, por activo vivo: ruta,
// hash, rostros, caracteres OCR y si la EXIF trae cámara.
// Los ojos son los de Immich; la mano solo los lee. Un objeto
// JSON por activo (bajas familia 7): la ruta puede traer '|'
// o saltos de línea y el JSON los escapa; el formato viejo
// ruta|hash|... por líneas se rompía con un salto en el nombre.
const consultaInventario = `SELECT json_build_object('ruta', a."originalPath", ` +
	`'checksum', encode(a.checksum,'hex'), ` +
	`'caras', (SELECT count(*) FROM asset_face f WHERE f."assetId" = a.id), ` +
	`'letras', COALESCE((SELECT sum(length(o.text)) FROM asset_ocr o WHERE o."assetId" = a.id), 0), ` +
	`'camara', CASE WHEN e.make IS NULL AND e.model IS NULL THEN 0 ELSE 1 END) ` +
	`FROM asset a LEFT JOIN asset_exif e ON e."assetId" = a.id ` +
	`WHERE a."deletedAt" IS NULL`

// prefijoEnBase es como la base nombra la biblioteca dentro
// del contenedor de Immich; en el disco de la Legion la misma
// carpeta es la que nombra la bandera -biblioteca.
const prefijoEnBase = "/data/library/"

// leerRegistros lee el catálogo de Immich: una línea JSON
// por activo, tal como la pide consultaInventario.
func leerRegistros(ctx context.Context, contenedor string) ([]fotos.Registro, error) {
	salida, err := exec.CommandContext(ctx, "docker", "exec", contenedor,
		"psql", "-U", "postgres", "-d", "immich", "-t", "-A",
		"-v", "ON_ERROR_STOP=1", "-c", consultaInventario).Output()
	if err != nil {
		return nil, fmt.Errorf("leer el catálogo de Immich: %w", err)
	}
	return parsearRegistros(salida)
}

// parsearRegistros lee la salida del catálogo: un objeto
// JSON por línea. Un null de la base (ruta o checksum sin
// valor) queda en cero, como quedaba el campo vacío antes.
func parsearRegistros(salida []byte) ([]fotos.Registro, error) {
	type filaCatalogo struct {
		Ruta     string `json:"ruta"`
		Checksum string `json:"checksum"`
		Caras    int    `json:"caras"`
		Letras   int    `json:"letras"`
		Camara   int    `json:"camara"`
	}
	var fila filaCatalogo
	var registros []fotos.Registro
	for _, linea := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		if linea == "" {
			continue
		}
		fila = filaCatalogo{}
		if err := json.Unmarshal([]byte(linea), &fila); err != nil {
			return nil, fmt.Errorf("línea de catálogo ilegible: %q: %w", linea, err)
		}
		registros = append(registros, fotos.Registro{
			Ruta:     strings.TrimPrefix(fila.Ruta, prefijoEnBase),
			Checksum: fila.Checksum,
			Caras:    fila.Caras,
			Letras:   fila.Letras,
			Camara:   fila.Camara == 1,
		})
	}
	return registros, nil
}

// caminarBiblioteca lista los archivos reales de la carpeta
// library/, con su tamaño. Los marcadores .immich son del
// propio Immich, no fotos: se saltan, y un directorio .immich
// no se camina (bajas familia 7: return nil no salta el
// descenso en WalkDir, hace falta SkipDir). Solo archivos
// regulares son inventario: un symlink puede apuntar fuera
// de la biblioteca y un FIFO bloquearía el hash; lo no
// regular se salta y se declara en notas, no se esconde.
func caminarBiblioteca(dir string) ([]fotos.Archivo, []string, error) {
	var archivos []fotos.Archivo
	var notas []string
	err := filepath.WalkDir(dir, func(ruta string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ruta != dir && e.Name() == ".immich" {
			if e.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if e.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, ruta)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !e.Type().IsRegular() {
			notas = append(notas, "saltado por no regular (symlink/FIFO/especial), no se sigue ni se hashea: "+rel)
			return nil
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		archivos = append(archivos, fotos.Archivo{
			Ruta:  rel,
			Bytes: uint64(info.Size()),
		})
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("caminar la biblioteca: %w", err)
	}
	return archivos, notas, nil
}

// hashear devuelve el SHA-1 de un archivo, el mismo hash que
// Immich guarda en su base: el oráculo ya quedó verificado
// contra el disco el día del reconocimiento. Solo regulares
// (bajas familia 7, mismo patrón que hashearEnBiblioteca):
// Lstat rechaza el symlink sin seguirlo y O_NONBLOCK impide
// bloquearse si entre el Lstat y la apertura aparece un FIFO.
func hashear(ruta string) (string, error) {
	info, err := os.Lstat(ruta)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("no es un archivo regular, no se hashea: %s", ruta)
	}
	f, err := os.OpenFile(ruta, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("no es un archivo regular, no se hashea: %s", ruta)
	}
	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// tomarInventario recoge las tres miradas — catálogo, disco
// y hashes de huérfanas — y arma el inventario. Solo se
// hashea lo huérfano y solo si es foto o video: las rarezas
// no gastan lectura de disco. La fecha es la del arranque de
// la corrida: el nombre del archivo y el JSON dicen la misma.
func tomarInventario(ctx context.Context, fecha, biblioteca, contenedor, nombreDetalle string) (contrato.InventarioFotos, fotos.Listas, error) {
	maquina, _ := os.Hostname()
	registros, err := leerRegistros(ctx, contenedor)
	if err != nil {
		return contrato.InventarioFotos{}, fotos.Listas{}, err
	}
	archivos, notas, err := caminarBiblioteca(biblioteca)
	if err != nil {
		return contrato.InventarioFotos{}, fotos.Listas{}, err
	}
	enBase := make(map[string]bool, len(registros))
	for _, r := range registros {
		enBase[r.Ruta] = true
	}
	hashes := map[string]string{}
	for _, a := range archivos {
		if enBase[a.Ruta] || !fotos.EsMedio(a.Ruta) {
			continue
		}
		h, err := hashear(filepath.Join(biblioteca, filepath.FromSlash(a.Ruta)))
		if err != nil {
			notas = append(notas, "sin hash para "+a.Ruta+": "+err.Error())
			continue
		}
		hashes[a.Ruta] = h
	}
	inv, listas := fotos.Armar(fecha, maquina, nombreDetalle, registros, archivos, hashes)
	inv.Notas = append(inv.Notas, notas...)
	return inv, listas, nil
}

// correrInventario es el modo fotos completo: toma el
// inventario y lo deja en la salida con su fecha, junto al
// archivo de detalle con las listas por archivo.
func correrInventario(salida, biblioteca, contenedor string) error {
	fecha := time.Now().Format(time.RFC3339)
	nombre := remote.NombreInventario(fecha)
	nombreDetalle := strings.TrimSuffix(nombre, ".json") + "-detalle.txt"
	inv, listas, err := tomarInventario(context.Background(), fecha, biblioteca, contenedor, nombreDetalle)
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
	if err := escribirParte(salida, filepath.Join(salida, nombre), crudo); err != nil {
		return fmt.Errorf("escribir el inventario: %w", err)
	}
	if err := escribirDetalle(filepath.Join(salida, nombreDetalle), listas); err != nil {
		return fmt.Errorf("escribir el detalle: %w", err)
	}
	fmt.Println(filepath.Join(salida, nombre))
	return nil
}

// escribirDetalle deja las listas por archivo en la Legion:
// el informe cuenta; el detalle nombra, para el fallo.
func escribirDetalle(ruta string, listas fotos.Listas) error {
	var sb strings.Builder
	escribir := func(titulo string, nombres []string) {
		sb.WriteString("[" + titulo + "] " + strconv.Itoa(len(nombres)) + "\n")
		for _, n := range nombres {
			sb.WriteString(fotos.LineaDetalle(n) + "\n")
		}
		sb.WriteString("\n")
	}
	escribir("duplicadas — ya en Immich, candidatas a trash solo con orden", listas.Duplicadas)
	escribir("unicas — Immich no las tiene, candidatas a entrar por la puerta", listas.Unicas)
	escribir("raras — no son foto ni video, candidatas a trash solo con orden", listas.Raras)
	escribir("sin-hash — no se pudo hashear, no son únicas demostradas", listas.SinHash)
	return escribirParte(filepath.Dir(ruta), ruta, []byte(sb.String()))
}
