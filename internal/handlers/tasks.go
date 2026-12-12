package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

type taskView struct {
	database.Task
	DueState string `json:"due_state"`
}

type taskPermissions struct {
	Edit               bool `json:"edit"`
	Comment            bool `json:"comment"`
	EmployeePriority   bool `json:"employee_priority"`
	SupervisorPriority bool `json:"supervisor_priority"`
	ChangeStatus       bool `json:"change_status"`
	Accept             bool `json:"accept"`
	Reopen             bool `json:"reopen"`
}

type taskListResponse struct {
	Tasks         []taskView            `json:"tasks"`
	PriorityScale priorityScaleResponse `json:"priority_scale"`
}

type taskDetailResponse struct {
	Task          taskView              `json:"task"`
	Comments      []database.Comment    `json:"comments"`
	Can           taskPermissions       `json:"can"`
	PriorityScale priorityScaleResponse `json:"priority_scale"`
}

type createTaskRequest struct {
	Title              string `json:"title"`
	Description        string `json:"description"`
	AssigneeID         int64  `json:"assignee_id"`
	CreatorID          int64  `json:"creator_id"`
	DueDate            string `json:"due_date"`
	SupervisorPriority *int   `json:"supervisor_priority"`
}

type updateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	AssigneeID  int64  `json:"assignee_id"`
	DueDate     string `json:"due_date"`
	Version     int64  `json:"version"`
}

type taskStatusRequest struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (h *Handler) taskView(task database.Task) taskView {
	return taskView{Task: task, DueState: h.dueState(task.DueDate)}
}

func (h *Handler) dueState(dueDate string) string {
	due, err := time.ParseInLocation("2006-01-02", dueDate, h.location)
	if err != nil {
		return "later"
	}
	now := time.Now().In(h.location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, h.location)
	switch {
	case due.Before(today):
		return "overdue"
	case due.Equal(today):
		return "today"
	case due.Before(today.AddDate(0, 0, h.reminderDays+1)):
		return "soon"
	default:
		return "later"
	}
}

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	filter := database.TaskFilter{}
	if r.URL.Query().Get("mine") == "1" {
		_, actor, ok := h.requireActor(w, r)
		if !ok {
			return
		}
		id := actor.ID
		filter.AssigneeID = &id
	}
	tasks, err := h.store.ListTasks(r.Context(), filter)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	response := make([]taskView, 0, len(tasks))
	for _, task := range tasks {
		response = append(response, h.taskView(task))
	}
	writeJSON(w, http.StatusOK, taskListResponse{Tasks: response, PriorityScale: h.scaleResponse()})
}

func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	task, comments, err := h.store.TaskByID(r.Context(), id)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	permissions := taskPermissions{}
	if _, actor, authenticated := h.actorFromRequest(r); authenticated {
		permissions = taskPermissionsFor(actor, task)
	}
	writeJSON(w, http.StatusOK, taskDetailResponse{
		Task: h.taskView(task), Comments: comments, Can: permissions, PriorityScale: h.scaleResponse(),
	})
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	session, actor, ok := h.requireSupervisor(w, r)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	var request createTaskRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.SupervisorPriority != nil && !h.priorityScale.Contains(*request.SupervisorPriority) {
		writeError(w, http.StatusBadRequest, "invalid", h.priorityRangeMessage())
		return
	}
	task, err := h.store.CreateTask(r.Context(), actor.ID, database.CreateTaskInput{
		Title: request.Title, Description: request.Description,
		AssigneeID: request.AssigneeID, CreatorID: request.CreatorID,
		DueDate: request.DueDate, SupervisorPriority: request.SupervisorPriority,
	})
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, h.taskView(task))
}

func (h *Handler) updateTask(w http.ResponseWriter, r *http.Request) {
	session, actor, ok := h.requireSupervisor(w, r)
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
	var request updateTaskRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	task, err := h.store.UpdateTask(r.Context(), actor, id, database.UpdateTaskInput{
		Title: request.Title, Description: request.Description,
		AssigneeID: request.AssigneeID, DueDate: request.DueDate, Version: request.Version,
	})
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.taskView(task))
}

