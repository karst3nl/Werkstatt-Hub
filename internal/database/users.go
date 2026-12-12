package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/karst3nl/werkstatt-hub/internal/auth"
)

// Rollen der Anwendung.
type Role string

const (
	RoleEmployee   Role = "mitarbeiter"
	RoleSupervisor Role = "vorgesetzter"
	RoleAdmin      Role = "admin"
)

// Valid prüft, ob die Rolle im Datenmodell erlaubt ist.
func (r Role) Valid() bool {
	switch r {
	case RoleEmployee, RoleSupervisor, RoleAdmin:
		return true
	default:
		return false
	}
}

// Label liefert die deutsche Anzeigeform.
func (r Role) Label() string {
	switch r {
	case RoleEmployee:
		return "Mitarbeiter"
	case RoleSupervisor:
		return "Vorgesetzter"
	case RoleAdmin:
		return "Admin"
	default:
		return string(r)
	}
}

// EmployeeType unterscheidet Azubi, Geselle und Büro.
type EmployeeType string

const (
	EmployeeTypeAzubi   EmployeeType = "azubi"
	EmployeeTypeGeselle EmployeeType = "geselle"
	EmployeeTypeBuero   EmployeeType = "buero"
)

// Valid prüft die Mitarbeiterart.
func (t EmployeeType) Valid() bool {
	switch t {
	case EmployeeTypeAzubi, EmployeeTypeGeselle, EmployeeTypeBuero:
		return true
	default:
		return false
	}
}

// Label liefert die deutsche Anzeigeform.
func (t EmployeeType) Label() string {
	switch t {
	case EmployeeTypeAzubi:
		return "Azubi"
	case EmployeeTypeGeselle:
		return "Geselle"
	case EmployeeTypeBuero:
		return "Büro"
	default:
		return string(t)
	}
}

// User ist die öffentliche Sicht auf einen Benutzer ohne Passwortdaten.
type User struct {
	ID                 int64        `json:"id"`
	Name               string       `json:"name"`
	Role               Role         `json:"role"`
	RoleLabel          string       `json:"role_label"`
	EmployeeType       EmployeeType `json:"employee_type"`
	EmployeeTypeLabel  string       `json:"employee_type_label"`
	Active             bool         `json:"active"`
	Deleted            bool         `json:"deleted"`
	HasPassword        bool         `json:"has_password"`
	MustChangePassword bool         `json:"must_change_password"`
	LastLoginAt        string       `json:"last_login_at"`
	CreatedAt          string       `json:"created_at"`
	UpdatedAt          string       `json:"updated_at"`
}

type userRecord struct {
	user        User
	hash        string
	salt        string
	iterations  int
	authVersion int64
}

const userColumns = `id, name, role, employee_type, active, deleted, password_hash <> '', must_change_password,
    last_login_at, created_at, updated_at`

