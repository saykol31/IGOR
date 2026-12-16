// El recolector de la Legion: las manos sin IA.
// Programa mínimo y determinista que vive en la Legion: no piensa,
// no decide, no inventa. Solo mira y anota.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"igor/internal/utilidades"
	"os"
	"path/filepath"
	"strings"
	"time"

	"igor/internal/tools/remote"
)

// Corrida corta cada 5 días; corrida larga mensual.
// Cada corrida deja una instantánea con fecha en la Legion.
//
// Uso:
//
//	recolector -salida /Igor/instantaneas [-larga] [-discos /dev/sda,/dev/nvme0n1]
//	           [-jellyfin http://127.0.0.1:8096]
//	recolector -fotos -biblioteca /ruta/a/immich-library/library
//	           -salida /Igor/instantaneas
//	recolector -ingresar -biblioteca /ruta/a/immich-library/library
//	           -salida /Igor/instantaneas [-limite 5]
//	recolector -red -salida /Igor/instantaneas
//	recolector -servicios -salida /Igor/instantaneas
//	recolector -contador -salida /Igor/instantaneas
//
// modosRecolector son los modos de una corrida: sin ninguno
// es la instantánea; con uno, ese modo; con más de uno, error.
type modosRecolector struct {
	fotos, ingresar, red, multimedia, servicios, contador bool
	larga                                                 bool // solo modifica la instantánea sin modo
}

// validarModos para la corrida antes de tocar nada si la
// combinación no vale (bajas familia 9): dos modos no se
// resuelven por precedencia silenciosa, un argumento
// posicional no se ignora y -larga con un modo no se pierde
// en silencio. El error nombra lo que vino mal.
func validarModos(m modosRecolector, posicionales []string) error {
	var activos []string
	for _, modo := range []struct {
		nombre string
		activo bool
	}{
		{"-fotos", m.fotos},
		{"-ingresar", m.ingresar},
		{"-red", m.red},
		{"-multimedia", m.multimedia},
		{"-servicios", m.servicios},
		{"-contador", m.contador},
	} {
		if modo.activo {
			activos = append(activos, modo.nombre)
		}
	}
	var problemas []string
	if len(activos) > 1 {
		problemas = append(problemas, "modos incompatibles: "+strings.Join(activos, ", ")+" a la vez; un modo por corrida")
	}
	if m.larga && len(activos) == 1 {
		problemas = append(problemas, "-larga solo vale con la instantánea (sin modo) y vino con "+activos[0])
	}
	if len(posicionales) > 0 {
		problemas = append(problemas, "argumentos posicionales no aceptados: "+strings.Join(posicionales, " "))
	}
	if len(problemas) > 0 {
		return fmt.Errorf("%s", strings.Join(problemas, "; "))
	}
	return nil
}

