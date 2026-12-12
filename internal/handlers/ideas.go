package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

type ideaPermissions struct {
	Edit               bool `json:"edit"`
	ChangeStatus       bool `json:"change_status"`
	Comment            bool `json:"comment"`
	EmployeePriority   bool `json:"employee_priority"`
	SupervisorPriority bool `json:"supervisor_priority"`
}

type ideaDetailResponse struct {
	Idea          database.Idea         `json:"idea"`
	Comments      []database.Comment    `json:"comments"`
	Can           ideaPermissions       `json:"can"`
	PriorityScale priorityScaleResponse `json:"priority_scale"`
}

type ideaListResponse struct {
	Ideas         []database.Idea       `json:"ideas"`
	Categories    []string              `json:"categories"`
	PriorityScale priorityScaleResponse `json:"priority_scale"`
}

type createIdeaRequest struct {
	Title            string `json:"title"`
	Description      string `json:"description"`
	Category         string `json:"category"`
	AuthorID         int64  `json:"author_id"`
	EmployeePriority *int   `json:"employee_priority"`
}

type updateIdeaRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Status      string `json:"status"`
	Version     int64  `json:"version"`
}

type priorityRequest struct {
	Value   *int  `json:"value"`
	Version int64 `json:"version"`
}

type commentRequest struct {
	Body string `json:"body"`
}

func (h *Handler) listIdeas(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := database.IdeaFilter{Category: strings.TrimSpace(query.Get("category"))}
	if status := database.IdeaStatus(strings.TrimSpace(query.Get("status"))); status != "" {
		if !status.Valid() {
			writeError(w, http.StatusBadRequest, "invalid", "Ungültiger Status.")
			return
		}
		filter.Status = status
	}
	var err error
	if filter.EmployeePriority, filter.EmployeeUnrated, err = h.parsePriorityFilter(query.Get("employee_priority")); err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	if filter.SupervisorPriority, filter.SupervisorUnrated, err = h.parsePriorityFilter(query.Get("supervisor_priority")); err != nil {
		writeError(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	if value := strings.ToLower(strings.TrimSpace(query.Get("deviation"))); value == "1" || value == "true" || value == "ja" {
		filter.StrongDeviation = true
		filter.DeviationThreshold = h.priorityScale.StrongDeviation()
	}
	sort := database.IdeaSort(strings.TrimSpace(query.Get("sort")))
	if sort == "" {
		sort = database.IdeaSortUpdated
	}
	if !sort.Valid() {
		writeError(w, http.StatusBadRequest, "invalid", "Ungültige Sortierung.")
		return
	}
	ideas, err := h.store.ListIdeas(r.Context(), filter, sort)
	if err != nil {
		writeIdeaError(w, err)
		return
	}
	categories, err := h.store.IdeaCategories(r.Context())
	if err != nil {
		log.Printf("Kategorien konnten nicht geladen werden: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Ideen konnten nicht geladen werden.")
		return
	}
	writeJSON(w, http.StatusOK, ideaListResponse{
		Ideas: ideas, Categories: categories, PriorityScale: h.scaleResponse(),
	})
}

func (h *Handler) getIdea(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	idea, comments, err := h.store.IdeaByID(r.Context(), id)
	if err != nil {
		writeIdeaError(w, err)
		return
	}
	permissions := ideaPermissions{}
	if _, user, authenticated := h.actorFromRequest(r); authenticated {
		permissions = ideaPermissions{
			Edit:               database.CanEditIdea(user, idea),
			ChangeStatus:       database.CanChangeIdeaStatus(user),
			Comment:            true,
			EmployeePriority:   database.CanSetEmployeePriority(user, idea),
			SupervisorPriority: database.CanSetSupervisorPriority(user),
		}
	}
	writeJSON(w, http.StatusOK, ideaDetailResponse{
		Idea: idea, Comments: comments, Can: permissions, PriorityScale: h.scaleResponse(),
	})
}

func (h *Handler) createIdea(w http.ResponseWriter, r *http.Request) {
	var request createIdeaRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.EmployeePriority != nil && !h.priorityScale.Contains(*request.EmployeePriority) {
		writeError(w, http.StatusBadRequest, "invalid",
			"Priorität muss zwischen "+strconv.Itoa(h.priorityScale.Min)+" und "+strconv.Itoa(h.priorityScale.Max)+" liegen.")
		return
	}
	idea, err := h.store.CreateIdea(r.Context(), database.CreateIdeaInput{
		Title: request.Title, Description: request.Description,
		Category: request.Category, AuthorID: request.AuthorID,
		EmployeePriority: request.EmployeePriority,
	})
	if err != nil {
		writeIdeaError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"idea": idea})
}

func (h *Handler) updateIdea(w http.ResponseWriter, r *http.Request) {
	session, actor, ok := h.requireActor(w, r)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	var request updateIdeaRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	idea, err := h.store.UpdateIdea(r.Context(), actor, id, database.UpdateIdeaInput{
		Title: request.Title, Description: request.Description, Category: request.Category,
		Status: database.IdeaStatus(request.Status), Version: request.Version,
	})
	if err != nil {
		writeIdeaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"idea": idea})
}

