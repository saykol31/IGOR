// Entrada única de Igor: arranca el coordinador y espera la señal de apagado.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"igor/internal/api"
	"igor/internal/communication"
	"igor/internal/core"
)

// Uso:
//
//	igor [-base /Igor]   (o IGOR_HOME)
func main() {
	base := flag.String("base", os.Getenv("IGOR_HOME"), "directorio base de Igor (config.json, memory/, models/)")
	flag.Parse()
	if *base == "" {
		*base = "."
	}
	if err := correr(*base); err != nil {
		fmt.Fprintln(os.Stderr, "igor:", err)
		os.Exit(1)
	}
}

func correr(base string) error {
	ig, err := core.Arrancar(base)
	if err != nil {
		return err
	}
	defer ig.Cerrar()

	// El monitor y el coordinador avisan por el difusor: el
	// flujo 2 queda conectado (R-6).
	difusor := communication.NuevoDifusor()
	ig.Monitor.FijarAvisador(difusor)
	ig.Coordinador.FijarAvisador(difusor)
	if ig.VigiaContador != nil {
		ig.VigiaContador.FijarAvisador(difusor)
	}
	enrutador := communication.NuevoEnrutador(ig.Coordinador, difusor)
	// El banco de acuses (patrón de los dos carriles): si
	// memory/acuses_igor.txt está en la base, el enrutador acusa
	// recibo al instante por el difusor, sin pasar por el
	// modelo. Sin archivo no hay acuses, y el arranque lo dice.
	if banco := communication.CargarBancoAcuses(filepath.Join(ig.Cfg.DirMemoria(), "acuses_igor.txt")); banco != nil {
		enrutador.FijarBanco(banco)
		ig.Log.Info("banco de acuses cargado: %d frases", banco.Total())
	} else {
		ig.Log.Aviso("sin banco de acuses en memory/: los dos carriles quedan apagados")
	}
	servidor := api.NuevoServidor(ig, enrutador, difusor)

	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer parar()
	ig.Log.Info("Igor en pie; esperando señales")
	if err := servidor.Escuchar(ctx); err != nil {
		return err
	}
	ig.Log.Info("señal de apagado recibida")
	return nil
}