func main() {
	salida := flag.String("salida", utilidades.Getenv("RECOLECTOR_DIR", "instantaneas"), "directorio donde dejar la instantánea")
	larga := flag.Bool("larga", false, "corrida larga (ventana de diario de 30 días)")
	discosTxt := flag.String("discos", os.Getenv("RECOLECTOR_DISCOS"), "discos a mirar, separados por comas (vacío = descubrir)")
	urlJellyfin := flag.String("jellyfin", utilidades.Getenv("IGOR_JELLYFIN_URL", "http://127.0.0.1:8096"), "dirección de Jellyfin")
	modoFotos := flag.Bool("fotos", false, "inventariar la biblioteca de Immich en vez de tomar la instantánea")
	biblioteca := flag.String("biblioteca", os.Getenv("RECOLECTOR_BIBLIOTECA"), "carpeta library/ de Immich en este disco (modo fotos)")
	contenedor := flag.String("contenedor", "immich_postgres", "contenedor de la base de Immich (modo fotos)")
	modoIngresar := flag.Bool("ingresar", false, "pasar las únicas del último inventario a Immich por su API")
	modoRed := flag.Bool("red", false, "censar los dispositivos de la red local en vez de tomar la instantánea")
	modoMultimedia := flag.Bool("multimedia", false, "inventariar el catálogo de Jellyfin por su API en vez de tomar la instantánea")
	modoServicios := flag.Bool("servicios", false, "tomar el pulso de los servicios de esta máquina y dejarlo como instantánea vigente")
	modoContador := flag.Bool("contador", false, "dejar una copia del CSV de la corriente en la carpeta de instantáneas, para el brazo")
	fuenteContador := flag.String("fuente-contador", "/Igor/contador/DailyData.csv", "el CSV de la corriente que la cadena de SMT alimenta (modo contador)")
	rutaLlaveJellyfin := flag.String("llave-jellyfin", utilidades.Getenv("JELLYFIN_LLAVE", "/Igor/jellyfin.key"), "archivo con la llave API de Jellyfin (modo multimedia)")
	urlImmich := flag.String("immich", "http://127.0.0.1:2283", "dirección de Immich (modo ingresar)")
	rutaLlave := flag.String("llave", utilidades.Getenv("INVENTARIO_LLAVE", "/Igor/immich.key"), "archivo con la llave API de Immich (modo ingresar)")
	limite := flag.Int("limite", 0, "ingresar como máximo N únicas (0 = todas; para la prueba corta)")
	flag.Parse()

	if err := validarModos(modosRecolector{
		fotos: *modoFotos, ingresar: *modoIngresar, red: *modoRed,
		multimedia: *modoMultimedia, servicios: *modoServicios,
		contador: *modoContador, larga: *larga,
	}, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "recolector:", err)
		flag.Usage()
		os.Exit(2)
	}

	if *modoContador {
		if err := correrContador(*salida, *fuenteContador); err != nil {
			fmt.Fprintln(os.Stderr, "recolector:", err)
			os.Exit(1)
		}
		return
	}

	if *modoServicios {
		if err := correrServicios(*salida); err != nil {
			fmt.Fprintln(os.Stderr, "recolector:", err)
			os.Exit(1)
		}
		return
	}

	if *modoMultimedia {
		if err := correrMultimedia(*salida, *urlJellyfin, *rutaLlaveJellyfin); err != nil {
			fmt.Fprintln(os.Stderr, "recolector:", err)
			os.Exit(1)
		}
		return
	}

	if *modoRed {
		if err := correrCenso(*salida); err != nil {
			fmt.Fprintln(os.Stderr, "recolector:", err)
			os.Exit(1)
		}
		return
	}

	if *modoIngresar {
		if *biblioteca == "" {
			fmt.Fprintln(os.Stderr, "recolector: el modo ingresar pide -biblioteca con la carpeta library/ de Immich")
			os.Exit(1)
		}
		if err := correrIngreso(*salida, *biblioteca, *urlImmich, *rutaLlave, *limite); err != nil {
			fmt.Fprintln(os.Stderr, "recolector:", err)
			os.Exit(1)
		}
		return
	}

	if *modoFotos {
		if *biblioteca == "" {
			fmt.Fprintln(os.Stderr, "recolector: el modo fotos pide -biblioteca con la carpeta library/ de Immich")
			os.Exit(1)
		}
		if err := correrInventario(*salida, *biblioteca, *contenedor); err != nil {
			fmt.Fprintln(os.Stderr, "recolector:", err)
			os.Exit(1)
		}
		return
	}

	var discos []string
	if *discosTxt != "" {
		discos = strings.Split(*discosTxt, ",")
	}
	ventana := 5 * 24 * time.Hour
	if *larga {
		ventana = 30 * 24 * time.Hour
	}
	inst := tomarInstantanea(context.Background(), opciones{
		larga: *larga, urlJellyfin: *urlJellyfin, discos: discos, desde: ventana,
	})

	if err := utilidades.AsegurarDirectorioPrivado(*salida); err != nil {
		fmt.Fprintln(os.Stderr, "recolector: crear la salida:", err)
		os.Exit(1)
	}
	crudo, err := json.MarshalIndent(inst, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "recolector: codificar:", err)
		os.Exit(1)
	}
	nombre := remote.NombreInstantanea(inst.Fecha)
	ruta := filepath.Join(*salida, nombre)
	if err := escribirParte(*salida, ruta, crudo); err != nil {
		fmt.Fprintln(os.Stderr, "recolector: escribir:", err)
		os.Exit(1)
	}
	fmt.Println(ruta)
}
