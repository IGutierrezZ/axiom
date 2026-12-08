package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/dashboard"
)

// uiOptions son las banderas de `axiom ui`.
type uiOptions struct {
	port      int
	noBrowser bool
	// printURL imprime el enlace de sesión de un solo uso en lugar de abrir el navegador (H-03).
	printURL bool
	detach   bool
	path     string
	// postUpdateSync la pone el dashboard viejo al relanzarse tras actualizarse a sí
	// mismo: el proceso nuevo debe quedarse con el MISMO puerto y sincronizar el
	// workspace con los assets de la versión nueva.
	postUpdateSync bool
	// rotateSecret regenera el secreto del panel antes de arrancar (F0-7).
	rotateSecret bool
}

// uiOpen es cómo se entrega la sesión del panel: abriendo el navegador con la página puente,
// imprimiendo el enlace de canje o sin entregar nada.
type uiOpen int

const (
	uiOpenBrowser uiOpen = iota
	uiOpenNone
	uiOpenPrint
)

// open resuelve la entrega pedida: --print-url manda sobre --no-browser.
func (o uiOptions) open() uiOpen {
	switch {
	case o.printURL:
		return uiOpenPrint
	case o.noBrowser:
		return uiOpenNone
	}
	return uiOpenBrowser
}

// postUpdatePortWait es lo que el proceso relanzado espera a que el viejo libere el puerto.
const postUpdatePortWait = 10 * time.Second

func parseUIFlags(args []string) (uiOptions, error) {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	var opts uiOptions
	fs.IntVar(&opts.port, "port", dashboard.DefaultPort, fmt.Sprintf("Puerto de escucha para el servidor web (default: %d)", dashboard.DefaultPort))
	fs.BoolVar(&opts.noBrowser, "no-browser", false, "No abrir automáticamente el navegador")
	fs.BoolVar(&opts.printURL, "print-url", false, "Imprimir el enlace de sesión de un solo uso (caduca en 60 s) en lugar de abrir el navegador; también con el panel ya activo")
	fs.BoolVar(&opts.detach, "detach", false, "Lanzar el servidor en segundo plano sin consola, abrir la ventana y salir")
	fs.StringVar(&opts.path, "path", ".", "Ruta base del espacio de trabajo")
	fs.BoolVar(&opts.postUpdateSync, "post-update-sync", false, "Uso interno: arranque tras una actualización desde el dashboard (mismo puerto y sincronización del workspace)")
	fs.BoolVar(&opts.rotateSecret, "rotate-secret", false, "Regenerar el secreto del panel: invalida todas las sesiones abiertas y sigue arrancando con una sesión nueva")
	if err := fs.Parse(args); err != nil {
		return uiOptions{}, err
	}
	return opts, nil
}