const userRecordColumns = `id, name, role, employee_type, active, deleted, password_hash, password_salt,
    password_iterations, must_change_password, auth_version, last_login_at, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

type rowQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func scanUser(row rowScanner) (User, error) {
	var user User
	var role, employeeType string
	var active, deleted, hasPassword, mustChange int64
	err := row.Scan(&user.ID, &user.Name, &role, &employeeType, &active, &deleted, &hasPassword, &mustChange,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return User{}, err
	}
	user.Role = Role(role)
	user.RoleLabel = user.Role.Label()
	user.EmployeeType = EmployeeType(employeeType)
	user.EmployeeTypeLabel = user.EmployeeType.Label()
	user.Active = active == 1
	user.Deleted = deleted == 1
	user.HasPassword = hasPassword == 1
	user.MustChangePassword = mustChange == 1
	return user, nil
}

func scanUserRecord(row rowScanner) (userRecord, error) {
	var record userRecord
	var role, employeeType string
	var active, deleted, mustChange int64
	var iterations int64
	err := row.Scan(&record.user.ID, &record.user.Name, &role, &employeeType, &active, &deleted,
		&record.hash, &record.salt, &iterations, &mustChange, &record.authVersion,
		&record.user.LastLoginAt, &record.user.CreatedAt, &record.user.UpdatedAt)
	if err != nil {
		return userRecord{}, err
	}
	record.iterations = int(iterations)
	record.user.Role = Role(role)
	record.user.RoleLabel = record.user.Role.Label()
	record.user.EmployeeType = EmployeeType(employeeType)
	record.user.EmployeeTypeLabel = record.user.EmployeeType.Label()
	record.user.Active = active == 1
	record.user.Deleted = deleted == 1
	record.user.HasPassword = record.hash != ""
	record.user.MustChangePassword = mustChange == 1
	return record, nil
}

// UserByID liefert einen nicht gelöschten Benutzer.
func (s *Store) UserByID(ctx context.Context, id int64) (User, error) {
	record, err := userRecordByID(ctx, s.db, id)
	if err != nil {
		return User{}, err
	}
	if record.user.Deleted {
		return User{}, ErrNotFound
	}
	return record.user, nil
}

// ActiveUsers liefert alle aktiven, nicht gelöschten Benutzer alphabetisch.
func (s *Store) ActiveUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+userColumns+` FROM users
        WHERE deleted = 0 AND active = 1
        ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// ListUsers liefert alle aktuellen Benutzer, Admins zuerst.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+userColumns+` FROM users
        WHERE deleted = 0
        ORDER BY CASE role WHEN 'admin' THEN 0 WHEN 'vorgesetzter' THEN 1 ELSE 2 END,
                 name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func userRecordByID(ctx context.Context, q rowQueryer, id int64) (userRecord, error) {
	record, err := scanUserRecord(q.QueryRowContext(ctx, `SELECT `+userRecordColumns+` FROM users WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return userRecord{}, ErrNotFound
	}
	return record, err
}

func userRecordByName(ctx context.Context, q rowQueryer, name string) (userRecord, error) {
	record, err := scanUserRecord(q.QueryRowContext(ctx, `SELECT `+userRecordColumns+`
        FROM users WHERE name = ? COLLATE NOCASE AND deleted = 0`, strings.TrimSpace(name)))
	if errors.Is(err, sql.ErrNoRows) {
		return userRecord{}, ErrNotFound
	}
	return record, err
}

func countActiveAdmins(ctx context.Context, q rowQueryer) (int, error) {
	var count int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM users
        WHERE role = 'admin' AND active = 1 AND deleted = 0`).Scan(&count)
	return count, err
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", invalid("Name darf nicht leer sein")
	}
	if len([]rune(name)) > 100 {
		return "", invalid("Name darf höchstens 100 Zeichen haben")
	}
	return name, nil
}

func normalizeEmployeeType(role Role, employeeType EmployeeType) (EmployeeType, error) {
	switch role {
	case RoleAdmin, RoleSupervisor:
		return EmployeeTypeBuero, nil
	case RoleEmployee:
		if employeeType == "" {
			return EmployeeTypeGeselle, nil
		}
		if employeeType != EmployeeTypeAzubi && employeeType != EmployeeTypeGeselle {
			return "", invalid("Für Mitarbeiter bitte Azubi oder Geselle wählen")
		}
		return employeeType, nil
	default:
		return "", invalid("Ungültige Rolle")
	}
}

// CreateUserInput beschreibt eine neue Person.
type CreateUserInput struct {
	Name         string
	Role         Role
	EmployeeType EmployeeType
	Password     string
}

// UpdateUserInput beschreibt eine Änderung an einer Person.
type UpdateUserInput struct {
	Name         string
	Role         Role
	EmployeeType EmployeeType
	Active       bool
	Password     string
}

