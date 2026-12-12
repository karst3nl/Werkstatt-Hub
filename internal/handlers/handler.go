// Package handlers enthält die HTTP-Schnittstelle der Anwendung. Jede Route
// liefert entweder eine statische Seite aus web/ oder JSON für die Oberfläche.
package handlers

import (
	"net/http"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
	"github.com/karst3nl/werkstatt-hub/internal/system"
)

// Options steuert Sitzungsdauer, Cookie-Sicherheit, Prioritätsskala und Fristen.
type Options struct {
	SessionTTL    time.Duration
	SecureCookies bool
	PriorityScale system.PriorityScale
	Location      *time.Location
	ReminderDays  int
}

// Handler bündelt die gemeinsamen Abhängigkeiten aller HTTP-Routen.
type Handler struct {
	store         *database.Store
	version       string
	databasePath  string
	started       time.Time
	sessionTTL    time.Duration
	secureCookies bool
	priorityScale system.PriorityScale
	location      *time.Location
	reminderDays  int
}

// New erzeugt einen Handler für die laufende Anwendung.
func New(store *database.Store, version, databasePath string, started time.Time, options Options) *Handler {
	if options.SessionTTL <= 0 {
		options.SessionTTL = 12 * time.Hour
	}
	if !options.PriorityScale.Valid() {
		options.PriorityScale = system.PriorityScale{Min: 1, Max: 5}
	}
	if options.Location == nil {
		options.Location = time.UTC
	}
	if options.ReminderDays <= 0 {
		options.ReminderDays = 3
	}
	return &Handler{
		store:         store,
		version:       version,
		databasePath:  databasePath,
		started:       started,
		sessionTTL:    options.SessionTTL,
		secureCookies: options.SecureCookies,
		priorityScale: options.PriorityScale,
		location:      options.Location,
		reminderDays:  options.ReminderDays,
	}
}

// Register hängt alle JSON-Routen an den übergebenen Mux. Statische Dateien
// werden separat in main.go registriert.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/dashboard", h.dashboard)

	mux.HandleFunc("GET /api/users", h.publicUsers)
	mux.HandleFunc("GET /api/session/actor", h.sessionActor)
	mux.HandleFunc("POST /api/session/name", h.setNameSession)
	mux.HandleFunc("DELETE /api/session/name", h.clearNameSession)

	mux.HandleFunc("GET /api/ideas", h.listIdeas)
	mux.HandleFunc("POST /api/ideas", h.createIdea)
	mux.HandleFunc("GET /api/ideas/{id}", h.getIdea)
	mux.HandleFunc("PUT /api/ideas/{id}", h.updateIdea)
	mux.HandleFunc("PUT /api/ideas/{id}/employee-priority", h.updateEmployeePriority)
	mux.HandleFunc("PUT /api/ideas/{id}/supervisor-priority", h.updateSupervisorPriority)
	mux.HandleFunc("POST /api/ideas/{id}/comments", h.createIdeaComment)

	mux.HandleFunc("GET /api/tasks", h.listTasks)
	mux.HandleFunc("POST /api/tasks", h.createTask)
	mux.HandleFunc("GET /api/tasks/{id}", h.getTask)
	mux.HandleFunc("PUT /api/tasks/{id}", h.updateTask)
	mux.HandleFunc("PUT /api/tasks/{id}/status", h.updateTaskStatus)
	mux.HandleFunc("PUT /api/tasks/{id}/employee-priority", h.updateTaskEmployeePriority)
	mux.HandleFunc("PUT /api/tasks/{id}/supervisor-priority", h.updateTaskSupervisorPriority)
	mux.HandleFunc("POST /api/tasks/{id}/comments", h.createTaskComment)

	mux.HandleFunc("GET /api/admin/session", h.adminSession)
	mux.HandleFunc("POST /api/admin/login", h.adminLogin)
	mux.HandleFunc("POST /api/admin/logout", h.adminLogout)
	mux.HandleFunc("POST /api/admin/password", h.adminChangePassword)
	mux.HandleFunc("GET /api/admin/users", h.adminListUsers)
	mux.HandleFunc("POST /api/admin/users", h.adminCreateUser)
	mux.HandleFunc("PUT /api/admin/users/{id}", h.adminUpdateUser)
	mux.HandleFunc("DELETE /api/admin/users/{id}", h.adminDeleteUser)
}
