package database

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/auth"
)

// Session ist eine aktive Admin- oder Namenssitzung.
type Session struct {
	ID        int64
	Kind      string
	CSRF      string
	ExpiresAt time.Time
	User      User
}

const (
	SessionKindAdmin = "admin"
	SessionKindName  = "name"
)

// CreateSession erzeugt eine Admin-Sitzung.
func (s *Store) CreateSession(ctx context.Context, userID int64, ttl time.Duration) (string, string, time.Time, error) {
	return s.CreateSessionForKind(ctx, userID, SessionKindAdmin, ttl)
}

// CreateSessionForKind erzeugt ein Sitzungstoken und speichert nur dessen Hash.
func (s *Store) CreateSessionForKind(ctx context.Context, userID int64, kind string, ttl time.Duration) (string, string, time.Time, error) {
	if ttl <= 0 {
		return "", "", time.Time{}, errors.New("Sitzungsdauer muss positiv sein")
	}
	if kind != SessionKindAdmin && kind != SessionKindName {
		return "", "", time.Time{}, errors.New("ungültige Sitzungsart")
	}
	token := auth.NewToken()
	csrf := auth.NewToken()
	now := s.now().UTC()
	expires := now.Add(ttl)
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions(
            kind, token_hash, csrf_token, user_id, created_at, expires_at, last_seen_at)
        VALUES(?, ?, ?, ?, ?, ?, ?)`,
		kind, auth.HashToken(token), csrf, userID,
		now.Format(time.RFC3339Nano), expires.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	if err != nil {
		return "", "", time.Time{}, err
	}
	return token, csrf, expires, nil
}

// SessionByToken lädt eine Sitzung anhand des Roh-Tokens. Abgelaufene oder
// ungültige Sitzungen werden entfernt und wie nicht vorhanden behandelt.
func (s *Store) SessionByToken(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrNotFound
	}
	var session Session
	var expires string
	var role, employeeType string
	var active, deleted, hasPassword, mustChange int64
	err := s.db.QueryRowContext(ctx, `SELECT s.id, s.kind, s.csrf_token, s.expires_at,
            u.id, u.name, u.role, u.employee_type, u.active, u.deleted, u.password_hash <> '',
            u.must_change_password, u.last_login_at, u.created_at, u.updated_at
        FROM sessions s JOIN users u ON u.id = s.user_id
        WHERE s.token_hash = ?`, auth.HashToken(token)).Scan(
		&session.ID, &session.Kind, &session.CSRF, &expires,
		&session.User.ID, &session.User.Name, &role, &employeeType, &active, &deleted, &hasPassword,
		&mustChange, &session.User.LastLoginAt, &session.User.CreatedAt, &session.User.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, err
	}
	session.User.Role = Role(role)
	session.User.RoleLabel = session.User.Role.Label()
	session.User.EmployeeType = EmployeeType(employeeType)
	session.User.EmployeeTypeLabel = session.User.EmployeeType.Label()
	session.User.Active = active == 1
	session.User.Deleted = deleted == 1
	session.User.HasPassword = hasPassword == 1
	session.User.MustChangePassword = mustChange == 1
	session.ExpiresAt = parseTimestamp(expires)
	if session.ExpiresAt.IsZero() || !session.ExpiresAt.After(s.now().UTC()) ||
		!session.User.Active || session.User.Deleted {
		_ = s.DeleteSession(ctx, token)
		return Session{}, ErrNotFound
	}
	return session, nil
}

// DeleteSession entfernt eine Sitzung anhand des Roh-Tokens.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", auth.HashToken(token))
	return err
}

// DeleteSessionsForUser beendet alle Sitzungen einer Person.
func (s *Store) DeleteSessionsForUser(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	return err
}

// DeleteExpiredSessions räumt abgelaufene Sitzungen auf.
func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?",
		s.now().UTC().Format(time.RFC3339Nano))
	return err
}