// AuthenticateAdmin prüft Name und Passwort eines aktiven Admins.
func (s *Store) AuthenticateAdmin(ctx context.Context, name, password string) (User, error) {
	if strings.TrimSpace(name) == "" || password == "" {
		return User{}, ErrInvalidCredentials
	}
	record, err := userRecordByName(ctx, s.db, name)
	if errors.Is(err, ErrNotFound) {
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, err
	}
	if record.user.Role != RoleAdmin || !record.user.Active || !record.user.HasPassword {
		return User{}, ErrInvalidCredentials
	}
	if !auth.VerifyPassword(password, auth.Hash{Value: record.hash, Salt: record.salt, Iterations: record.iterations}) {
		return User{}, ErrInvalidCredentials
	}

	now := s.timestamp()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE users SET last_login_at = ? WHERE id = ?`, now, record.user.ID); err != nil {
		return User{}, err
	}
	if err = s.insertAudit(ctx, tx, record.user.ID, "user.login", "user", record.user.ID,
		map[string]any{"name": record.user.Name, "role": record.user.Role}); err != nil {
		return User{}, err
	}
	if err = tx.Commit(); err != nil {
		return User{}, err
	}
	record.user.LastLoginAt = now
	return record.user, nil
}

// CreateUser legt eine Person an. Admins benötigen ein Passwort.
func (s *Store) CreateUser(ctx context.Context, actorID int64, input CreateUserInput) (User, error) {
	name, err := normalizeName(input.Name)
	if err != nil {
		return User{}, err
	}
	if !input.Role.Valid() {
		return User{}, invalid("Ungültige Rolle")
	}
	employeeType, err := normalizeEmployeeType(input.Role, input.EmployeeType)
	if err != nil {
		return User{}, err
	}
	hashValue, salt, iterations := "", "", 0
	mustChange := 0
	if input.Role == RoleAdmin {
		if input.Password == "" {
			return User{}, ErrPasswordRequired
		}
		if err = auth.ValidatePassword(input.Password); err != nil {
			return User{}, invalid(err.Error())
		}
		hash, hashErr := auth.HashPassword(input.Password)
		if hashErr != nil {
			return User{}, hashErr
		}
		hashValue, salt, iterations, mustChange = hash.Value, hash.Salt, hash.Iterations, 1
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	now := s.timestamp()
	result, err := tx.ExecContext(ctx, `INSERT INTO users(
            name, role, employee_type, active, deleted, password_hash, password_salt,
            password_iterations, must_change_password, created_at, updated_at)
        VALUES(?, ?, ?, 1, 0, ?, ?, ?, ?, ?, ?)`,
		name, string(input.Role), string(employeeType), hashValue, salt, iterations, mustChange, now, now)
	if isUniqueViolation(err) {
		return User{}, ErrConflict
	}
	if err != nil {
		return User{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return User{}, err
	}
	if err = s.insertAudit(ctx, tx, actorID, "user.create", "user", id,
		map[string]any{"name": name, "role": input.Role, "employee_type": employeeType}); err != nil {
		return User{}, err
	}
	if err = tx.Commit(); err != nil {
		return User{}, err
	}
	return s.UserByID(ctx, id)
}

// UpdateUser ändert Name, Rolle, Aktivierung oder setzt ein temporäres Passwort.
func (s *Store) UpdateUser(ctx context.Context, actorID, userID int64, input UpdateUserInput) (User, error) {
	name, err := normalizeName(input.Name)
	if err != nil {
		return User{}, err
	}
	if !input.Role.Valid() {
		return User{}, invalid("Ungültige Rolle")
	}
	employeeType, err := normalizeEmployeeType(input.Role, input.EmployeeType)
	if err != nil {
		return User{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	target, err := userRecordByID(ctx, tx, userID)
	if err != nil {
		return User{}, err
	}
	if target.user.Deleted {
		return User{}, ErrNotFound
	}
	if target.user.ID == actorID && (input.Role != RoleAdmin || !input.Active) {
		return User{}, ErrSelfProtection
	}
	if target.user.Role == RoleAdmin && target.user.Active && (input.Role != RoleAdmin || !input.Active) {
		count, countErr := countActiveAdmins(ctx, tx)
		if countErr != nil {
			return User{}, countErr
		}
		if count <= 1 {
			return User{}, ErrLastAdmin
		}
	}

	hashValue, salt, iterations := target.hash, target.salt, target.iterations
	mustChange := target.user.MustChangePassword
	passwordChanged := false
	switch {
	case input.Role != RoleAdmin:
		passwordChanged = target.user.HasPassword
		hashValue, salt, iterations, mustChange = "", "", 0, false
	case input.Password != "":
		if err = auth.ValidatePassword(input.Password); err != nil {
			return User{}, invalid(err.Error())
		}
		hash, hashErr := auth.HashPassword(input.Password)
		if hashErr != nil {
			return User{}, hashErr
		}
		hashValue, salt, iterations, mustChange = hash.Value, hash.Salt, hash.Iterations, true
		passwordChanged = true
	case !target.user.HasPassword:
		return User{}, ErrPasswordRequired
	}

	authVersion := target.authVersion
	if input.Role != target.user.Role || input.Active != target.user.Active || passwordChanged {
		authVersion++
	}
	now := s.timestamp()
	_, err = tx.ExecContext(ctx, `UPDATE users SET
            name = ?, role = ?, employee_type = ?, active = ?, password_hash = ?, password_salt = ?,
            password_iterations = ?, must_change_password = ?, auth_version = ?, updated_at = ?
        WHERE id = ?`,
		name, string(input.Role), string(employeeType), boolInt(input.Active), hashValue, salt, iterations,
		boolInt(mustChange), authVersion, now, userID)
	if isUniqueViolation(err) {
		return User{}, ErrConflict
	}
	if err != nil {
		return User{}, err
	}
	if input.Role != target.user.Role || input.Active != target.user.Active || passwordChanged {
		if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
			return User{}, err
		}
	}
	if err = s.insertAudit(ctx, tx, actorID, "user.update", "user", userID, map[string]any{
		"before": map[string]any{
			"name": target.user.Name, "role": target.user.Role,
			"employee_type": target.user.EmployeeType, "active": target.user.Active,
		},
		"after": map[string]any{
			"name": name, "role": input.Role,
			"employee_type": employeeType, "active": input.Active,
		},
		"password_changed": passwordChanged,
	}); err != nil {
		return User{}, err
	}
	if err = tx.Commit(); err != nil {
		return User{}, err
	}
	return s.UserByID(ctx, userID)
}

// DeleteUser markiert eine Person als gelöscht und beendet ihre Sitzungen.
func (s *Store) DeleteUser(ctx context.Context, actorID, userID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	target, err := userRecordByID(ctx, tx, userID)
	if err != nil {
		return err
	}
	if target.user.Deleted {
		return ErrNotFound
	}
	if target.user.ID == actorID {
		return ErrSelfProtection
	}
	if target.user.Role == RoleAdmin && target.user.Active {
		count, countErr := countActiveAdmins(ctx, tx)
		if countErr != nil {
			return countErr
		}
		if count <= 1 {
			return ErrLastAdmin
		}
	}
	now := s.timestamp()
	if _, err = tx.ExecContext(ctx, `UPDATE users SET deleted = 1, active = 0,
            auth_version = auth_version + 1, updated_at = ? WHERE id = ?`, now, userID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return err
	}
	if err = s.insertAudit(ctx, tx, actorID, "user.delete", "user", userID,
		map[string]any{"name": target.user.Name, "role": target.user.Role}); err != nil {
		return err
	}
	return tx.Commit()
}

// ChangePassword prüft das aktuelle Passwort und setzt ein neues.
func (s *Store) ChangePassword(ctx context.Context, userID int64, current, next string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	target, err := userRecordByID(ctx, tx, userID)
	if err != nil {
		return err
	}
	if !target.user.HasPassword || !auth.VerifyPassword(current,
		auth.Hash{Value: target.hash, Salt: target.salt, Iterations: target.iterations}) {
		return ErrCurrentPassword
	}
	if err = auth.ValidatePassword(next); err != nil {
		return invalid(err.Error())
	}
	if auth.VerifyPassword(next, auth.Hash{Value: target.hash, Salt: target.salt, Iterations: target.iterations}) {
		return invalid("Neues Passwort muss sich vom bisherigen unterscheiden")
	}
	hash, err := auth.HashPassword(next)
	if err != nil {
		return err
	}
	now := s.timestamp()
	if _, err = tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, password_salt = ?,
            password_iterations = ?, must_change_password = 0,
            auth_version = auth_version + 1, updated_at = ? WHERE id = ?`,
		hash.Value, hash.Salt, hash.Iterations, now, userID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return err
	}
	if err = s.insertAudit(ctx, tx, userID, "user.password_change", "user", userID,
		map[string]any{"name": target.user.Name}); err != nil {
		return err
	}
	return tx.Commit()
}
