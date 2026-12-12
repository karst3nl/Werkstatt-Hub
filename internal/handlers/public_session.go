package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

type priorityScaleResponse struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type actorResponse struct {
	Authenticated bool                  `json:"authenticated"`
	Kind          string                `json:"kind,omitempty"`
	User          *userResponse         `json:"user,omitempty"`
	CSRFToken     string                `json:"csrf_token,omitempty"`
	PriorityScale priorityScaleResponse `json:"priority_scale"`
}

type selectUserResponse struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Role              string `json:"role"`
	RoleLabel         string `json:"role_label"`
	EmployeeType      string `json:"employee_type"`
	EmployeeTypeLabel string `json:"employee_type_label"`
}

type nameSessionRequest struct {
	UserID int64 `json:"user_id"`
}

func (h *Handler) scaleResponse() priorityScaleResponse {
	return priorityScaleResponse{Min: h.priorityScale.Min, Max: h.priorityScale.Max}
}

func (h *Handler) actorFromRequest(r *http.Request) (database.Session, database.User, bool) {
	if session, ok := h.adminSessionFromRequest(r); ok && !session.User.MustChangePassword {
		return session, session.User, true
	}
	if session, ok := h.sessionFromRequest(r, nameSessionCookieName, database.SessionKindName); ok {
		return session, session.User, true
	}
	return database.Session{}, database.User{}, false
}

func (h *Handler) sessionActor(w http.ResponseWriter, r *http.Request) {
	response := actorResponse{Authenticated: false, PriorityScale: h.scaleResponse()}
	if session, user, ok := h.actorFromRequest(r); ok {
		response.Authenticated = true
		response.Kind = session.Kind
		response.User = userPtr(user)
		response.CSRFToken = session.CSRF
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) publicUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ActiveUsers(r.Context())
	if err != nil {
		log.Printf("Benutzerliste nicht lesbar: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Benutzer konnten nicht geladen werden.")
		return
	}
	response := make([]selectUserResponse, 0, len(users))
	for _, user := range users {
		response = append(response, selectUserResponse{
			ID: user.ID, Name: user.Name, Role: string(user.Role), RoleLabel: user.Role.Label(),
			EmployeeType: string(user.EmployeeType), EmployeeTypeLabel: user.EmployeeType.Label(),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": response})
}

func (h *Handler) setNameSession(w http.ResponseWriter, r *http.Request) {
	var request nameSessionRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	user, err := h.store.UserByID(r.Context(), request.UserID)
	if errors.Is(err, database.ErrNotFound) {
		writeError(w, http.StatusBadRequest, "invalid_user", "Dieser Name kann nicht gewählt werden.")
		return
	}
	if err != nil {
		log.Printf("Name konnte nicht geladen werden: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Name konnte nicht gewählt werden.")
		return
	}
	if !user.Active || user.Role == database.RoleAdmin {
		writeError(w, http.StatusBadRequest, "invalid_user", "Dieser Name kann nicht gewählt werden.")
		return
	}
	if token := h.sessionToken(r, nameSessionCookieName); token != "" {
		_ = h.store.DeleteSession(r.Context(), token)
	}
	token, csrf, expires, err := h.store.CreateSessionForKind(r.Context(), user.ID, database.SessionKindName, h.sessionTTL)
	if err != nil {
		log.Printf("Namenssitzung konnte nicht angelegt werden: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Name konnte nicht gewählt werden.")
		return
	}
	h.setNameSessionCookie(w, token, expires)
	writeJSON(w, http.StatusOK, actorResponse{
		Authenticated: true,
		Kind:          database.SessionKindName,
		User:          userPtr(user),
		CSRFToken:     csrf,
		PriorityScale: h.scaleResponse(),
	})
}

func (h *Handler) clearNameSession(w http.ResponseWriter, r *http.Request) {
	token := h.sessionToken(r, nameSessionCookieName)
	if token != "" {
		if session, ok := h.sessionFromRequest(r, nameSessionCookieName, database.SessionKindName); ok {
			if !h.requireCSRF(w, r, session) {
				return
			}
			if err := h.store.DeleteSession(r.Context(), token); err != nil {
				log.Printf("Namenssitzung konnte nicht beendet werden: %v", err)
			}
		}
	}
	h.clearNameSessionCookie(w)
	writeNoContent(w)
}
