package database

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := OpenWithMigration(path)
	if err != nil {
		t.Fatal(err)
	}
	store := NewStore(db)
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func bootstrapAdmin(t *testing.T, store *Store) (User, string) {
	t.Helper()
	credentials, err := store.EnsureAdminBootstrap(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(credentials) != 1 {
		t.Fatalf("Bootstrap = %d Zugangsdaten, erwartet 1", len(credentials))
	}
	user, err := store.AuthenticateAdmin(context.Background(), credentials[0].Name, credentials[0].Password)
	if err != nil {
		t.Fatalf("AuthenticateAdmin: %v", err)
	}
	return user, credentials[0].Password
}

func TestEnsureAdminBootstrap(t *testing.T) {
	store := newTestStore(t)
	credentials, err := store.EnsureAdminBootstrap(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(credentials) != 1 || credentials[0].Name != "Admin" || credentials[0].Password == "" {
		t.Fatalf("unerwartete Bootstrap-Daten: %+v", credentials)
	}
	again, err := store.EnsureAdminBootstrap(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("zweiter Bootstrap lieferte %d Zugangsdaten", len(again))
	}
	user, err := store.AuthenticateAdmin(context.Background(), "admin", credentials[0].Password)
	if err != nil {
		t.Fatalf("Anmeldung mit Startpasswort: %v", err)
	}
	if user.Role != RoleAdmin || !user.MustChangePassword || user.EmployeeType != EmployeeTypeBuero {
		t.Fatalf("unerwarteter Benutzer: %+v", user)
	}
	if _, err = store.AuthenticateAdmin(context.Background(), "admin", "falsch"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("falsches Passwort: %v", err)
	}
}

func TestEmployeeTypes(t *testing.T) {
	store := newTestStore(t)
	admin, _ := bootstrapAdmin(t, store)
	if admin.EmployeeType != EmployeeTypeBuero || admin.EmployeeTypeLabel != "Büro" {
		t.Fatalf("Admin-Art = %+v", admin)
	}
	ctx := context.Background()

	azubi, err := store.CreateUser(ctx, admin.ID, CreateUserInput{
		Name: "Azubi", Role: RoleEmployee, EmployeeType: EmployeeTypeAzubi,
	})
	if err != nil {
		t.Fatal(err)
	}
	if azubi.EmployeeType != EmployeeTypeAzubi || azubi.EmployeeTypeLabel != "Azubi" {
		t.Fatalf("Azubi-Art = %+v", azubi)
	}
	geselle, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Geselle", Role: RoleEmployee})
	if err != nil {
		t.Fatal(err)
	}
	if geselle.EmployeeType != EmployeeTypeGeselle {
		t.Fatalf("Standard-Art = %+v", geselle)
	}
	supervisor, err := store.CreateUser(ctx, admin.ID, CreateUserInput{
		Name: "Büro", Role: RoleSupervisor, EmployeeType: EmployeeTypeAzubi,
	})
	if err != nil {
		t.Fatal(err)
	}
	if supervisor.EmployeeType != EmployeeTypeBuero {
		t.Fatalf("Vorgesetzten-Art = %+v", supervisor)
	}
	updated, err := store.UpdateUser(ctx, admin.ID, azubi.ID, UpdateUserInput{
		Name: azubi.Name, Role: RoleEmployee, EmployeeType: EmployeeTypeGeselle, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.EmployeeType != EmployeeTypeGeselle {
		t.Fatalf("geänderte Art = %+v", updated)
	}
	promoted, err := store.UpdateUser(ctx, admin.ID, azubi.ID, UpdateUserInput{
		Name: azubi.Name, Role: RoleSupervisor, EmployeeType: EmployeeTypeGeselle, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if promoted.EmployeeType != EmployeeTypeBuero {
		t.Fatalf("Beförderung = %+v", promoted)
	}
	if _, err = store.CreateUser(ctx, admin.ID, CreateUserInput{
		Name: "Falsch", Role: RoleEmployee, EmployeeType: EmployeeTypeBuero,
	}); !errors.Is(err, ErrValidation) {
		t.Fatalf("ungültige Mitarbeiterart: %v", err)
	}
}

func TestCreateUpdateDeleteUser(t *testing.T) {
	store := newTestStore(t)
	admin, _ := bootstrapAdmin(t, store)
	ctx := context.Background()

	employee, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Max", Role: RoleEmployee})
	if err != nil {
		t.Fatal(err)
	}
	if employee.HasPassword || employee.Active != true || employee.Role != RoleEmployee {
		t.Fatalf("unerwarteter Mitarbeiter: %+v", employee)
	}
	if _, err = store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "max", Role: RoleEmployee}); !errors.Is(err, ErrConflict) {
		t.Fatalf("doppelter Name: %v", err)
	}
	if _, err = store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Chef", Role: RoleAdmin}); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("Admin ohne Passwort: %v", err)
	}
	if _, err = store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Chef", Role: RoleAdmin, Password: "kurz"}); !errors.Is(err, ErrValidation) {
		t.Fatalf("kurzes Admin-Passwort: %v", err)
	}
	secondAdmin, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Chef", Role: RoleAdmin, Password: "Chef-Passwort-2026!"})
	if err != nil {
		t.Fatal(err)
	}
	if !secondAdmin.HasPassword || !secondAdmin.MustChangePassword {
		t.Fatalf("Admin ohne Passwortstatus: %+v", secondAdmin)
	}

	updated, err := store.UpdateUser(ctx, admin.ID, employee.ID, UpdateUserInput{
		Name: "Max Mustermann", Role: RoleSupervisor, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Max Mustermann" || updated.Role != RoleSupervisor {
		t.Fatalf("unerwartetes Update: %+v", updated)
	}

	demoted, err := store.UpdateUser(ctx, admin.ID, secondAdmin.ID, UpdateUserInput{
		Name: "Chef", Role: RoleEmployee, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if demoted.HasPassword || demoted.Role != RoleEmployee {
		t.Fatalf("Admin wurde nicht heruntergestuft: %+v", demoted)
	}

	users, err := store.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 3 {
		t.Fatalf("Benutzer = %d, erwartet 3", len(users))
	}

	if err = store.DeleteUser(ctx, admin.ID, employee.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.UserByID(ctx, employee.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("gelöschter Benutzer: %v", err)
	}
	users, err = store.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, user := range users {
		if user.ID == employee.ID {
			t.Fatal("gelöschter Benutzer ist noch in der Liste")
		}
	}
}

func TestSelfAndLastAdminProtection(t *testing.T) {
	store := newTestStore(t)
	admin, _ := bootstrapAdmin(t, store)
	ctx := context.Background()

	if _, err := store.UpdateUser(ctx, admin.ID, admin.ID, UpdateUserInput{
		Name: "Admin", Role: RoleEmployee, Active: true,
	}); !errors.Is(err, ErrSelfProtection) {
		t.Fatalf("Selbst-Herunterstufung: %v", err)
	}
	if err := store.DeleteUser(ctx, admin.ID, admin.ID); !errors.Is(err, ErrSelfProtection) {
		t.Fatalf("Selbst-Löschung: %v", err)
	}

	employee, err := store.CreateUser(ctx, admin.ID, CreateUserInput{Name: "Mitarbeiter", Role: RoleEmployee})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.UpdateUser(ctx, employee.ID, admin.ID, UpdateUserInput{
		Name: "Admin", Role: RoleEmployee, Active: true,
	}); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("letzter Admin heruntergestuft: %v", err)
	}
	if err = store.DeleteUser(ctx, employee.ID, admin.ID); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("letzter Admin gelöscht: %v", err)
	}
}

func TestChangePasswordInvalidatesSessions(t *testing.T) {
	store := newTestStore(t)
	admin, startPassword := bootstrapAdmin(t, store)
	ctx := context.Background()
	token, _, _, err := store.CreateSession(ctx, admin.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	if err = store.ChangePassword(ctx, admin.ID, "falsch", "Neues-Passwort-2026!"); !errors.Is(err, ErrCurrentPassword) {
		t.Fatalf("falsches aktuelles Passwort: %v", err)
	}
	if err = store.ChangePassword(ctx, admin.ID, startPassword, "kurz"); !errors.Is(err, ErrValidation) {
		t.Fatalf("kurzes neues Passwort: %v", err)
	}
	if err = store.ChangePassword(ctx, admin.ID, startPassword, startPassword); !errors.Is(err, ErrValidation) {
		t.Fatalf("gleiches Passwort: %v", err)
	}
	if err = store.ChangePassword(ctx, admin.ID, startPassword, "Neues-Passwort-2026!"); err != nil {
		t.Fatal(err)
	}
	if _, err = store.SessionByToken(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alte Sitzung ist noch gültig: %v", err)
	}
	if _, err = store.AuthenticateAdmin(ctx, "Admin", startPassword); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("altes Passwort ist noch gültig: %v", err)
	}
	user, err := store.AuthenticateAdmin(ctx, "Admin", "Neues-Passwort-2026!")
	if err != nil {
		t.Fatal(err)
	}
	if user.MustChangePassword {
		t.Fatal("Passwortwechselpflicht blieb bestehen")
	}
}

func TestSessionExpiry(t *testing.T) {
	store := newTestStore(t)
	admin, _ := bootstrapAdmin(t, store)
	ctx := context.Background()
	token, csrf, _, err := store.CreateSession(ctx, admin.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	session, err := store.SessionByToken(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if session.CSRF != csrf || session.User.ID != admin.ID {
		t.Fatalf("unerwartete Sitzung: %+v", session)
	}
	store.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err = store.SessionByToken(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatalf("abgelaufene Sitzung: %v", err)
	}
}

func TestPasswordlessExistingAdminGetsBootstrap(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	now := store.timestamp()
	if _, err := store.db.ExecContext(ctx, `INSERT INTO users(name, role, active, deleted, created_at, updated_at)
        VALUES('Chef', 'admin', 1, 0, ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	credentials, err := store.EnsureAdminBootstrap(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(credentials) != 1 || credentials[0].Name != "Chef" {
		t.Fatalf("unerwartete Bootstrap-Daten: %+v", credentials)
	}
	if _, err = store.AuthenticateAdmin(ctx, "Chef", credentials[0].Password); err != nil {
		t.Fatal(err)
	}
}