func (h *Handler) updateEmployeePriority(w http.ResponseWriter, r *http.Request) {
	h.updatePriority(w, r, true)
}

func (h *Handler) updateSupervisorPriority(w http.ResponseWriter, r *http.Request) {
	h.updatePriority(w, r, false)
}

func (h *Handler) updatePriority(w http.ResponseWriter, r *http.Request, employee bool) {
	session, actor, ok := h.requireActor(w, r)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	var request priorityRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.Value != nil && !h.priorityScale.Contains(*request.Value) {
		writeError(w, http.StatusBadRequest, "invalid",
			"Priorität muss zwischen "+strconv.Itoa(h.priorityScale.Min)+" und "+strconv.Itoa(h.priorityScale.Max)+" liegen.")
		return
	}
	var idea database.Idea
	var err error
	if employee {
		idea, err = h.store.UpdateEmployeePriority(r.Context(), actor, id, request.Value, request.Version)
	} else {
		idea, err = h.store.UpdateSupervisorPriority(r.Context(), actor, id, request.Value, request.Version)
	}
	if err != nil {
		writeIdeaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"idea": idea})
}

func (h *Handler) createIdeaComment(w http.ResponseWriter, r *http.Request) {
	session, actor, ok := h.requireActor(w, r)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	var request commentRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	comment, err := h.store.AddIdeaComment(r.Context(), actor, id, request.Body)
	if err != nil {
		writeIdeaError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"comment": comment})
}

func (h *Handler) requireActor(w http.ResponseWriter, r *http.Request) (database.Session, database.User, bool) {
	session, user, ok := h.actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Bitte zuerst einen Namen wählen.")
		return database.Session{}, database.User{}, false
	}
	return session, user, true
}

func (h *Handler) parsePriorityFilter(value string) (*int, bool, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return nil, false, nil
	}
	if value == "none" || value == "null" || value == "unrated" {
		return nil, true, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || !h.priorityScale.Contains(parsed) {
		return nil, false, errors.New("Ungültiger Prioritätsfilter.")
	}
	return &parsed, false, nil
}

func parsePositiveID(w http.ResponseWriter, value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_id", "Ungültige ID.")
		return 0, false
	}
	return id, true
}

func writeIdeaError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, database.ErrValidation):
		writeError(w, http.StatusBadRequest, "invalid", validationMessage(err))
	case errors.Is(err, database.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Eintrag nicht gefunden.")
	case errors.Is(err, database.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Für diese Aktion fehlt die Berechtigung.")
	case errors.Is(err, database.ErrVersionConflict):
		writeError(w, http.StatusConflict, "version_conflict", "Der Eintrag wurde zwischenzeitlich geändert. Bitte neu laden.")
	default:
		log.Printf("Ideenaktion fehlgeschlagen: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Änderung konnte nicht gespeichert werden.")
	}
}
