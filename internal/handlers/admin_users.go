package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

type userResponse struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Role               string `json:"role"`
	RoleLabel          string `json:"role_label"`
	EmployeeType       string `json:"employee_type"`
	EmployeeTypeLabel  string `json:"employee_type_label"`
	Active             bool   `json:"active"`
	HasPassword        bool   `json:"has_password"`
	MustChangePassword bool   `json:"must_change_password"`
	LastLoginAt        string `json:"last_login_at"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

type createUserRequest struct {
	Name         string `json:"name"`
	Role         string `json:"role"`
	EmployeeType string `json:"employee_type"`
	Password     string `json:"password"`
}

type updateUserRequest struct {
	Name         string `json:"name"`
	Role         string `json:"role"`
	EmployeeType string `json:"employee_type"`
	Active       bool   `json:"active"`
	Password     string `json:"password"`
}

func toUserResponse(user database.User) userResponse {
	return userResponse{
		ID:                 user.ID,
		Name:               user.Name,
		Role:               string(user.Role),
		RoleLabel:          user.Role.Label(),
		EmployeeType:       string(user.EmployeeType),
		EmployeeTypeLabel:  user.EmployeeType.Label(),
		Active:             user.Active,
		HasPassword:        user.HasPassword,
		MustChangePassword: user.MustChangePassword,
		LastLoginAt:        user.LastLoginAt,
		CreatedAt:          user.CreatedAt,
		UpdatedAt:          user.UpdatedAt,
	}
}

func userPtr(user database.User) *userResponse {
	response := toUserResponse(user)
	return &response
}

func (h *Handler) adminListUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r, false); !ok {
		return
	}
	users, err := h.store.ListUsers(r.Context())
	if err != nil {
		log.Printf("Benutzerliste nicht lesbar: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Benutzer konnten nicht geladen werden.")
		return
	}
	response := make([]userResponse, 0, len(users))
	for _, user := range users {
		response = append(response, toUserResponse(user))
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": response})
}

func (h *Handler) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	session, ok := h.requireAdmin(w, r, false)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	var request createUserRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	user, err := h.store.CreateUser(r.Context(), session.User.ID, database.CreateUserInput{
		Name:         request.Name,
		Role:         database.Role(request.Role),
		EmployeeType: database.EmployeeType(request.EmployeeType),
		Password:     request.Password,
	})
	if err != nil {
		writeUserError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserResponse(user))
}

func (h *Handler) adminUpdateUser(w http.ResponseWriter, r *http.Request) {
	session, ok := h.requireAdmin(w, r, false)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	id, err := parseUserID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "Ungültige Benutzer-ID.")
		return
	}
	var request updateUserRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	user, err := h.store.UpdateUser(r.Context(), session.User.ID, id, database.UpdateUserInput{
		Name:         request.Name,
		Role:         database.Role(request.Role),
		EmployeeType: database.EmployeeType(request.EmployeeType),
		Active:       request.Active,
		Password:     request.Password,
	})
	if err != nil {
		writeUserError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (h *Handler) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	session, ok := h.requireAdmin(w, r, false)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	id, err := parseUserID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "Ungültige Benutzer-ID.")
		return
	}
	if err = h.store.DeleteUser(r.Context(), session.User.ID, id); err != nil {
		writeUserError(w, err)
		return
	}
	writeNoContent(w)
}

func parseUserID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func writeUserError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, database.ErrValidation):
		writeError(w, http.StatusBadRequest, "invalid", validationMessage(err))
	case errors.Is(err, database.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Dieser Name ist bereits vergeben.")
	case errors.Is(err, database.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Benutzer nicht gefunden.")
	case errors.Is(err, database.ErrLastAdmin):
		writeError(w, http.StatusConflict, "last_admin", "Der letzte aktive Admin kann nicht gelöscht, deaktiviert oder heruntergestuft werden.")
	case errors.Is(err, database.ErrSelfProtection):
		writeError(w, http.StatusConflict, "self_protection", "Das eigene Konto kann nicht gelöscht, deaktiviert oder heruntergestuft werden.")
	case errors.Is(err, database.ErrPasswordRequired):
		writeError(w, http.StatusBadRequest, "password_required", "Für Admins ist ein Passwort erforderlich.")
	default:
		log.Printf("Benutzeränderung fehlgeschlagen: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Änderung konnte nicht gespeichert werden.")
	}
}

func validationMessage(err error) string {
	var validation *database.ValidationError
	if errors.As(err, &validation) {
		return validation.Message
	}
	return "Ungültige Eingabe."
}
