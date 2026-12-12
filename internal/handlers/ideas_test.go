package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

func namedCookie(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("Cookie %s fehlt", name)
	return nil
}

func (app *authTestApp) adminUser(t *testing.T) database.User {
	t.Helper()
	users, err := app.store.ListUsers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, user := range users {
		if user.Role == database.RoleAdmin {
			return user
		}
	}
	t.Fatal("Admin fehlt")
	return database.User{}
}

func (app *authTestApp) createUser(t *testing.T, name string, role database.Role) database.User {
	t.Helper()
	admin := app.adminUser(t)
	user, err := app.store.CreateUser(t.Context(), admin.ID, database.CreateUserInput{Name: name, Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func (app *authTestApp) chooseName(t *testing.T, userID int64) (*http.Cookie, string) {
	t.Helper()
	recorder := app.request(t, http.MethodPost, "/api/session/name",
		fmt.Sprintf(`{"user_id":%d}`, userID), nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Namenssitzung = %d: %s", recorder.Code, recorder.Body.String())
	}
	response := decodeActor(t, recorder)
	cookie := namedCookie(t, recorder.Result().Cookies(), nameSessionCookieName)
	return cookie, response.CSRFToken
}

func decodeActor(t *testing.T, recorder *httptest.ResponseRecorder) actorResponse {
	t.Helper()
	var response actorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}

func decodeIdea(t *testing.T, recorder *httptest.ResponseRecorder) database.Idea {
	t.Helper()
	var response struct {
		Idea database.Idea `json:"idea"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response.Idea
}

func decodeIdeaDetail(t *testing.T, recorder *httptest.ResponseRecorder) ideaDetailResponse {
	t.Helper()
	var response ideaDetailResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}

func TestIdeaCreationAndNameSession(t *testing.T) {
	app := newAuthTestApp(t)
	employee := app.createUser(t, "Max", database.RoleEmployee)
	supervisor := app.createUser(t, "Meister", database.RoleSupervisor)

	createBody := fmt.Sprintf(`{"title":"Ablauf verbessern","description":"Die Übergabe dauert zu lange.","category":"Arbeitsablauf","author_id":%d}`, employee.ID)
	recorder := app.request(t, http.MethodPost, "/api/ideas", createBody, nil, "")
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Idee anlegen = %d: %s", recorder.Code, recorder.Body.String())
	}
	idea := decodeIdea(t, recorder)
	if idea.AuthorID != employee.ID || idea.SignatureName != employee.Name || idea.Status != database.IdeaStatusNew {
		t.Fatalf("unerwartete Idee: %+v", idea)
	}

	recorder = app.request(t, http.MethodGet, fmt.Sprintf("/api/ideas/%d", idea.ID), "", nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Detail anonym = %d", recorder.Code)
	}
	anonymous := decodeIdeaDetail(t, recorder)
	if anonymous.Can.Comment || anonymous.Can.Edit || anonymous.Can.EmployeePriority {
		t.Fatalf("anonyme Rechte: %+v", anonymous.Can)
	}

	employeeCookie, employeeCSRF := app.chooseName(t, employee.ID)
	recorder = app.request(t, http.MethodGet, fmt.Sprintf("/api/ideas/%d", idea.ID), "", employeeCookie, "")
	employeeDetail := decodeIdeaDetail(t, recorder)
	if !employeeDetail.Can.Edit || !employeeDetail.Can.Comment || !employeeDetail.Can.EmployeePriority ||
		employeeDetail.Can.SupervisorPriority || employeeDetail.Can.ChangeStatus {
		t.Fatalf("Mitarbeiterrechte: %+v", employeeDetail.Can)
	}
	if recorder = app.request(t, http.MethodPost, fmt.Sprintf("/api/ideas/%d/comments", idea.ID),
		`{"body":"Bitte im Team besprechen."}`, employeeCookie, employeeCSRF); recorder.Code != http.StatusCreated {
		t.Fatalf("Kommentar = %d: %s", recorder.Code, recorder.Body.String())
	}
	if recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/ideas/%d/employee-priority", idea.ID),
		`{"value":4,"version":1}`, employeeCookie, employeeCSRF); recorder.Code != http.StatusOK {
		t.Fatalf("Mitarbeiter-Prio = %d: %s", recorder.Code, recorder.Body.String())
	}
	idea = decodeIdea(t, recorder)
	if recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/ideas/%d/supervisor-priority", idea.ID),
		`{"value":5,"version":2}`, employeeCookie, employeeCSRF); recorder.Code != http.StatusForbidden {
		t.Fatalf("Mitarbeiter durfte Vorgesetzten-Prio setzen: %d", recorder.Code)
	}
	if recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/ideas/%d", idea.ID),
		`{"title":"Ablauf verbessern","description":"Die Übergabe dauert zu lange.","category":"Arbeitsablauf","status":"geplant","version":2}`,
		employeeCookie, employeeCSRF); recorder.Code != http.StatusForbidden {
		t.Fatalf("Mitarbeiter durfte Status setzen: %d", recorder.Code)
	}

	supervisorCookie, supervisorCSRF := app.chooseName(t, supervisor.ID)
	recorder = app.request(t, http.MethodGet, fmt.Sprintf("/api/ideas/%d", idea.ID), "", supervisorCookie, "")
	supervisorDetail := decodeIdeaDetail(t, recorder)
	if !supervisorDetail.Can.Edit || !supervisorDetail.Can.ChangeStatus || !supervisorDetail.Can.SupervisorPriority ||
		supervisorDetail.Can.EmployeePriority {
		t.Fatalf("Vorgesetztenrechte: %+v", supervisorDetail.Can)
	}
	if recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/ideas/%d/supervisor-priority", idea.ID),
		`{"value":5,"version":2}`, supervisorCookie, supervisorCSRF); recorder.Code != http.StatusOK {
		t.Fatalf("Vorgesetzten-Prio = %d: %s", recorder.Code, recorder.Body.String())
	}
	idea = decodeIdea(t, recorder)
	if recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/ideas/%d", idea.ID),
		`{"title":"Ablauf verbessern","description":"Die Übergabe dauert zu lange.","category":"Arbeitsablauf","status":"geplant","version":3}`,
		supervisorCookie, supervisorCSRF); recorder.Code != http.StatusOK {
		t.Fatalf("Statusänderung = %d: %s", recorder.Code, recorder.Body.String())
	}
	idea = decodeIdea(t, recorder)
	if idea.Status != database.IdeaStatusPlanned {
		t.Fatalf("Status = %s", idea.Status)
	}
	if recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/ideas/%d", idea.ID),
		`{"title":"Ablauf verbessern","description":"Die Übergabe dauert zu lange.","category":"Arbeitsablauf","status":"geplant","version":1}`,
		supervisorCookie, supervisorCSRF); recorder.Code != http.StatusConflict {
		t.Fatalf("veraltete Version = %d", recorder.Code)
	} else if code, _ := decodeError(t, recorder); code != "version_conflict" {
		t.Fatalf("Fehlercode = %q", code)
	}

	recorder = app.request(t, http.MethodGet, "/api/session/actor", "", employeeCookie, "")
	if actor := decodeActor(t, recorder); !actor.Authenticated || actor.Kind != database.SessionKindName || actor.User.ID != employee.ID {
		t.Fatalf("Actor = %+v", actor)
	}
	recorder = app.request(t, http.MethodGet, "/api/users", "", nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Benutzerliste = %d", recorder.Code)
	}
}

func TestCreateIdeaWithEmployeePriority(t *testing.T) {
	app := newAuthTestApp(t)
	employee := app.createUser(t, "Max", database.RoleEmployee)

	body := fmt.Sprintf(`{"title":"Direkt priorisiert","description":"Mit Priorität angelegt.","category":"Allgemein","author_id":%d,"employee_priority":4}`, employee.ID)
	recorder := app.request(t, http.MethodPost, "/api/ideas", body, nil, "")
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Idee mit Priorität = %d: %s", recorder.Code, recorder.Body.String())
	}
	idea := decodeIdea(t, recorder)
	if idea.EmployeePriority == nil || *idea.EmployeePriority != 4 {
		t.Fatalf("Priorität = %+v", idea.EmployeePriority)
	}

	body = fmt.Sprintf(`{"title":"Ungültig","description":"Ungültige Priorität.","category":"Allgemein","author_id":%d,"employee_priority":99}`, employee.ID)
	recorder = app.request(t, http.MethodPost, "/api/ideas", body, nil, "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("ungültige Priorität = %d, erwartet 400", recorder.Code)
	}
}

func TestIdeaCSRFAndNameValidation(t *testing.T) {
	app := newAuthTestApp(t)
	employee := app.createUser(t, "Max", database.RoleEmployee)
	admin := app.adminUser(t)

	recorder := app.request(t, http.MethodPost, "/api/session/name", fmt.Sprintf(`{"user_id":%d}`, admin.ID), nil, "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Admin als Name = %d", recorder.Code)
	}

	cookie, csrf := app.chooseName(t, employee.ID)
	recorder = app.request(t, http.MethodPost, "/api/ideas", `{"title":"Test","description":"Test","category":"Allgemein","author_id":`+fmt.Sprint(employee.ID)+`}`, nil, "")
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Idee = %d: %s", recorder.Code, recorder.Body.String())
	}
	idea := decodeIdea(t, recorder)
	if recorder = app.request(t, http.MethodPost, fmt.Sprintf("/api/ideas/%d/comments", idea.ID),
		`{"body":"Ohne CSRF"}`, cookie, ""); recorder.Code != http.StatusForbidden {
		t.Fatalf("Kommentar ohne CSRF = %d", recorder.Code)
	}
	if recorder = app.request(t, http.MethodPost, fmt.Sprintf("/api/ideas/%d/comments", idea.ID),
		`{"body":"Mit CSRF"}`, cookie, csrf); recorder.Code != http.StatusCreated {
		t.Fatalf("Kommentar mit CSRF = %d: %s", recorder.Code, recorder.Body.String())
	}
}
