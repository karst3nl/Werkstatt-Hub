package handlers

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

const (
	sessionCookieName     = "werkstatt_hub_admin"
	nameSessionCookieName = "werkstatt_hub_name"
)

type loginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type passwordChangeRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type sessionResponse struct {
	Authenticated      bool          `json:"authenticated"`
	User               *userResponse `json:"user,omitempty"`
	CSRFToken          string        `json:"csrf_token,omitempty"`
	MustChangePassword bool          `json:"must_change_password"`
}

func (h *Handler) adminSession(w http.ResponseWriter, r *http.Request) {
	session, ok := h.adminSessionFromRequest(r)
	if !ok {
		writeJSON(w, http.StatusOK, sessionResponse{Authenticated: false})
		return
	}
	writeJSON(w, http.StatusOK, sessionResponse{
		Authenticated:      true,
		User:               userPtr(session.User),
		CSRFToken:          session.CSRF,
		MustChangePassword: session.User.MustChangePassword,
	})
}

func (h *Handler) adminLogin(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	user, err := h.store.AuthenticateAdmin(r.Context(), request.Name, request.Password)
	if errors.Is(err, database.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "Name oder Passwort ist falsch.")
		return
	}
	if err != nil {
		log.Printf("Admin-Anmeldung fehlgeschlagen: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Anmeldung derzeit nicht möglich.")
		return
	}
	token, csrf, expires, err := h.store.CreateSession(r.Context(), user.ID, h.sessionTTL)
	if err != nil {
		log.Printf("Sitzung konnte nicht angelegt werden: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Anmeldung derzeit nicht möglich.")
		return
	}
	h.setSessionCookie(w, token, expires)
	writeJSON(w, http.StatusOK, sessionResponse{
		Authenticated:      true,
		User:               userPtr(user),
		CSRFToken:          csrf,
		MustChangePassword: user.MustChangePassword,
	})
}

func (h *Handler) adminLogout(w http.ResponseWriter, r *http.Request) {
	token := h.sessionToken(r, sessionCookieName)
	if token != "" {
		if session, ok := h.adminSessionFromRequest(r); ok {
			if !h.requireCSRF(w, r, session) {
				return
			}
			if err := h.store.DeleteSession(r.Context(), token); err != nil {
				log.Printf("Sitzung konnte nicht beendet werden: %v", err)
			}
		}
	}
	h.clearSessionCookie(w)
	writeNoContent(w)
}

func (h *Handler) adminChangePassword(w http.ResponseWriter, r *http.Request) {
	session, ok := h.requireAdmin(w, r, true)
	if !ok {
		return
	}
	if !h.requireCSRF(w, r, session) {
		return
	}
	var request passwordChangeRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	err := h.store.ChangePassword(r.Context(), session.User.ID, request.CurrentPassword, request.NewPassword)
	switch {
	case errors.Is(err, database.ErrCurrentPassword):
		writeError(w, http.StatusBadRequest, "wrong_password", "Aktuelles Passwort ist falsch.")
		return
	case errors.Is(err, database.ErrValidation):
		writeError(w, http.StatusBadRequest, "invalid_password", validationMessage(err))
		return
	case err != nil:
		log.Printf("Passwort konnte nicht geändert werden: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Passwort konnte nicht geändert werden.")
		return
	}
	user, err := h.store.UserByID(r.Context(), session.User.ID)
	if err != nil {
		log.Printf("Benutzer nach Passwortänderung nicht lesbar: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Passwort wurde geändert, Sitzung konnte nicht erneuert werden.")
		return
	}
	token, csrf, expires, err := h.store.CreateSession(r.Context(), user.ID, h.sessionTTL)
	if err != nil {
		log.Printf("Sitzung nach Passwortänderung nicht anlegbar: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "Passwort wurde geändert, bitte neu anmelden.")
		return
	}
	h.setSessionCookie(w, token, expires)
	writeJSON(w, http.StatusOK, sessionResponse{
		Authenticated:      true,
		User:               userPtr(user),
		CSRFToken:          csrf,
		MustChangePassword: user.MustChangePassword,
	})
}

func (h *Handler) adminSessionFromRequest(r *http.Request) (database.Session, bool) {
	return h.sessionFromRequest(r, sessionCookieName, database.SessionKindAdmin)
}

func (h *Handler) sessionFromRequest(r *http.Request, cookieName, kind string) (database.Session, bool) {
	token := h.sessionToken(r, cookieName)
	if token == "" {
		return database.Session{}, false
	}
	session, err := h.store.SessionByToken(r.Context(), token)
	if err != nil || session.Kind != kind {
		return database.Session{}, false
	}
	return session, true
}

func (h *Handler) sessionToken(r *http.Request, cookieName string) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil || cookie.Value == "" {
		return ""
	}
	return cookie.Value
}

func (h *Handler) requireAdmin(w http.ResponseWriter, r *http.Request, allowPasswordChange bool) (database.Session, bool) {
	session, ok := h.adminSessionFromRequest(r)
	if !ok || session.User.Role != database.RoleAdmin {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Anmeldung erforderlich.")
		return database.Session{}, false
	}
	if session.User.MustChangePassword && !allowPasswordChange {
		writeError(w, http.StatusForbidden, "password_change_required", "Bitte zuerst das Passwort ändern.")
		return database.Session{}, false
	}
	return session, true
}

func (h *Handler) requireCSRF(w http.ResponseWriter, r *http.Request, session database.Session) bool {
	token := r.Header.Get("X-CSRF-Token")
	if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(session.CSRF)) != 1 {
		writeError(w, http.StatusForbidden, "csrf", "Ungültiges CSRF-Token.")
		return false
	}
	return true
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	h.setCookie(w, sessionCookieName, token, expires)
}

func (h *Handler) clearSessionCookie(w http.ResponseWriter) {
	h.clearCookie(w, sessionCookieName)
}

func (h *Handler) setNameSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	h.setCookie(w, nameSessionCookieName, token, expires)
}

func (h *Handler) clearNameSessionCookie(w http.ResponseWriter) {
	h.clearCookie(w, nameSessionCookieName)
}

func (h *Handler) setCookie(w http.ResponseWriter, name, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
		MaxAge:   int(h.sessionTTL.Seconds()),
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
	})
}
