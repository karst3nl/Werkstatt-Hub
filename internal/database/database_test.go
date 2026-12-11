package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func openTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := OpenWithMigration(path)
	if err != nil {
		t.Fatalf("OpenWithMigration: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestOpenWithMigrationCreatesCurrentSchema(t *testing.T) {
	db := openTestDatabase(t)
	version, err := SchemaVersion(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if version != CurrentSchema {
		t.Fatalf("Schema = %d, erwartet %d", version, CurrentSchema)
	}
	for _, table := range []string{"users", "audit_log", "schema_migrations"} {
		var count int
		if err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("Tabelle %s fehlt", table)
		}
	}
}

func TestOpenWithMigrationIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	for i := 0; i < 2; i++ {
		db, err := OpenWithMigration(path)
		if err != nil {
			t.Fatalf("Durchlauf %d: %v", i+1, err)
		}
		if err = db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRolesAreValidated(t *testing.T) {
	db := openTestDatabase(t)
	if _, err := db.Exec("INSERT INTO users(name, role, created_at) VALUES('Test', 'admin', '2026-01-01T00:00:00Z')"); err != nil {
		t.Fatalf("gültige Rolle abgewiesen: %v", err)
	}
	if _, err := db.Exec("INSERT INTO users(name, role, created_at) VALUES('Falsch', 'chef', '2026-01-01T00:00:00Z')"); err == nil {
		t.Fatal("ungültige Rolle wurde akzeptiert")
	}
}

func TestOpenRequiresCurrentSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.sqlite")
	db, err := Open(path)
	if err == nil {
		db.Close()
		t.Fatal("Open hat eine leere Datenbank akzeptiert")
	}
}

func TestChangedMigrationIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := OpenWithMigration(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("UPDATE schema_migrations SET checksum = 'manipuliert' WHERE version = 1"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = OpenWithMigration(path); err == nil {
		t.Fatal("manipulierte Migrationsprüfsumme wurde akzeptiert")
	}
}
