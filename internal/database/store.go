package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// Gemeinsame Fehler der Persistenzschicht. Handler übersetzen sie in
// HTTP-Status, ohne Datenbankdetails nach außen zu geben.
var (
	ErrNotFound           = errors.New("nicht gefunden")
	ErrConflict           = errors.New("bereits vorhanden")
	ErrValidation         = errors.New("ungültige Eingabe")
	ErrInvalidCredentials = errors.New("ungültige Anmeldung")
	ErrCurrentPassword    = errors.New("aktuelles Passwort falsch")
	ErrLastAdmin          = errors.New("letzter aktiver Admin")
	ErrForbidden          = errors.New("keine Berechtigung")
	ErrVersionConflict    = errors.New("veraltete Version")
	ErrTaskCompleted      = errors.New("Aufgabe ist erledigt")
	ErrInvalidStatus      = errors.New("ungültiger Statuswechsel")
	ErrSelfProtection     = errors.New("eigenes Konto geschützt")
	ErrPasswordRequired   = errors.New("Passwort erforderlich")
)

// ValidationError trägt eine konkrete, benutzerlesbare Meldung.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }
func (e *ValidationError) Unwrap() error { return ErrValidation }

func invalid(message string) error { return &ValidationError{Message: message} }

// Store bündelt alle Datenbankzugriffe der Anwendung.
type Store struct {
	db  *sql.DB
	now func() time.Time
}

// NewStore erzeugt eine Persistenzschicht um eine geöffnete Datenbank.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db, now: time.Now}
}

// Close schließt die zugrunde liegende Datenbank.
func (s *Store) Close() error { return s.db.Close() }

// Ping prüft, ob die Datenbank erreichbar ist.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// CountUsers zählt die aktuellen, nicht gelöschten Benutzer.
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE deleted = 0").Scan(&count)
	return count, err
}

func (s *Store) timestamp() string {
	return s.now().UTC().Format(time.RFC3339Nano)
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique constraint failed") ||
		strings.Contains(message, "constraint failed: unique")
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func parseTimestamp(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}
