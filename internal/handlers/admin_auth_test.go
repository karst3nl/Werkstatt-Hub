package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

const unlockedPassword = "Neues-Passwort-2026!"

type authTestApp struct {
	handler       *Handler
	store         *database.Store
	mux           *http.ServeMux
	adminName     string
	startPassword string
}

func newAuthTestApp(t *testing.T) *authTestApp {
	t.Helper()
	path := filepath.Join(t.TempDir(), "auth.sqlite")
	db, err := database.OpenWithMigration(path)
	if err != nil {
		t.Fatal(err)
	}
	store := database.NewStore(db)
	t.Cleanup(func() { _ = store.Close() })
	credentials, err := store.EnsureAdminBootstrap(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(credentials) != 1 {
		t.Fatalf("Bootstrap = %d, erwartet 1", len(credentials))
	}
	app := &authTestApp{
		handler:       New(store, "test", path, time.Now(), Options{SessionTTL: time.Hour}),
		store:         store,
		mux:           http.NewServeMux(),
		adminName:     credentials[0].Name,
		startPassword: credentials[0].Password,
	}
	app.handler.Register(app.mux)
	return app
}

func (app *authTestApp) request(t *testing.T, method, target, body string, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		request.AddCookie(cookie)
	}
	if csrf != "" {
		request.Header.Set("X-CSRF-Token", csrf)
	}
	recorder := httptest.NewRecorder()
	app.mux.ServeHTTP(recorder, request)
	return recorder
}

func sessionCookie(t *testing.T, cookies []*http.Cookie) *http.Cookie {
	t.Helper()
	for _, cookie := range cookies {
		if cookie.Name == sessionCookieName {
			return cookie
		}
	}
	t.Fatal("Sitzungscookie fehlt")
	return nil
}

func decodeSession(t *testing.T, recorder *httptest.ResponseRecorder) sessionResponse {
	t.Helper()
	var response sessionResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}

func decodeUser(t *testing.T, recorder *httptest.ResponseRecorder) userResponse {
	t.Helper()
	var response userResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}

func decodeError(t *testing.T, recorder *httptest.ResponseRecorder) (string, string) {
	t.Helper()
	var response struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response.Code, response.Error
}

func (app *authTestApp) login(t *testing.T, name, password string) (*http.Cookie, sessionResponse) {
	t.Helper()
	body := fmt.Sprintf(`{"name":%q,"password":%q}`, name, password)
	recorder := app.request(t, http.MethodPost, "/api/admin/login", body, nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Login-Status = %d: %s", recorder.Code, recorder.Body.String())
	}
	response := decodeSession(t, recorder)
	return sessionCookie(t, recorder.Result().Cookies()), response
}

func (app *authTestApp) unlockAdmin(t *testing.T) (*http.Cookie, string) {
	t.Helper()
	cookie, response := app.login(t, app.adminName, app.startPassword)
	body := fmt.Sprintf(`{"current_password":%q,"new_password":%q}`, app.startPassword, unlockedPassword)
	recorder := app.request(t, http.MethodPost, "/api/admin/password", body, cookie, response.CSRFToken)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Passwortwechsel = %d: %s", recorder.Code, recorder.Body.String())
	}
	changed := decodeSession(t, recorder)
	if changed.MustChangePassword {
		t.Fatal("Passwortwechselpflicht blieb bestehen")
	}
	return sessionCookie(t, recorder.Result().Cookies()), changed.CSRFToken
}

func TestAdminSessionUnauthenticated(t *testing.T) {
	app := newAuthTestApp(t)
	recorder := app.request(t, http.MethodGet, "/api/admin/session", "", nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Status = %d", recorder.Code)
	}
	if response := decodeSession(t, recorder); response.Authenticated {
		t.Fatal("anonyme Sitzung wurde als angemeldet gemeldet")
	}
}

