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
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"igor/internal/contrato"
	"igor/internal/fotos"
	"igor/internal/tools/remote"
)

// consultaInventario trae de la base, por activo vivo: ruta,
// hash, rostros, caracteres OCR y si la EXIF trae cámara.
// Los ojos son los de Immich; la mano solo los lee.
const consultaInventario = `SELECT a."originalPath", encode(a.checksum,'hex'), ` +
	`(SELECT count(*) FROM asset_face f WHERE f."assetId" = a.id), ` +
	`COALESCE((SELECT sum(length(o.text)) FROM asset_ocr o WHERE o."assetId" = a.id), 0), ` +
	`CASE WHEN e.make IS NULL AND e.model IS NULL THEN 0 ELSE 1 END ` +
	`FROM asset a LEFT JOIN asset_exif e ON e."assetId" = a.id ` +
	`WHERE a."deletedAt" IS NULL`

// prefijoEnBase es como la base nombra la biblioteca dentro
// del contenedor de Immich; en el disco de la Legion la misma
// carpeta es la que nombra la bandera -biblioteca.
const prefijoEnBase = "/data/library/"

// leerRegistros lee el catálogo de Immich. Cada línea trae
// ruta|hash|caras|letras|camara; la ruta puede contener '|',
// así que los campos se cortan desde la derecha.
func leerRegistros(ctx context.Context, contenedor string) ([]fotos.Registro, error) {
	salida, err := exec.CommandContext(ctx, "docker", "exec", contenedor,
		"psql", "-U", "postgres", "-d", "immich", "-t", "-A", "-F", "|",
		"-v", "ON_ERROR_STOP=1", "-c", consultaInventario).Output()
	if err != nil {
		return nil, fmt.Errorf("leer el catálogo de Immich: %w", err)
	}
	var registros []fotos.Registro
	for _, linea := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		if linea == "" {
			continue
		}
		partes := strings.Split(linea, "|")
		if len(partes) < 5 {
			return nil, fmt.Errorf("línea de catálogo ilegible: %q", linea)
		}
		n := len(partes)
		caras, e1 := strconv.Atoi(partes[n-3])
		letras, e2 := strconv.Atoi(partes[n-2])
		if e1 != nil || e2 != nil {
			return nil, fmt.Errorf("línea de catálogo ilegible: %q", linea)
		}
		ruta := strings.TrimPrefix(strings.Join(partes[:n-4], "|"), prefijoEnBase)
		registros = append(registros, fotos.Registro{
			Ruta:     ruta,
			Checksum: partes[n-4],
			Caras:    caras,
			Letras:   letras,
			Camara:   partes[n-1] == "1",
		})
	}
	return registros, nil
}

// caminarBiblioteca lista los archivos reales de la carpeta
// library/, con su tamaño. Los marcadores .immich son del
// propio Immich, no fotos: se saltan.
func caminarBiblioteca(dir string) ([]fotos.Archivo, error) {
	var archivos []fotos.Archivo
	err := filepath.WalkDir(dir, func(ruta string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() || e.Name() == ".immich" {
			return nil
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, ruta)
		if err != nil {
			return err
		}
		archivos = append(archivos, fotos.Archivo{
			Ruta:  filepath.ToSlash(rel),
			Bytes: uint64(info.Size()),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("caminar la biblioteca: %w", err)
	}
	return archivos, nil
}

// hashear devuelve el SHA-1 de un archivo, el mismo hash que
// Immich guarda en su base: el oráculo ya quedó verificado
// contra el disco el día del reconocimiento.
func hashear(ruta string) (string, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return "", err
	}
	defer f.Close()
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
	archivos, err := caminarBiblioteca(biblioteca)
	if err != nil {
		return contrato.InventarioFotos{}, fotos.Listas{}, err
	}
	enBase := make(map[string]bool, len(registros))
	for _, r := range registros {
		enBase[r.Ruta] = true
	}
	hashes := map[string]string{}
	var notas []string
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
	if err := os.MkdirAll(salida, 0o755); err != nil {
		return fmt.Errorf("crear la salida: %w", err)
	}
	crudo, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		return fmt.Errorf("codificar: %w", err)
	}
	if err := os.WriteFile(filepath.Join(salida, nombre), crudo, 0o644); err != nil {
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
			sb.WriteString(n + "\n")
		}
		sb.WriteString("\n")
	}
	escribir("duplicadas — ya en Immich, candidatas a trash solo con orden", listas.Duplicadas)
	escribir("unicas — Immich no las tiene, candidatas a entrar por la puerta", listas.Unicas)
	escribir("raras — no son foto ni video, candidatas a trash solo con orden", listas.Raras)
	return os.WriteFile(ruta, []byte(sb.String()), 0o644)
}
