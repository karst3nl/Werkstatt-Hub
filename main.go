package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
	"github.com/karst3nl/werkstatt-hub/internal/handlers"
	"github.com/karst3nl/werkstatt-hub/internal/system"
)

//go:embed web
var assets embed.FS

var version = "development"

func main() {
	addr := flag.String("addr", envOr(system.AddrEnvironment, "127.0.0.1:8080"), "Listen-Adresse, zum Beispiel 0.0.0.0:8080")
	dataDir := flag.String("data-dir", "", "Datenverzeichnis für Datenbank und lokale Dateien (oder "+system.DataDirEnvironment+")")
	migrateOnly := flag.Bool("migrate-only", false, "Datenbankmigrationen anwenden und ohne HTTP-Server beenden")
	showVersion := flag.Bool("version", false, "Build-Version ausgeben und beenden")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	started := time.Now()
	directory, err := system.PrepareDataDir(*dataDir)
	if err != nil {
		log.Fatal(err)
	}
	databasePath := filepath.Join(directory, "werkstatt-hub.sqlite")
	db, err := database.OpenWithMigration(databasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if *migrateOnly {
		log.Printf("Datenbank bereit: %s (Schema %d)", databasePath, database.CurrentSchema)
		return
	}

	web, err := fs.Sub(assets, "web")
	if err != nil {
		log.Fatal(err)
	}
	app := handlers.New(db, version, databasePath, started)
	mux := http.NewServeMux()
	app.Register(mux)
	mux.Handle("GET /", staticCache(handlers.StaticSite(web)))

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Werkstatt-Hub %s: http://%s", version, *addr)
	log.Printf("Datenbank: %s (Schema %d)", databasePath, database.CurrentSchema)

	signals, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	serverDone := make(chan error, 1)
	go func() { serverDone <- server.ListenAndServe() }()

	select {
	case err = <-serverDone:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-signals.Done():
		log.Print("Server wird beendet; laufende Anfragen werden abgeschlossen.")
		shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err = server.Shutdown(shutdown); err != nil {
			log.Printf("Zeitlimit beim Beenden erreicht: %v", err)
			_ = server.Close()
		}
		log.Print("Server beendet.")
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
