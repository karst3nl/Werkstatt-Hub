package database

import (
	"context"
	"errors"
	"testing"
)

func taskFixture(t *testing.T) (*Store, User, User, User) {
	t.Helper()
	store := newTestStore(t)
	admin, _ := bootstrapAdmin(t, store)
	ctx := context.Background()
	supervisor, err := store.CreateUser(ctx, admin.ID, CreateUserInput{
		Name: "Meister", Role: RoleSupervisor,
	})
	if err != nil {
		t.Fatal(err)
	}
	employee, err := store.CreateUser(ctx, admin.ID, CreateUserInput{
		Name: "Geselle", Role: RoleEmployee, EmployeeType: EmployeeTypeGeselle,
	})
	if err != nil {
		t.Fatal(err)
	}
	return store, admin, supervisor, employee
}

func TestCreateTask(t *testing.T) {
	store, admin, supervisor, employee := taskFixture(t)
	ctx := context.Background()
	priority := 4
	task, err := store.CreateTask(ctx, supervisor.ID, CreateTaskInput{
		Title: "Reifen prüfen", Description: "Satz Sommerreifen kontrollieren",
		AssigneeID: employee.ID, CreatorID: supervisor.ID, DueDate: "2026-06-30",
		SupervisorPriority: &priority,
	})
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != TaskStatusOpen || task.AssigneeID != employee.ID ||
		task.CreatorID != supervisor.ID || task.SignatureName != "Meister" {
		t.Fatalf("unerwartete Aufgabe: %+v", task)
	}
	if task.SupervisorPriority == nil || *task.SupervisorPriority != 4 {
		t.Fatalf("Priorität = %+v", task.SupervisorPriority)
	}
	if task.DueDate != "2026-06-30" || task.Version != 1 {
		t.Fatalf("Fälligkeit/Version = %+v", task)
	}
	if task.CreatorType != EmployeeTypeBuero || task.AssigneeType != EmployeeTypeGeselle {
		t.Fatalf("Mitarbeiterarten = %+v / %+v", task.CreatorType, task.AssigneeType)
	}

	if _, err = store.CreateTask(ctx, admin.ID, CreateTaskInput{
		Title: "Falsch", AssigneeID: supervisor.ID, CreatorID: admin.ID, DueDate: "2026-06-30",
	}); !errors.Is(err, ErrValidation) {
		t.Fatalf("Vorgesetzter als Zugewiesener: %v", err)
	}
	if _, err = store.CreateTask(ctx, admin.ID, CreateTaskInput{
		Title: "Falsch", AssigneeID: employee.ID, CreatorID: employee.ID, DueDate: "2026-06-30",
	}); !errors.Is(err, ErrValidation) {
		t.Fatalf("Mitarbeiter als Ersteller: %v", err)
	}
	if _, err = store.CreateTask(ctx, admin.ID, CreateTaskInput{
		Title: "Falsch", AssigneeID: employee.ID, CreatorID: admin.ID, DueDate: "30.06.2026",
	}); !errors.Is(err, ErrValidation) {
		t.Fatalf("ungültiges Datum: %v", err)
	}
	if _, err = store.CreateTask(ctx, admin.ID, CreateTaskInput{
		Title: "", AssigneeID: employee.ID, CreatorID: admin.ID, DueDate: "2026-06-30",
	}); !errors.Is(err, ErrValidation) {
		t.Fatalf("leerer Titel: %v", err)
	}
}

func TestTaskStatusFlow(t *testing.T) {
	store, admin, supervisor, employee := taskFixture(t)
	ctx := context.Background()
	task, err := store.CreateTask(ctx, supervisor.ID, CreateTaskInput{
		Title: "Werkzeug prüfen", AssigneeID: employee.ID, CreatorID: supervisor.ID,
		DueDate: "2026-06-30",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err = store.UpdateTaskStatus(ctx, employee, task.ID, TaskStatusDone, task.Version); !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("direkte Abnahme durch Mitarbeiter: %v", err)
	}
	task, err = store.UpdateTaskStatus(ctx, employee, task.ID, TaskStatusInProgress, task.Version)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != TaskStatusInProgress {
		t.Fatalf("Status = %s", task.Status)
	}
	task, err = store.UpdateTaskStatus(ctx, employee, task.ID, TaskStatusReview, task.Version)
	if err != nil {
		t.Fatal(err)
	}
	if task.AcceptedByID != nil {
		t.Fatalf("vorzeitige Abnahme: %+v", task)
	}
	if _, err = store.UpdateTaskStatus(ctx, admin, task.ID, TaskStatusDone, task.Version-1); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("veraltete Version: %v", err)
	}
	task, err = store.UpdateTaskStatus(ctx, supervisor, task.ID, TaskStatusDone, task.Version)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != TaskStatusDone || task.AcceptedByID == nil ||
		*task.AcceptedByID != supervisor.ID || task.AcceptedByName != "Meister" || task.AcceptedAt == "" {
		t.Fatalf("Abnahme = %+v", task)
	}
	if _, err = store.UpdateTaskStatus(ctx, employee, task.ID, TaskStatusInProgress, task.Version); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Mitarbeiter öffnet erledigte Aufgabe: %v", err)
	}
	task, err = store.UpdateTaskStatus(ctx, admin, task.ID, TaskStatusOpen, task.Version)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != TaskStatusOpen || task.AcceptedByID != nil || task.AcceptedByName != "" {
		t.Fatalf("Wiedereröffnung = %+v", task)
	}
}

