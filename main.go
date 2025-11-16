package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/recrsn/httpeek/proxy"
	"github.com/recrsn/httpeek/store"
	"github.com/recrsn/httpeek/ui"
)

func main() {
	var listenAddr string
	var targetHost string
	var showHelp bool
	var verboseMode bool
	var noColor bool

	flag.StringVar(&listenAddr, "listen", "localhost:8080", "Address to listen on")
	flag.StringVar(&targetHost, "target", "", "Target host to forward requests to")
	flag.BoolVar(&showHelp, "help", false, "Show help")
	flag.BoolVar(&verboseMode, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&noColor, "no-color", false, "Disable colored output")
	flag.Parse()

	if showHelp || targetHost == "" {
		fmt.Println("HTTPeek - HTTP/WebSocket debugging proxy")
		fmt.Println("Usage: httpeek [options]")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  httpeek -target https://api.example.com")
		fmt.Println("  httpeek -listen localhost:9090 -target http://localhost:3000")
		os.Exit(0)
	}

	// Setup signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Create the request store
	requestStore := store.NewRequestStore()

	// Create UI
	app := ui.NewApp(requestStore)
	app.SetProxyInfo(listenAddr, targetHost)

	// Set the global app instance for backward compatibility
	ui.SetGlobalAppInstance(app)

	// Create proxy with the request store
	proxyServer := proxy.NewProxy(listenAddr, targetHost, app.Logger, requestStore)

	// Start proxy in a goroutine
	go func() {
		if verboseMode {
			fmt.Printf("Starting proxy on %s forwarding to %s\n", listenAddr, targetHost)
		}

		if err := proxyServer.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting proxy: %v\n", err)
			os.Exit(1)
		}
	}()

	// Handle signals for graceful shutdown
	go func() {
		<-sigCh
		if verboseMode {
			fmt.Println("Shutting down...")
		}
		os.Exit(0)
	}()

	// Start UI (this blocks until UI exits)
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running UI: %v\n", err)
		os.Exit(1)
	}
}