func TestAdminLoginAndForcedPasswordChange(t *testing.T) {
	app := newAuthTestApp(t)
	cookie, response := app.login(t, app.adminName, app.startPassword)
	if !response.MustChangePassword || response.CSRFToken == "" {
		t.Fatalf("unerwartete Login-Antwort: %+v", response)
	}
	if recorder := app.request(t, http.MethodGet, "/api/admin/users", "", cookie, ""); recorder.Code != http.StatusForbidden {
		t.Fatalf("Benutzerliste vor Passwortwechsel = %d", recorder.Code)
	} else if code, _ := decodeError(t, recorder); code != "password_change_required" {
		t.Fatalf("Fehlercode = %q", code)
	}

	body := fmt.Sprintf(`{"current_password":%q,"new_password":%q}`, app.startPassword, unlockedPassword)
	recorder := app.request(t, http.MethodPost, "/api/admin/password", body, cookie, response.CSRFToken)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Passwortwechsel = %d: %s", recorder.Code, recorder.Body.String())
	}
	changed := decodeSession(t, recorder)
	if changed.MustChangePassword || changed.CSRFToken == response.CSRFToken {
		t.Fatalf("unerwartete Passwortwechsel-Antwort: %+v", changed)
	}
	newCookie := sessionCookie(t, recorder.Result().Cookies())

	if recorder = app.request(t, http.MethodGet, "/api/admin/users", "", cookie, ""); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("alte Sitzung = %d, erwartet 401", recorder.Code)
	}
	if recorder = app.request(t, http.MethodGet, "/api/admin/users", "", newCookie, ""); recorder.Code != http.StatusOK {
		t.Fatalf("neue Sitzung = %d: %s", recorder.Code, recorder.Body.String())
	}

	if recorder = app.request(t, http.MethodPost, "/api/admin/login",
		fmt.Sprintf(`{"name":%q,"password":%q}`, app.adminName, app.startPassword), nil, ""); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("altes Passwort = %d, erwartet 401", recorder.Code)
	}
	if _, response = app.login(t, app.adminName, unlockedPassword); response.MustChangePassword {
		t.Fatal("neues Passwort verlangt erneut einen Wechsel")
	}
}

func TestAdminUserCRUDAndCSRF(t *testing.T) {
	app := newAuthTestApp(t)
	cookie, csrf := app.unlockAdmin(t)

	createBody := `{"name":"Max","role":"mitarbeiter","password":""}`
	if recorder := app.request(t, http.MethodPost, "/api/admin/users", createBody, cookie, ""); recorder.Code != http.StatusForbidden {
		t.Fatalf("Anlage ohne CSRF = %d", recorder.Code)
	} else if code, _ := decodeError(t, recorder); code != "csrf" {
		t.Fatalf("Fehlercode = %q", code)
	}

	recorder := app.request(t, http.MethodPost, "/api/admin/users", createBody, cookie, csrf)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Anlage = %d: %s", recorder.Code, recorder.Body.String())
	}
	employee := decodeUser(t, recorder)
	if employee.Name != "Max" || employee.Role != "mitarbeiter" || !employee.Active || employee.HasPassword {
		t.Fatalf("unerwarteter Benutzer: %+v", employee)
	}

	updateBody := `{"name":"Max Mustermann","role":"vorgesetzter","active":true,"password":""}`
	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/admin/users/%d", employee.ID), updateBody, cookie, csrf)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Änderung = %d: %s", recorder.Code, recorder.Body.String())
	}
	updated := decodeUser(t, recorder)
	if updated.Name != "Max Mustermann" || updated.Role != "vorgesetzter" {
		t.Fatalf("unerwartete Änderung: %+v", updated)
	}

	recorder = app.request(t, http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", employee.ID), "", cookie, csrf)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("Löschen = %d: %s", recorder.Code, recorder.Body.String())
	}

	recorder = app.request(t, http.MethodPost, "/api/admin/users", `{"name":"Chef","role":"admin","password":""}`, cookie, csrf)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Admin ohne Passwort = %d", recorder.Code)
	} else if code, _ := decodeError(t, recorder); code != "password_required" {
		t.Fatalf("Fehlercode = %q", code)
	}

	recorder = app.request(t, http.MethodPost, "/api/admin/users", `{"name":"Chef","role":"admin","password":"Chef-Passwort-2026!"}`, cookie, csrf)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Admin-Anlage = %d: %s", recorder.Code, recorder.Body.String())
	}
	secondAdmin := decodeUser(t, recorder)
	if !secondAdmin.HasPassword || !secondAdmin.MustChangePassword {
		t.Fatalf("unerwarteter Admin: %+v", secondAdmin)
	}
	if recorder = app.request(t, http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", secondAdmin.ID), "", cookie, csrf); recorder.Code != http.StatusNoContent {
		t.Fatalf("Admin-Löschung = %d: %s", recorder.Code, recorder.Body.String())
	}

	if recorder = app.request(t, http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", secondAdmin.ID), "", cookie, csrf); recorder.Code != http.StatusNotFound {
		t.Fatalf("doppelte Löschung = %d, erwartet 404", recorder.Code)
	}
}

