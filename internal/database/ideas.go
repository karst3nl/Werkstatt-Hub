package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// IdeaStatus ist der Bearbeitungsstatus einer Idee.
type IdeaStatus string

const (
	IdeaStatusNew      IdeaStatus = "neu"
	IdeaStatusReview   IdeaStatus = "in_pruefung"
	IdeaStatusPlanned  IdeaStatus = "geplant"
	IdeaStatusDone     IdeaStatus = "umgesetzt"
	IdeaStatusRejected IdeaStatus = "abgelehnt"
)

// Valid prüft den Status.
func (s IdeaStatus) Valid() bool {
	switch s {
	case IdeaStatusNew, IdeaStatusReview, IdeaStatusPlanned, IdeaStatusDone, IdeaStatusRejected:
		return true
	default:
		return false
	}
}

// Label liefert die deutsche Anzeigeform.
func (s IdeaStatus) Label() string {
	switch s {
	case IdeaStatusNew:
		return "Neu"
	case IdeaStatusReview:
		return "In Prüfung"
	case IdeaStatusPlanned:
		return "Geplant"
	case IdeaStatusDone:
		return "Umgesetzt"
	case IdeaStatusRejected:
		return "Abgelehnt"
	default:
		return string(s)
	}
}

// Idea ist ein Eintrag im Ideenboard.
type Idea struct {
	ID                 int64      `json:"id"`
	Title              string     `json:"title"`
	Description        string     `json:"description"`
	Category           string     `json:"category"`
	Status             IdeaStatus `json:"status"`
	StatusLabel        string     `json:"status_label"`
	AuthorID           int64      `json:"author_id"`
	AuthorName         string     `json:"author_name"`
	SignatureName      string     `json:"signature_name"`
	SignedAt           string     `json:"signed_at"`
	EmployeePriority   *int       `json:"employee_priority"`
	SupervisorPriority *int       `json:"supervisor_priority"`
	Version            int64      `json:"version"`
	CommentCount       int        `json:"comment_count"`
	CreatedAt          string     `json:"created_at"`
	UpdatedAt          string     `json:"updated_at"`
}

// Comment ist ein Kommentar zu einem Beitrag.
type Comment struct {
	ID            int64  `json:"id"`
	EntityType    string `json:"entity_type"`
	EntityID      int64  `json:"entity_id"`
	AuthorID      int64  `json:"author_id"`
	AuthorName    string `json:"author_name"`
	Body          string `json:"body"`
	SignatureName string `json:"signature_name"`
	SignedAt      string `json:"signed_at"`
	CreatedAt     string `json:"created_at"`
}

// IdeaFilter steuert Liste und Suche.
type IdeaFilter struct {
	Category           string
	Status             IdeaStatus
	EmployeePriority   *int
	SupervisorPriority *int
	EmployeeUnrated    bool
	SupervisorUnrated  bool
	StrongDeviation    bool
	DeviationThreshold int
}

// IdeaSort steuert die Reihenfolge der Liste.
type IdeaSort string

const (
	IdeaSortUpdated            IdeaSort = "updated"
	IdeaSortCreated            IdeaSort = "created"
	IdeaSortEmployeePriority   IdeaSort = "employee_priority"
	IdeaSortSupervisorPriority IdeaSort = "supervisor_priority"
)

// Valid prüft die Sortierung.
func (s IdeaSort) Valid() bool {
	switch s {
	case IdeaSortUpdated, IdeaSortCreated, IdeaSortEmployeePriority, IdeaSortSupervisorPriority:
		return true
	default:
		return false
	}
}

// CreateIdeaInput beschreibt eine neue Idee.
type CreateIdeaInput struct {
	Title            string
	Description      string
	Category         string
	AuthorID         int64
	EmployeePriority *int
}

// UpdateIdeaInput beschreibt eine Änderung an einer Idee.
type UpdateIdeaInput struct {
	Title       string
	Description string
	Category    string
	Status      IdeaStatus
	Version     int64
}

const ideaColumns = `i.id, i.title, i.description, i.category, i.status, i.author_id,
    u.name, i.signature_name, i.signed_at, i.employee_priority, i.supervisor_priority,
    i.version, i.created_at, i.updated_at,
    (SELECT count(*) FROM comments c WHERE c.entity_type = 'idea' AND c.entity_id = i.id)`

type ideaScanner interface {
	Scan(dest ...any) error
}

