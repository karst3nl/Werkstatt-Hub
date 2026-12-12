package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

type taskAPIResponse struct {
	database.Task
	DueState string `json:"due_state"`
}

type taskDetailAPIResponse struct {
	Task          taskAPIResponse       `json:"task"`
	Comments      []database.Comment    `json:"comments"`
	Can           taskPermissions       `json:"can"`
	PriorityScale priorityScaleResponse `json:"priority_scale"`
}

func decodeTask(t *testing.T, recorder *httptest.ResponseRecorder) taskAPIResponse {
	t.Helper()
	var response taskAPIResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}

func decodeTaskDetail(t *testing.T, recorder *httptest.ResponseRecorder) taskDetailAPIResponse {
	t.Helper()
	var response taskDetailAPIResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}

func TestTaskAPIFlow(t *testing.T) {
	app := newAuthTestApp(t)
	supervisor := app.createUser(t, "Meister", database.RoleSupervisor)
	employee := app.createUser(t, "Geselle", database.RoleEmployee)
	supervisorCookie, supervisorCSRF := app.chooseName(t, supervisor.ID)
	employeeCookie, employeeCSRF := app.chooseName(t, employee.ID)

	body := fmt.Sprintf(`{"title":"Reifen prüfen","description":"Satz kontrollieren","assignee_id":%d,"creator_id":%d,"due_date":"2026-06-30","supervisor_priority":4}`,
		employee.ID, supervisor.ID)
	recorder := app.request(t, http.MethodPost, "/api/tasks", body, supervisorCookie, supervisorCSRF)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Aufgabe anlegen = %d: %s", recorder.Code, recorder.Body.String())
	}
	task := decodeTask(t, recorder)
	if task.ID == 0 || task.Status != database.TaskStatusOpen || task.AssigneeID != employee.ID ||
		task.SignatureName != "Meister" || task.SupervisorPriority == nil || *task.SupervisorPriority != 4 {
		t.Fatalf("unerwartete Aufgabe: %+v", task)
	}

	recorder = app.request(t, http.MethodPost, "/api/tasks", body, employeeCookie, employeeCSRF)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("Mitarbeiter legt Aufgabe an = %d, erwartet 403", recorder.Code)
	}

	recorder = app.request(t, http.MethodGet, "/api/tasks", "", employeeCookie, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Liste = %d: %s", recorder.Code, recorder.Body.String())
	}
	var list struct {
		Tasks []taskAPIResponse `json:"tasks"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Tasks) != 1 || list.Tasks[0].DueState == "" {
		t.Fatalf("Liste = %+v", list.Tasks)
	}

	recorder = app.request(t, http.MethodGet, fmt.Sprintf("/api/tasks/%d", task.ID), "", employeeCookie, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Detail = %d: %s", recorder.Code, recorder.Body.String())
	}
	detail := decodeTaskDetail(t, recorder)
	if !detail.Can.ChangeStatus || detail.Can.EmployeePriority != true || detail.Can.Edit {
		t.Fatalf("Mitarbeiter-Rechte = %+v", detail.Can)
	}

	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d/employee-priority", task.ID),
		fmt.Sprintf(`{"value":5,"version":%d}`, task.Version), employeeCookie, employeeCSRF)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Mitarbeiter-Priorität = %d: %s", recorder.Code, recorder.Body.String())
	}
	task = decodeTask(t, recorder)
	if task.EmployeePriority == nil || *task.EmployeePriority != 5 {
		t.Fatalf("Mitarbeiter-Priorität = %+v", task.EmployeePriority)
	}

	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d/status", task.ID),
		fmt.Sprintf(`{"status":"in_arbeit","version":%d}`, task.Version), employeeCookie, employeeCSRF)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Status = %d: %s", recorder.Code, recorder.Body.String())
	}
	task = decodeTask(t, recorder)
	if task.Status != database.TaskStatusInProgress {
		t.Fatalf("Status = %s", task.Status)
	}

	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d/status", task.ID),
		fmt.Sprintf(`{"status":"zur_kontrolle","version":%d}`, task.Version), employeeCookie, employeeCSRF)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Zur Kontrolle = %d: %s", recorder.Code, recorder.Body.String())
	}
	task = decodeTask(t, recorder)

	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d/status", task.ID),
		fmt.Sprintf(`{"status":"erledigt","version":%d}`, task.Version), employeeCookie, employeeCSRF)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("Mitarbeiter nimmt ab = %d, erwartet 409", recorder.Code)
	}

	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d/status", task.ID),
		fmt.Sprintf(`{"status":"erledigt","version":%d}`, task.Version), supervisorCookie, supervisorCSRF)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Abnahme = %d: %s", recorder.Code, recorder.Body.String())
	}
	task = decodeTask(t, recorder)
	if task.Status != database.TaskStatusDone || task.AcceptedByName != "Meister" || task.AcceptedAt == "" {
		t.Fatalf("Abnahme = %+v", task)
	}

	recorder = app.request(t, http.MethodPost, fmt.Sprintf("/api/tasks/%d/comments", task.ID),
		`{"body":"Alles erledigt."}`, employeeCookie, employeeCSRF)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Kommentar = %d: %s", recorder.Code, recorder.Body.String())
	}

	recorder = app.request(t, http.MethodGet, "/api/dashboard", "", nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Dashboard = %d: %s", recorder.Code, recorder.Body.String())
	}
	var dashboard dashboardResponse
	if err := json.NewDecoder(recorder.Body).Decode(&dashboard); err != nil {
		t.Fatal(err)
	}
	if dashboard.Stats.OpenTasks != 0 || len(dashboard.UpcomingTasks) != 0 {
		t.Fatalf("Dashboard zählt erledigte Aufgabe: %+v", dashboard.Stats)
	}
}

func TestTaskAPIValidationAndPermissions(t *testing.T) {
	app := newAuthTestApp(t)
	supervisor := app.createUser(t, "Meister", database.RoleSupervisor)
	employee := app.createUser(t, "Geselle", database.RoleEmployee)
	supervisorCookie, supervisorCSRF := app.chooseName(t, supervisor.ID)
	employeeCookie, _ := app.chooseName(t, employee.ID)

	body := fmt.Sprintf(`{"title":"Test","assignee_id":%d,"creator_id":%d,"due_date":"2026-06-30"}`,
		supervisor.ID, supervisor.ID)
	recorder := app.request(t, http.MethodPost, "/api/tasks", body, supervisorCookie, supervisorCSRF)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Vorgesetzter als Zugewiesener = %d, erwartet 400", recorder.Code)
	}

	body = fmt.Sprintf(`{"title":"Test","assignee_id":%d,"creator_id":%d,"due_date":"2026-06-30","supervisor_priority":9}`,
		employee.ID, supervisor.ID)
	recorder = app.request(t, http.MethodPost, "/api/tasks", body, supervisorCookie, supervisorCSRF)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("Priorität außerhalb der Skala = %d, erwartet 400", recorder.Code)
	}

	body = fmt.Sprintf(`{"title":"Test","assignee_id":%d,"creator_id":%d,"due_date":"2026-06-30"}`,
		employee.ID, supervisor.ID)
	recorder = app.request(t, http.MethodPost, "/api/tasks", body, supervisorCookie, supervisorCSRF)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("Aufgabe anlegen = %d: %s", recorder.Code, recorder.Body.String())
	}
	task := decodeTask(t, recorder)

	recorder = app.request(t, http.MethodGet, fmt.Sprintf("/api/tasks/%d", task.ID), "", employeeCookie, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("Detail = %d: %s", recorder.Code, recorder.Body.String())
	}
	detail := decodeTaskDetail(t, recorder)
	if detail.Can.SupervisorPriority || !detail.Can.EmployeePriority || detail.Can.Edit {
		t.Fatalf("Mitarbeiter-Rechte = %+v", detail.Can)
	}

	recorder = app.request(t, http.MethodPut, fmt.Sprintf("/api/tasks/%d/supervisor-priority", task.ID),
		fmt.Sprintf(`{"value":3,"version":%d}`, task.Version), employeeCookie, "")
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("ohne CSRF = %d, erwartet 403", recorder.Code)
	}

	recorder = app.request(t, http.MethodGet, "/api/tasks/9999", "", nil, "")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("unbekannte Aufgabe = %d, erwartet 404", recorder.Code)
	}
}