func (h *Handler) updateTaskStatus(w http.ResponseWriter, r *http.Request) {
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
	var request taskStatusRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	task, err := h.store.UpdateTaskStatus(r.Context(), actor, id, database.TaskStatus(request.Status), request.Version)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.taskView(task))
}

func (h *Handler) updateTaskEmployeePriority(w http.ResponseWriter, r *http.Request) {
	h.updateTaskPriority(w, r, true)
}

func (h *Handler) updateTaskSupervisorPriority(w http.ResponseWriter, r *http.Request) {
	h.updateTaskPriority(w, r, false)
}

func (h *Handler) updateTaskPriority(w http.ResponseWriter, r *http.Request, employee bool) {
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
		writeError(w, http.StatusBadRequest, "invalid", h.priorityRangeMessage())
		return
	}
	var task database.Task
	var err error
	if employee {
		task, err = h.store.UpdateTaskEmployeePriority(r.Context(), actor, id, request.Value, request.Version)
	} else {
		task, err = h.store.UpdateTaskSupervisorPriority(r.Context(), actor, id, request.Value, request.Version)
	}
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.taskView(task))
}

func (h *Handler) createTaskComment(w http.ResponseWriter, r *http.Request) {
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
	comment, err := h.store.AddTaskComment(r.Context(), actor, id, request.Body)
	if err != nil {
		writeTaskError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"comment": comment})
}

func (h *Handler) requireSupervisor(w http.ResponseWriter, r *http.Request) (database.Session, database.User, bool) {
	session, actor, ok := h.requireActor(w, r)
	if !ok {
		return database.Session{}, database.User{}, false
	}
	if actor.Role != database.RoleAdmin && actor.Role != database.RoleSupervisor {
		writeError(w, http.StatusForbidden, "forbidden", "Nur Vorgesetzte und Admins dürfen Aufgaben verwalten.")
		return database.Session{}, database.User{}, false
	}
	return session, actor, true
}

func taskPermissionsFor(actor database.User, task database.Task) taskPermissions {
	adminOrSupervisor := actor.Role == database.RoleAdmin || actor.Role == database.RoleSupervisor
	changeStatus := actor.ID == task.AssigneeID || adminOrSupervisor
	if task.Status == database.TaskStatusDone {
		changeStatus = adminOrSupervisor
	}
	return taskPermissions{
		Edit:               adminOrSupervisor && task.Status != database.TaskStatusDone,
		Comment:            true,
		EmployeePriority:   database.CanSetTaskEmployeePriority(actor, task),
		SupervisorPriority: database.CanSetTaskSupervisorPriority(actor),
		ChangeStatus:       changeStatus,
		Accept:             adminOrSupervisor && task.Status == database.TaskStatusReview,
		Reopen:             adminOrSupervisor && task.Status == database.TaskStatusDone,
	}
}

func (h *Handler) priorityRangeMessage() string {
	return "Priorität muss zwischen " + strconv.Itoa(h.priorityScale.Min) + " und " + strconv.Itoa(h.priorityScale.Max) + " liegen."
}

func writeTaskError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, database.ErrValidation):
		writeError(w, http.StatusBadRequest, "invalid", validationMessage(err))
	case errors.Is(err, database.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Aufgabe nicht gefunden.")
	case errors.Is(err, database.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Für diese Aktion fehlt die Berechtigung.")
	case errors.Is(err, database.ErrVersionConflict):
		writeError(w, http.StatusConflict, "version_conflict", "Die Aufgabe wurde zwischenzeitlich geändert. Bitte neu laden.")
	case errors.Is(err, database.ErrTaskCompleted):
		writeError(w, http.StatusConflict, "task_completed", "Erledigte Aufgabe zuerst wieder öffnen.")
	case errors.Is(err, database.ErrInvalidStatus):
		writeError(w, http.StatusConflict, "invalid_status", "Dieser Statuswechsel ist nicht erlaubt.")
	default:
		log.Printf("Aufgabenaktion fehlgeschlagen: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Änderung konnte nicht gespeichert werden.")
	}
}
