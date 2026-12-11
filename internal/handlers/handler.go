// Package handlers enthält die HTTP-Schnittstelle der Anwendung. Jede Route
// liefert entweder eine statische Seite aus web/ oder JSON für die Oberfläche.
package handlers

import (
	"database/sql"
	"net/http"
	"time"
)

// Handler bündelt die gemeinsamen Abhängigkeiten aller HTTP-Routen.
type Handler struct {
	db           *sql.DB
	version      string
	databasePath string
	started      time.Time
}

// New erzeugt einen Handler für die laufende Anwendung.
func New(db *sql.DB, version, databasePath string, started time.Time) *Handler {
	return &Handler{db: db, version: version, databasePath: databasePath, started: started}
}

// Register hängt alle JSON-Routen an den übergebenen Mux. Statische Dateien
// werden separat in main.go registriert.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/dashboard", h.dashboard)
}
