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

type dashboardStats struct {
	Users        int `json:"users"`
	Ideas        int `json:"ideas"`
	OpenTasks    int `json:"open_tasks"`
	OverdueTasks int `json:"overdue_tasks"`
}

type dashboardResponse struct {
	App           string          `json:"app"`
	Version       string          `json:"version"`
	NextStep      string          `json:"next_step"`
	Stats         dashboardStats  `json:"stats"`
	RecentIdeas   []database.Idea `json:"recent_ideas"`
	UpcomingTasks []taskView      `json:"upcoming_tasks"`
	Modules       []module        `json:"modules"`
	System        systemInfo      `json:"system"`
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	users, err := h.store.CountUsers(ctx)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Datenbank nicht erreichbar"})
		return
	}
	ideas, err := h.store.ListIdeas(ctx, database.IdeaFilter{}, database.IdeaSortUpdated)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Datenbank nicht erreichbar"})
		return
	}
	tasks, err := h.store.ListTasks(ctx, database.TaskFilter{})
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Datenbank nicht erreichbar"})
		return
	}
	recentIdeas := ideas
	if len(recentIdeas) > 3 {
		recentIdeas = recentIdeas[:3]
	}
	openTasks := 0
	overdueTasks := 0
	upcomingTasks := make([]taskView, 0, 3)
	for _, task := range tasks {
		if task.Status == database.TaskStatusDone {
			continue
		}
		openTasks++
		view := h.taskView(task)
		if view.DueState == "overdue" {
			overdueTasks++
		}
		if len(upcomingTasks) < 3 {
			upcomingTasks = append(upcomingTasks, view)
		}
	}
	response := dashboardResponse{
		App:      "Werkstatt-Hub",
		Version:  h.version,
		NextStep: "Werkzeugbestand und Verbrauchsmaterial",
		Stats: dashboardStats{
			Users: users, Ideas: len(ideas), OpenTasks: openTasks, OverdueTasks: overdueTasks,
		},
		RecentIdeas:   recentIdeas,
		UpcomingTasks: upcomingTasks,
		Modules: []module{
			{ID: "ideas", Name: "Ideenboard", Description: "Vorschläge sammeln, besprechen und priorisieren.", Stage: "aktiv", Path: "/ideas.html"},
			{ID: "tasks", Name: "Aufgabenboard", Description: "Aufgaben zuweisen, Fälligkeiten behalten und abnehmen.", Stage: "aktiv", Path: "/tasks.html"},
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
