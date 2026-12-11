package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

type module struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Stage       string `json:"stage"`
	Path        string `json:"path,omitempty"`
}

type systemInfo struct {
	Version       string `json:"version"`
	Schema        int    `json:"schema"`
	Database      string `json:"database"`
	StartedAt     string `json:"started_at"`
	UptimeSeconds int64  `json:"uptime_seconds"`
	Users         int    `json:"users"`
}

type dashboardResponse struct {
	App      string     `json:"app"`
	Version  string     `json:"version"`
	NextStep string     `json:"next_step"`
	Modules  []module   `json:"modules"`
	System   systemInfo `json:"system"`
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	users, err := h.store.CountUsers(ctx)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Datenbank nicht erreichbar"})
		return
	}
	response := dashboardResponse{
		App:      "Werkstatt-Hub",
		Version:  h.version,
		NextStep: "Aufgabenboard und Erinnerungen",
		Modules: []module{
			{ID: "ideas", Name: "Ideenboard", Description: "Vorschläge sammeln, besprechen und priorisieren.", Stage: "aktiv", Path: "/ideas.html"},
			{ID: "tasks", Name: "Aufgabenboard", Description: "Aufgaben zuweisen, Fälligkeiten behalten und abnehmen.", Stage: "geplant"},
			{ID: "tools", Name: "Werkzeugbestand", Description: "Zustand, Meldungen und Anschaffungen im Blick behalten.", Stage: "geplant"},
			{ID: "materials", Name: "Verbrauchsmaterial", Description: "Bestand prüfen und rechtzeitig nachbestellen.", Stage: "geplant"},
			{ID: "maintenance", Name: "Werkstattwartung", Description: "Wiederkehrende Wartungen planen und dokumentieren.", Stage: "geplant"},
			{ID: "suggestions", Name: "Kummerkasten", Description: "Anliegen vertraulich an Vorgesetzte richten.", Stage: "geplant"},
		},
		System: systemInfo{
			Version:       h.version,
			Schema:        database.CurrentSchema,
			Database:      h.databasePath,
			StartedAt:     h.started.UTC().Format(time.RFC3339),
			UptimeSeconds: int64(time.Since(h.started).Seconds()),
			Users:         users,
		},
	}
	writeJSON(w, http.StatusOK, response)
}
