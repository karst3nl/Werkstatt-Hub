package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/karst3nl/werkstatt-hub/internal/auth"
)

// BootstrapCredential ist ein einmalig ausgegebenes Startpasswort.
type BootstrapCredential struct {
	Name     string
	Password string
}

// EnsureAdminBootstrap richtet beim ersten Start das Admin-Konto ein und
// erzeugt für aktive Admins ohne Passwort jeweils ein einmaliges Startpasswort.
// Passwörter werden niemals im Audit-Log gespeichert.
func (s *Store) EnsureAdminBootstrap(ctx context.Context) ([]BootstrapCredential, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var activeAdmins int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM users
        WHERE role = 'admin' AND active = 1 AND deleted = 0`).Scan(&activeAdmins); err != nil {
		return nil, err
	}

	type admin struct {
		id   int64
		name string
	}
	admins := make([]admin, 0, 1)
	if activeAdmins == 0 {
		var conflict int64
		conflictErr := tx.QueryRowContext(ctx, `SELECT id FROM users
            WHERE name = 'Admin' COLLATE NOCASE AND deleted = 0`).Scan(&conflict)
		if conflictErr == nil {
			return nil, errors.New("Benutzer Admin existiert bereits ohne aktive Adminrolle; bitte Datenbank prüfen")
		}
		if !errors.Is(conflictErr, sql.ErrNoRows) {
			return nil, conflictErr
		}
		now := s.timestamp()
		result, execErr := tx.ExecContext(ctx, `INSERT INTO users(
                name, role, employee_type, active, deleted, created_at, updated_at)
            VALUES('Admin', 'admin', 'buero', 1, 0, ?, ?)`, now, now)
		if execErr != nil {
			return nil, execErr
		}
		id, idErr := result.LastInsertId()
		if idErr != nil {
			return nil, idErr
		}
		admins = append(admins, admin{id: id, name: "Admin"})
	} else {
		rows, queryErr := tx.QueryContext(ctx, `SELECT id, name FROM users
            WHERE role = 'admin' AND active = 1 AND deleted = 0 AND password_hash = ''
            ORDER BY id`)
		if queryErr != nil {
			return nil, queryErr
		}
		for rows.Next() {
			var current admin
			if err = rows.Scan(&current.id, &current.name); err != nil {
				rows.Close()
				return nil, err
			}
			admins = append(admins, current)
		}
		if err = rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		if err = rows.Close(); err != nil {
			return nil, err
		}
	}
	if len(admins) == 0 {
		return nil, nil
	}

	now := s.timestamp()
	credentials := make([]BootstrapCredential, 0, len(admins))
	for _, current := range admins {
		password := auth.GeneratePassword()
		if err = auth.ValidatePassword(password); err != nil {
			return nil, fmt.Errorf("Startpasswort ist ungültig: %w", err)
		}
		hash, hashErr := auth.HashPassword(password)
		if hashErr != nil {
			return nil, hashErr
		}
		if _, err = tx.ExecContext(ctx, `UPDATE users SET
                password_hash = ?, password_salt = ?, password_iterations = ?,
                must_change_password = 1, auth_version = auth_version + 1, updated_at = ?
            WHERE id = ?`,
			hash.Value, hash.Salt, hash.Iterations, now, current.id); err != nil {
			return nil, err
		}
		if err = s.insertAudit(ctx, tx, current.id, "user.bootstrap", "user", current.id,
			map[string]any{"name": current.name, "role": RoleAdmin, "employee_type": EmployeeTypeBuero}); err != nil {
			return nil, err
		}
		credentials = append(credentials, BootstrapCredential{Name: current.name, Password: password})
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return credentials, nil
}