func TestEmployeeTypeAPI(t *testing.T) {
	app := newAuthTestApp(t)
	cookie, csrf := app.unlockAdmin(t)

	body := `{"name":"Azubi","role":"mitarbeiter","employee_type":"azubi","password":""}`
	recorder := app.request(t, http.MethodPost, "/api/admin/users", body, cookie, csrf)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Azubi anlegen = %d: %s", recorder.Code, recorder.Body.String())
	}
	user := decodeUser(t, recorder)
	if user.EmployeeType != "azubi" || user.EmployeeTypeLabel != "Azubi" {
		t.Fatalf("unerwartete Art: %+v", user)
	}

	update := fmt.Sprintf(`{"name":"Azubi","role":"mitarbeiter","employee_type":"geselle","active":true,"password":""}`)
	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/admin/users/%d", user.ID), update, cookie, csrf)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Art ändern = %d: %s", recorder.Code, recorder.Body.String())
	}
	user = decodeUser(t, recorder)
	if user.EmployeeType != "geselle" {
		t.Fatalf("geänderte Art = %+v", user)
	}

	body = `{"name":"Falsch","role":"mitarbeiter","employee_type":"buero","password":""}`
	recorder = app.request(t, http.MethodPost, "/api/admin/users", body, cookie, csrf)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("ungültige Art = %d, erwartet 400", recorder.Code)
	}

	body = `{"name":"Büro","role":"vorgesetzter","employee_type":"buero","password":""}`
	recorder = app.request(t, http.MethodPost, "/api/admin/users", body, cookie, csrf)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Büro anlegen = %d: %s", recorder.Code, recorder.Body.String())
	}
	user = decodeUser(t, recorder)
	if user.EmployeeType != "buero" || user.EmployeeTypeLabel != "Büro" {
		t.Fatalf("unerwartete Büro-Art: %+v", user)
	}
}

func TestAdminLogout(t *testing.T) {
	app := newAuthTestApp(t)
	cookie, response := app.login(t, app.adminName, app.startPassword)
	if recorder := app.request(t, http.MethodPost, "/api/admin/logout", "", cookie, response.CSRFToken); recorder.Code != http.StatusNoContent {
		t.Fatalf("Logout = %d: %s", recorder.Code, recorder.Body.String())
	}
	recorder := app.request(t, http.MethodGet, "/api/admin/session", "", cookie, "")
	if recorder.Code != http.StatusOK || decodeSession(t, recorder).Authenticated {
		t.Fatal("Sitzung ist nach Logout noch gültig")
	}
}

func TestAdminLoginInvalid(t *testing.T) {
	app := newAuthTestApp(t)
	for _, body := range []string{
		fmt.Sprintf(`{"name":%q,"password":"falsch"}`, app.adminName),
		`{"name":"Unbekannt","password":"irgendwas"}`,
	} {
		recorder := app.request(t, http.MethodPost, "/api/admin/login", body, nil, "")
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("Login = %d, erwartet 401", recorder.Code)
		}
		if code, _ := decodeError(t, recorder); code != "invalid_credentials" {
			t.Fatalf("Fehlercode = %q", code)
		}
	}
}

func TestAdminLastAdminProtection(t *testing.T) {
	app := newAuthTestApp(t)
	cookie, csrf := app.unlockAdmin(t)
	// Eigenes Konto lässt sich weder löschen noch herunterstufen.
	recorder := app.request(t, http.MethodDelete, "/api/admin/users/1", "", cookie, csrf)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("Selbst-Löschung = %d: %s", recorder.Code, recorder.Body.String())
	}
	if code, _ := decodeError(t, recorder); code != "self_protection" {
		t.Fatalf("Fehlercode = %q", code)
	}
}
