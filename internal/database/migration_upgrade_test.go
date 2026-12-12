package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMigrationUpgradeFromVersion1(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.sqlite")
	files, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 2 {
		t.Skip("kein Upgrade-Pfad vorhanden")
	}
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = raw.Exec(`CREATE TABLE schema_migrations(
        version INTEGER PRIMARY KEY, name TEXT NOT NULL, checksum TEXT NOT NULL, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err = raw.Exec(files[0].body); err != nil {
		t.Fatal(err)
	}
	if _, err = raw.Exec("INSERT INTO schema_migrations(version, name, checksum, applied_at) VALUES(1, ?, ?, ?)",
		files[0].name, files[0].checksum, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err = raw.Exec(`INSERT INTO users(name, role, created_at) VALUES('Alt', 'mitarbeiter', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err = raw.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := OpenWithMigration(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	version, err := SchemaVersion(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if version != CurrentSchema {
		t.Fatalf("Schema = %d, erwartet %d", version, CurrentSchema)
	}
	var passwordHash, employeeType string
	if err = db.QueryRow("SELECT password_hash, employee_type FROM users WHERE name = 'Alt'").Scan(&passwordHash, &employeeType); err != nil {
		t.Fatal(err)
	}
	if passwordHash != "" {
		t.Fatalf("Alt hat unerwartet ein Passwort: %q", passwordHash)
	}
	if employeeType != string(EmployeeTypeGeselle) {
		t.Fatalf("Alt hat Mitarbeiterart %q", employeeType)
	}
	var sessions int
	if err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'sessions'").Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions != 1 {
		t.Fatal("sessions-Tabelle fehlt")
	}
	backups, err := filepath.Glob(path + ".backup-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("Sicherungen = %d, erwartet 1", len(backups))
	}
	if info, statErr := os.Stat(backups[0]); statErr != nil || info.Size() == 0 {
		t.Fatalf("Sicherung ist leer oder fehlt: %v", statErr)
	}
}
