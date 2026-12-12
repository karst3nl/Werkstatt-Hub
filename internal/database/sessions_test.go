package database

import (
	"context"
	"testing"
	"time"
)

func TestSessionKinds(t *testing.T) {
	store := newTestStore(t)
	admin, _ := bootstrapAdmin(t, store)
	ctx := context.Background()

	adminToken, _, _, err := store.CreateSession(ctx, admin.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	adminSession, err := store.SessionByToken(ctx, adminToken)
	if err != nil {
		t.Fatal(err)
	}
	if adminSession.Kind != SessionKindAdmin {
		t.Fatalf("Admin-Sitzungsart = %q", adminSession.Kind)
	}

	employee, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Max", Role: RoleEmployee})
	if err != nil {
		t.Fatal(err)
	}
	nameToken, _, _, err := store.CreateSessionForKind(ctx, employee.ID, SessionKindName, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	nameSession, err := store.SessionByToken(ctx, nameToken)
	if err != nil {
		t.Fatal(err)
	}
	if nameSession.Kind != SessionKindName || nameSession.User.ID != employee.ID {
		t.Fatalf("Namenssitzung = %+v", nameSession)
	}
	if nameSession.User.EmployeeType != EmployeeTypeGeselle ||
		nameSession.User.EmployeeTypeLabel != "Geselle" {
		t.Fatalf("Mitarbeiterart der Sitzung = %+v", nameSession.User)
	}
	if _, _, _, err = store.CreateSessionForKind(ctx, employee.ID, "falsch", time.Hour); err == nil {
		t.Fatal("ungültige Sitzungsart wurde akzeptiert")
	}
}

func TestActiveUsers(t *testing.T) {
	store := newTestStore(t)
	admin, _ := bootstrapAdmin(t, store)
	ctx := context.Background()
	first, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Anna", Role: RoleEmployee})
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Bernd", Role: RoleSupervisor})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.UpdateUser(ctx, admin.ID, second.ID, UpdateUserInput{
		Name: second.Name, Role: second.Role, Active: false,
	}); err != nil {
		t.Fatal(err)
	}
	users, err := store.ActiveUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foundFirst := false
	for _, user := range users {
		if user.ID == first.ID {
			foundFirst = true
		}
		if user.ID == second.ID {
			t.Fatal("deaktivierter Benutzer ist in der Namensliste")
		}
	}
	if !foundFirst {
		t.Fatal("aktiver Benutzer fehlt in der Namensliste")
	}
}