func TestTaskPrioritiesAndComments(t *testing.T) {
	store, admin, supervisor, employee := taskFixture(t)
	ctx := context.Background()
	task, err := store.CreateTask(ctx, supervisor.ID, CreateTaskInput{
		Title: "Priorität", AssigneeID: employee.ID, CreatorID: supervisor.ID, DueDate: "2026-06-30",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.UpdateTaskEmployeePriority(ctx, supervisor, task.ID, intPtr(3), task.Version); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Vorgesetzter setzt Mitarbeiter-Priorität: %v", err)
	}
	task, err = store.UpdateTaskEmployeePriority(ctx, employee, task.ID, intPtr(5), task.Version)
	if err != nil {
		t.Fatal(err)
	}
	if task.EmployeePriority == nil || *task.EmployeePriority != 5 {
		t.Fatalf("Mitarbeiter-Priorität = %+v", task.EmployeePriority)
	}
	if _, err = store.UpdateTaskSupervisorPriority(ctx, employee, task.ID, intPtr(2), task.Version); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Mitarbeiter setzt Vorgesetzten-Priorität: %v", err)
	}
	task, err = store.UpdateTaskSupervisorPriority(ctx, admin, task.ID, intPtr(2), task.Version)
	if err != nil {
		t.Fatal(err)
	}
	if task.SupervisorPriority == nil || *task.SupervisorPriority != 2 {
		t.Fatalf("Vorgesetzten-Priorität = %+v", task.SupervisorPriority)
	}

	comment, err := store.AddTaskComment(ctx, employee, task.ID, "Erledigt bis Freitag.")
	if err != nil {
		t.Fatal(err)
	}
	if comment.SignatureName != "Geselle" || comment.EntityType != "task" {
		t.Fatalf("Kommentar = %+v", comment)
	}
	if _, err = store.AddTaskComment(ctx, employee, task.ID, "   "); !errors.Is(err, ErrValidation) {
		t.Fatalf("leerer Kommentar: %v", err)
	}

	detail, comments, err := store.TaskByID(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.CommentCount != 1 || len(comments) != 1 {
		t.Fatalf("Kommentare = %d / %d", detail.CommentCount, len(comments))
	}
}

func TestUpdateTaskResetsAssignment(t *testing.T) {
	store, _, supervisor, employee := taskFixture(t)
	ctx := context.Background()
	other, err := store.CreateUser(ctx, supervisor.ID, CreateUserInput{
		Name: "Azubi", Role: RoleEmployee, EmployeeType: EmployeeTypeAzubi,
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := store.CreateTask(ctx, supervisor.ID, CreateTaskInput{
		Title: "Umbau", AssigneeID: employee.ID, CreatorID: supervisor.ID, DueDate: "2026-06-30",
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err = store.UpdateTaskStatus(ctx, employee, task.ID, TaskStatusInProgress, task.Version)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := store.UpdateTask(ctx, supervisor, task.ID, UpdateTaskInput{
		Title: "Umbau", Description: "Neu zugewiesen", AssigneeID: other.ID,
		DueDate: "2026-07-01", Version: task.Version,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.AssigneeID != other.ID || updated.Status != TaskStatusOpen ||
		updated.Description != "Neu zugewiesen" || updated.Version != task.Version+1 {
		t.Fatalf("Zuweisungswechsel = %+v", updated)
	}
	if _, err = store.UpdateTask(ctx, employee, task.ID, UpdateTaskInput{
		Title: "Neu", AssigneeID: other.ID, DueDate: "2026-07-01", Version: updated.Version,
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("Mitarbeiter bearbeitet Aufgabe: %v", err)
	}
}

func intPtr(value int) *int { return &value }
