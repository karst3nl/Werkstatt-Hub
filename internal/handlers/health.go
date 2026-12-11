package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

type healthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Schema    int    `json:"schema"`
	CheckedAt string `json:"checked_at"`
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	response := healthResponse{
		Status:    "ok",
		Version:   h.version,
		Schema:    database.CurrentSchema,
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
	}
	status := http.StatusOK
	if err := h.db.PingContext(ctx); err != nil {
		response.Status = "error"
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, response)
}