func scanIdea(row ideaScanner) (Idea, error) {
	var idea Idea
	var status string
	var employee, supervisor sql.NullInt64
	var commentCount int64
	err := row.Scan(&idea.ID, &idea.Title, &idea.Description, &idea.Category, &status,
		&idea.AuthorID, &idea.AuthorName, &idea.SignatureName, &idea.SignedAt,
		&employee, &supervisor, &idea.Version, &idea.CreatedAt, &idea.UpdatedAt, &commentCount)
	if err != nil {
		return Idea{}, err
	}
	idea.Status = IdeaStatus(status)
	idea.StatusLabel = idea.Status.Label()
	if employee.Valid {
		value := int(employee.Int64)
		idea.EmployeePriority = &value
	}
	if supervisor.Valid {
		value := int(supervisor.Int64)
		idea.SupervisorPriority = &value
	}
	idea.CommentCount = int(commentCount)
	return idea, nil
}

func (s *Store) ideaByID(ctx context.Context, q rowQueryer, id int64) (Idea, error) {
	idea, err := scanIdea(q.QueryRowContext(ctx, `SELECT `+ideaColumns+`
        FROM ideas i JOIN users u ON u.id = i.author_id WHERE i.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Idea{}, ErrNotFound
	}
	return idea, err
}

// IdeaByID liefert eine Idee mit Kommentaren.
func (s *Store) IdeaByID(ctx context.Context, id int64) (Idea, []Comment, error) {
	idea, err := s.ideaByID(ctx, s.db, id)
	if err != nil {
		return Idea{}, nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.entity_type, c.entity_id, c.author_id,
            u.name, c.body, c.signature_name, c.signed_at, c.created_at
        FROM comments c JOIN users u ON u.id = c.author_id
        WHERE c.entity_type = 'idea' AND c.entity_id = ?
        ORDER BY c.id`, id)
	if err != nil {
		return Idea{}, nil, err
	}
	defer rows.Close()
	comments := make([]Comment, 0)
	for rows.Next() {
		var comment Comment
		if err = rows.Scan(&comment.ID, &comment.EntityType, &comment.EntityID,
			&comment.AuthorID, &comment.AuthorName, &comment.Body,
			&comment.SignatureName, &comment.SignedAt, &comment.CreatedAt); err != nil {
			return Idea{}, nil, err
		}
		comments = append(comments, comment)
	}
	return idea, comments, rows.Err()
}

// ListIdeas liefert die gefilterte Ideenliste.
func (s *Store) ListIdeas(ctx context.Context, filter IdeaFilter, sort IdeaSort) ([]Idea, error) {
	if !sort.Valid() {
		return nil, invalid("Ungültige Sortierung")
	}
	conditions := make([]string, 0, 8)
	args := make([]any, 0, 8)
	if filter.Category != "" {
		conditions = append(conditions, "i.category = ? COLLATE NOCASE")
		args = append(args, filter.Category)
	}
	if filter.Status != "" {
		if !filter.Status.Valid() {
			return nil, invalid("Ungültiger Status")
		}
		conditions = append(conditions, "i.status = ?")
		args = append(args, string(filter.Status))
	}
	if filter.EmployeeUnrated {
		conditions = append(conditions, "i.employee_priority IS NULL")
	} else if filter.EmployeePriority != nil {
		conditions = append(conditions, "i.employee_priority = ?")
		args = append(args, *filter.EmployeePriority)
	}
	if filter.SupervisorUnrated {
		conditions = append(conditions, "i.supervisor_priority IS NULL")
	} else if filter.SupervisorPriority != nil {
		conditions = append(conditions, "i.supervisor_priority = ?")
		args = append(args, *filter.SupervisorPriority)
	}
	if filter.StrongDeviation {
		conditions = append(conditions, `i.employee_priority IS NOT NULL
            AND i.supervisor_priority IS NOT NULL
            AND ABS(i.employee_priority - i.supervisor_priority) >= ?`)
		args = append(args, filter.DeviationThreshold)
	}
	query := `SELECT ` + ideaColumns + ` FROM ideas i JOIN users u ON u.id = i.author_id`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	switch sort {
	case IdeaSortEmployeePriority:
		query += " ORDER BY i.employee_priority IS NULL, i.employee_priority DESC, i.created_at DESC, i.id DESC"
	case IdeaSortSupervisorPriority:
		query += " ORDER BY i.supervisor_priority IS NULL, i.supervisor_priority DESC, i.created_at DESC, i.id DESC"
	case IdeaSortCreated:
		query += " ORDER BY i.created_at DESC, i.id DESC"
	default:
		query += " ORDER BY i.updated_at DESC, i.id DESC"
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ideas := make([]Idea, 0)
	for rows.Next() {
		idea, err := scanIdea(rows)
		if err != nil {
			return nil, err
		}
		ideas = append(ideas, idea)
	}
	return ideas, rows.Err()
}

// IdeaCategories liefert die bereits verwendeten Kategorien.
func (s *Store) IdeaCategories(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT category FROM ideas
        GROUP BY category COLLATE NOCASE ORDER BY category COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	categories := make([]string, 0)
	for rows.Next() {
		var category string
		if err = rows.Scan(&category); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func validateIdeaFields(title, description, category string) (string, string, string, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	category = strings.TrimSpace(category)
	if title == "" {
		return "", "", "", invalid("Titel darf nicht leer sein")
	}
	if len([]rune(title)) > 200 {
		return "", "", "", invalid("Titel darf höchstens 200 Zeichen haben")
	}
	if description == "" {
		return "", "", "", invalid("Beschreibung darf nicht leer sein")
	}
	if len([]rune(description)) > 10_000 {
		return "", "", "", invalid("Beschreibung darf höchstens 10000 Zeichen haben")
	}
	if category == "" {
		return "", "", "", invalid("Kategorie darf nicht leer sein")
	}
	if len([]rune(category)) > 100 {
		return "", "", "", invalid("Kategorie darf höchstens 100 Zeichen haben")
	}
	return title, description, category, nil
}

// CreateIdea legt eine Idee mit der Signatur des gewählten Erstellers an.
func (s *Store) CreateIdea(ctx context.Context, input CreateIdeaInput) (Idea, error) {
	title, description, category, err := validateIdeaFields(input.Title, input.Description, input.Category)
	if err != nil {
		return Idea{}, err
	}
	author, err := s.UserByID(ctx, input.AuthorID)
	if err != nil {
		return Idea{}, err
	}
	if !author.Active {
		return Idea{}, invalid("Ersteller ist nicht aktiv")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Idea{}, err
	}
	defer tx.Rollback()
	now := s.timestamp()
	var employeePriority any
	if input.EmployeePriority != nil {
		employeePriority = *input.EmployeePriority
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO ideas(
            title, description, category, status, author_id, signature_name, signed_at,
            employee_priority, version, created_at, updated_at)
        VALUES(?, ?, ?, 'neu', ?, ?, ?, ?, 1, ?, ?)`,
		title, description, category, author.ID, author.Name, now, employeePriority, now, now)
	if err != nil {
		return Idea{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Idea{}, err
	}
	if err = s.insertAudit(ctx, tx, author.ID, "idea.create", "idea", id, map[string]any{
		"title": title, "category": category, "status": IdeaStatusNew,
		"employee_priority": input.EmployeePriority,
	}); err != nil {
		return Idea{}, err
	}
	if err = tx.Commit(); err != nil {
		return Idea{}, err
	}
	return s.ideaByID(ctx, s.db, id)
}

// CanEditIdea prüft Text- und Kategorieänderungen.
func CanEditIdea(actor User, idea Idea) bool {
	return actor.Role == RoleAdmin || actor.Role == RoleSupervisor || actor.ID == idea.AuthorID
}

// CanChangeIdeaStatus prüft Statusänderungen.
func CanChangeIdeaStatus(actor User) bool {
	return actor.Role == RoleAdmin || actor.Role == RoleSupervisor
}

// CanSetEmployeePriority prüft die Mitarbeiter-Priorität.
func CanSetEmployeePriority(actor User, idea Idea) bool {
	return actor.Role == RoleEmployee || actor.ID == idea.AuthorID
}

// CanSetSupervisorPriority prüft die Vorgesetzten-Priorität.
func CanSetSupervisorPriority(actor User) bool {
	return actor.Role == RoleAdmin || actor.Role == RoleSupervisor
}

// UpdateIdea ändert Text, Kategorie und Status mit Versionsprüfung.
func (s *Store) UpdateIdea(ctx context.Context, actor User, id int64, input UpdateIdeaInput) (Idea, error) {
	title, description, category, err := validateIdeaFields(input.Title, input.Description, input.Category)
	if err != nil {
		return Idea{}, err
	}
	if !input.Status.Valid() {
		return Idea{}, invalid("Ungültiger Status")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Idea{}, err
	}
	defer tx.Rollback()
	idea, err := s.ideaByID(ctx, tx, id)
	if err != nil {
		return Idea{}, err
	}
	if idea.Version != input.Version {
		return Idea{}, ErrVersionConflict
	}
	if !CanEditIdea(actor, idea) {
		return Idea{}, ErrForbidden
	}
	if input.Status != idea.Status && !CanChangeIdeaStatus(actor) {
		return Idea{}, ErrForbidden
	}
	if title == idea.Title && description == idea.Description && category == idea.Category && input.Status == idea.Status {
		return idea, nil
	}
	now := s.timestamp()
	if _, err = tx.ExecContext(ctx, `UPDATE ideas SET title = ?, description = ?, category = ?,
            status = ?, version = version + 1, updated_at = ? WHERE id = ?`,
		title, description, category, string(input.Status), now, id); err != nil {
		return Idea{}, err
	}
	if err = s.insertAudit(ctx, tx, actor.ID, "idea.update", "idea", id, map[string]any{
		"before": map[string]any{
			"title": idea.Title, "description": idea.Description, "category": idea.Category, "status": idea.Status,
		},
		"after": map[string]any{
			"title": title, "description": description, "category": category, "status": input.Status,
		},
	}); err != nil {
		return Idea{}, err
	}
	if err = tx.Commit(); err != nil {
		return Idea{}, err
	}
	return s.ideaByID(ctx, s.db, id)
}

// UpdateEmployeePriority setzt oder löscht die Mitarbeiter-Priorität.
func (s *Store) UpdateEmployeePriority(ctx context.Context, actor User, id int64, value *int, version int64) (Idea, error) {
	return s.updateIdeaPriority(ctx, actor, id, value, version, true)
}

// UpdateSupervisorPriority setzt oder löscht die Vorgesetzten-Priorität.
func (s *Store) UpdateSupervisorPriority(ctx context.Context, actor User, id int64, value *int, version int64) (Idea, error) {
	return s.updateIdeaPriority(ctx, actor, id, value, version, false)
}

func (s *Store) updateIdeaPriority(ctx context.Context, actor User, id int64, value *int, version int64, employee bool) (Idea, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Idea{}, err
	}
	defer tx.Rollback()
	idea, err := s.ideaByID(ctx, tx, id)
	if err != nil {
		return Idea{}, err
	}
	if idea.Version != version {
		return Idea{}, ErrVersionConflict
	}
	if employee {
		if !CanSetEmployeePriority(actor, idea) {
			return Idea{}, ErrForbidden
		}
	} else if !CanSetSupervisorPriority(actor) {
		return Idea{}, ErrForbidden
	}
	current := idea.SupervisorPriority
	column := "supervisor_priority"
	action := "idea.supervisor_priority"
	if employee {
		current = idea.EmployeePriority
		column = "employee_priority"
		action = "idea.employee_priority"
	}
	if equalPriority(current, value) {
		return idea, nil
	}
	now := s.timestamp()
	var stored any
	if value != nil {
		stored = *value
	}
	if _, err = tx.ExecContext(ctx, `UPDATE ideas SET `+column+` = ?, version = version + 1,
            updated_at = ? WHERE id = ?`, stored, now, id); err != nil {
		return Idea{}, err
	}
	if err = s.insertAudit(ctx, tx, actor.ID, action, "idea", id, map[string]any{
		"before": current,
		"after":  value,
	}); err != nil {
		return Idea{}, err
	}
	if err = tx.Commit(); err != nil {
		return Idea{}, err
	}
	return s.ideaByID(ctx, s.db, id)
}

func equalPriority(first, second *int) bool {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	return *first == *second
}

// AddIdeaComment legt einen signierten Kommentar an.
func (s *Store) AddIdeaComment(ctx context.Context, actor User, ideaID int64, body string) (Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return Comment{}, invalid("Kommentar darf nicht leer sein")
	}
	if len([]rune(body)) > 2_000 {
		return Comment{}, invalid("Kommentar darf höchstens 2000 Zeichen haben")
	}
	if _, err := s.ideaByID(ctx, s.db, ideaID); err != nil {
		return Comment{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Comment{}, err
	}
	defer tx.Rollback()
	now := s.timestamp()
	result, err := tx.ExecContext(ctx, `INSERT INTO comments(
            entity_type, entity_id, author_id, body, signature_name, signed_at, created_at)
        VALUES('idea', ?, ?, ?, ?, ?, ?)`, ideaID, actor.ID, body, actor.Name, now, now)
	if err != nil {
		return Comment{}, err
	}
	commentID, err := result.LastInsertId()
	if err != nil {
		return Comment{}, err
	}
	if err = s.insertAudit(ctx, tx, actor.ID, "comment.create", "idea", ideaID,
		map[string]any{"comment_id": commentID}); err != nil {
		return Comment{}, err
	}
	if err = tx.Commit(); err != nil {
		return Comment{}, err
	}
	var comment Comment
	if err = s.db.QueryRowContext(ctx, `SELECT c.id, c.entity_type, c.entity_id, c.author_id,
            u.name, c.body, c.signature_name, c.signed_at, c.created_at
        FROM comments c JOIN users u ON u.id = c.author_id WHERE c.id = ?`, commentID).Scan(
		&comment.ID, &comment.EntityType, &comment.EntityID, &comment.AuthorID,
		&comment.AuthorName, &comment.Body, &comment.SignatureName, &comment.SignedAt,
		&comment.CreatedAt); err != nil {
		return Comment{}, err
	}
	return comment, nil
}
