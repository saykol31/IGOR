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
	// La señal se registra ANTES de arrancar nada (medias
	// repasada 2026-12-15): un SIGTERM durante el arranque
	// cancela el contexto y el apagado sale ordenado, no
	// mata el proceso a mitad de construcción.
	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer parar()
	ig, err := core.Arrancar(base)
	if err != nil {
		return err
	}

	// El monitor y el coordinador avisan por el difusor: el
	// flujo 2 queda conectado (R-6).
	difusor := communication.NuevoDifusor()
	// La outbox persistente del difusor: cada evento se guarda
	// en SQLite antes de repartirse, y un cliente que vuelve
	// recupera lo no confirmado. Si no abre, el difusor sigue
	// en memoria y el arranque lo declara: nada se pierde en
	// silencio.
	var ob *communication.Outbox
	if abierta, err := communication.AbrirOutbox(filepath.Join(ig.Cfg.DirDatos(), "outbox.db")); err != nil {
		ig.Log.Error("la outbox de eventos no abrió (%v): los eventos no persistirán", err)
	} else {
		ob = abierta
		difusor.FijarOutbox(ob)
		ig.Log.Info("outbox de eventos abierta: los eventos persisten y se reponen")
	}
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
	banco := communication.CargarBancoAcuses(filepath.Join(ig.Cfg.DirMemoria(), "acuses_igor.txt"))
	if banco != nil {
		enrutador.FijarBanco(banco)
		ig.Log.Info("banco de acuses cargado: %d frases", banco.Total())
	} else {
		ig.Log.Aviso("sin banco de acuses en memory/: los dos carriles quedan apagados")
	}
	// Los acuses de estado de los trabajos: cada cambio de
	// estado de una tarea se anuncia por el difusor con la
	// frase del banco (o la palabra del estado, sin banco).
	ig.Cola.FijarAvisador(communication.NuevoAvisadorDeTrabajos(difusor, banco))
	servidor := api.NuevoServidor(ig, enrutador, difusor)

	ig.Log.Info("Igor en pie; esperando señales")
	errEscucha := servidor.Escuchar(ctx)
	ig.Log.Info("señal de apagado recibida")
	// Orden: primero Igor (deja de producir eventos),
	// después la outbox que los guarda.
	ig.Cerrar()
	if ob != nil {
		_ = ob.Cerrar()
	}
	return errEscucha
}
