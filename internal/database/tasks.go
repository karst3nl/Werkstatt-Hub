package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// TaskStatus ist der Kanban-Status einer Aufgabe.
type TaskStatus string

const (
	TaskStatusOpen       TaskStatus = "offen"
	TaskStatusInProgress TaskStatus = "in_arbeit"
	TaskStatusReview     TaskStatus = "zur_kontrolle"
	TaskStatusDone       TaskStatus = "erledigt"
)

// Valid prüft den Status.
func (s TaskStatus) Valid() bool {
	switch s {
	case TaskStatusOpen, TaskStatusInProgress, TaskStatusReview, TaskStatusDone:
		return true
	default:
		return false
	}
}

// Label liefert die deutsche Anzeigeform.
func (s TaskStatus) Label() string {
	switch s {
	case TaskStatusOpen:
		return "Offen"
	case TaskStatusInProgress:
		return "In Arbeit"
	case TaskStatusReview:
		return "Zur Kontrolle"
	case TaskStatusDone:
		return "Erledigt"
	default:
		return string(s)
	}
}

// Task ist ein Eintrag im Aufgabenboard.
type Task struct {
	ID                 int64        `json:"id"`
	Title              string       `json:"title"`
	Description        string       `json:"description"`
	Status             TaskStatus   `json:"status"`
	StatusLabel        string       `json:"status_label"`
	AssigneeID         int64        `json:"assignee_id"`
	AssigneeName       string       `json:"assignee_name"`
	AssigneeType       EmployeeType `json:"assignee_type"`
	AssigneeTypeLabel  string       `json:"assignee_type_label"`
	CreatorID          int64        `json:"creator_id"`
	CreatorName        string       `json:"creator_name"`
	CreatorType        EmployeeType `json:"creator_type"`
	CreatorTypeLabel   string       `json:"creator_type_label"`
	SignatureName      string       `json:"signature_name"`
	SignedAt           string       `json:"signed_at"`
	DueDate            string       `json:"due_date"`
	EmployeePriority   *int         `json:"employee_priority"`
	SupervisorPriority *int         `json:"supervisor_priority"`
	AcceptedByID       *int64       `json:"accepted_by_id"`
	AcceptedByName     string       `json:"accepted_by_name"`
	AcceptedAt         string       `json:"accepted_at"`
	Version            int64        `json:"version"`
	CommentCount       int          `json:"comment_count"`
	CreatedAt          string       `json:"created_at"`
	UpdatedAt          string       `json:"updated_at"`
}

// TaskFilter steuert die Aufgabenliste.
type TaskFilter struct {
	AssigneeID *int64
	Status     *TaskStatus
}

// CreateTaskInput beschreibt eine neue Aufgabe.
type CreateTaskInput struct {
	Title              string
	Description        string
	AssigneeID         int64
	CreatorID          int64
	DueDate            string
	SupervisorPriority *int
}

// UpdateTaskInput beschreibt eine Änderung an einer Aufgabe.
type UpdateTaskInput struct {
	Title       string
	Description string
	AssigneeID  int64
	DueDate     string
	Version     int64
}

const taskColumns = `t.id, t.title, t.description, t.status, t.assignee_id, a.name, a.employee_type,
    t.creator_id, c.name, c.employee_type, t.signature_name, t.signed_at, t.due_date,
    t.employee_priority, t.supervisor_priority, t.accepted_by_id, t.accepted_by_name,
    t.accepted_at, t.version, t.created_at, t.updated_at,
    (SELECT count(*) FROM comments cm WHERE cm.entity_type = 'task' AND cm.entity_id = t.id)`

func scanTask(row ideaScanner) (Task, error) {
	var task Task
	var status, assigneeType, creatorType string
	var employee, supervisor sql.NullInt64
	var acceptedBy sql.NullInt64
	var commentCount int64
	err := row.Scan(&task.ID, &task.Title, &task.Description, &status,
		&task.AssigneeID, &task.AssigneeName, &assigneeType,
		&task.CreatorID, &task.CreatorName, &creatorType,
		&task.SignatureName, &task.SignedAt, &task.DueDate,
		&employee, &supervisor, &acceptedBy, &task.AcceptedByName, &task.AcceptedAt,
		&task.Version, &task.CreatedAt, &task.UpdatedAt, &commentCount)
	if err != nil {
		return Task{}, err
	}
	task.Status = TaskStatus(status)
	task.StatusLabel = task.Status.Label()
	task.AssigneeType = EmployeeType(assigneeType)
	task.AssigneeTypeLabel = task.AssigneeType.Label()
	task.CreatorType = EmployeeType(creatorType)
	task.CreatorTypeLabel = task.CreatorType.Label()
	if employee.Valid {
		value := int(employee.Int64)
		task.EmployeePriority = &value
	}
	if supervisor.Valid {
		value := int(supervisor.Int64)
		task.SupervisorPriority = &value
	}
	if acceptedBy.Valid {
		value := acceptedBy.Int64
		task.AcceptedByID = &value
	}
	task.CommentCount = int(commentCount)
	return task, nil
}

func (s *Store) taskByID(ctx context.Context, q rowQueryer, id int64) (Task, error) {
	task, err := scanTask(q.QueryRowContext(ctx, `SELECT `+taskColumns+`
        FROM tasks t
        JOIN users a ON a.id = t.assignee_id
        JOIN users c ON c.id = t.creator_id
        WHERE t.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return task, err
}

// TaskByID liefert eine Aufgabe mit Kommentaren.
func (s *Store) TaskByID(ctx context.Context, id int64) (Task, []Comment, error) {
	task, err := s.taskByID(ctx, s.db, id)
	if err != nil {
		return Task{}, nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.entity_type, c.entity_id, c.author_id,
            u.name, c.body, c.signature_name, c.signed_at, c.created_at
        FROM comments c JOIN users u ON u.id = c.author_id
        WHERE c.entity_type = 'task' AND c.entity_id = ?
        ORDER BY c.id`, id)
	if err != nil {
		return Task{}, nil, err
	}
	defer rows.Close()
	comments := make([]Comment, 0)
	for rows.Next() {
		var comment Comment
		if err = rows.Scan(&comment.ID, &comment.EntityType, &comment.EntityID,
			&comment.AuthorID, &comment.AuthorName, &comment.Body,
			&comment.SignatureName, &comment.SignedAt, &comment.CreatedAt); err != nil {
			return Task{}, nil, err
		}
		comments = append(comments, comment)
	}
	return task, comments, rows.Err()
}

// ListTasks liefert Aufgaben, optional nach Zugewiesenem oder Status gefiltert.
func (s *Store) ListTasks(ctx context.Context, filter TaskFilter) ([]Task, error) {
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if filter.AssigneeID != nil {
		conditions = append(conditions, "t.assignee_id = ?")
		args = append(args, *filter.AssigneeID)
	}
	if filter.Status != nil {
		if !filter.Status.Valid() {
			return nil, invalid("Ungültiger Aufgabenstatus")
		}
		conditions = append(conditions, "t.status = ?")
		args = append(args, string(*filter.Status))
	}
	query := `SELECT ` + taskColumns + ` FROM tasks t
        JOIN users a ON a.id = t.assignee_id
        JOIN users c ON c.id = t.creator_id`
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY t.due_date ASC, t.created_at DESC, t.id DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := make([]Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func validateTaskFields(title, description string) (string, string, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" {
		return "", "", invalid("Titel darf nicht leer sein")
	}
	if len([]rune(title)) > 200 {
		return "", "", invalid("Titel darf höchstens 200 Zeichen haben")
	}
	if len([]rune(description)) > 5_000 {
		return "", "", invalid("Beschreibung darf höchstens 5000 Zeichen haben")
	}
	return title, description, nil
}

func validateDueDate(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", invalid("Fälligkeitsdatum ist erforderlich")
	}
	if _, err := time.Parse("2006-01-02", value); err != nil {
		return "", invalid("Fälligkeitsdatum muss im Format YYYY-MM-DD vorliegen")
	}
	return value, nil
}

func taskAssignee(ctx context.Context, q rowQueryer, id int64) (User, error) {
	if id <= 0 {
		return User{}, invalid("Bitte einen Mitarbeiter auswählen")
	}
	user, err := userRecordByID(ctx, q, id)
	if errors.Is(err, ErrNotFound) {
		return User{}, invalid("Zugewiesener Mitarbeiter wurde nicht gefunden")
	}
	if err != nil {
		return User{}, err
	}
	if user.user.Role != RoleEmployee || !user.user.Active || user.user.Deleted {
		return User{}, invalid("Aufgaben können nur aktiven Mitarbeitern zugewiesen werden")
	}
	return user.user, nil
}

func taskCreator(ctx context.Context, q rowQueryer, id int64) (User, error) {
	if id <= 0 {
		return User{}, invalid("Bitte einen Ersteller auswählen")
	}
	user, err := userRecordByID(ctx, q, id)
	if errors.Is(err, ErrNotFound) {
		return User{}, invalid("Ersteller wurde nicht gefunden")
	}
	if err != nil {
		return User{}, err
	}
	if (user.user.Role != RoleSupervisor && user.user.Role != RoleAdmin) ||
		!user.user.Active || user.user.Deleted {
		return User{}, invalid("Ersteller muss ein aktiver Vorgesetzter oder Admin sein")
	}
	return user.user, nil
}

// CreateTask legt eine Aufgabe an. Der Audit-Akteur ist die handelnde Sitzung.
func (s *Store) CreateTask(ctx context.Context, actorID int64, input CreateTaskInput) (Task, error) {
	title, description, err := validateTaskFields(input.Title, input.Description)
	if err != nil {
		return Task{}, err
	}
	dueDate, err := validateDueDate(input.DueDate)
	if err != nil {
		return Task{}, err
	}
	assignee, err := taskAssignee(ctx, s.db, input.AssigneeID)
	if err != nil {
		return Task{}, err
	}
	creator, err := taskCreator(ctx, s.db, input.CreatorID)
	if err != nil {
		return Task{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	now := s.timestamp()
	var supervisor any
	if input.SupervisorPriority != nil {
		supervisor = *input.SupervisorPriority
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO tasks(
            title, description, status, assignee_id, creator_id, signature_name, signed_at,
            due_date, supervisor_priority, version, created_at, updated_at)
        VALUES(?, ?, 'offen', ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
		title, description, assignee.ID, creator.ID, creator.Name, now, dueDate, supervisor, now, now)
	if err != nil {
		return Task{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Task{}, err
	}
	if err = s.insertAudit(ctx, tx, actorID, "task.create", "task", id, map[string]any{
		"title": title, "assignee_id": assignee.ID, "creator_id": creator.ID,
		"due_date": dueDate, "supervisor_priority": input.SupervisorPriority,
	}); err != nil {
		return Task{}, err
	}
	if err = tx.Commit(); err != nil {
		return Task{}, err
	}
	return s.taskByID(ctx, s.db, id)
}

// CanEditTask prüft Inhalts- und Zuweisungsänderungen.
func CanEditTask(actor User) bool {
	return actor.Role == RoleAdmin || actor.Role == RoleSupervisor
}

// CanSetTaskEmployeePriority prüft die Mitarbeiter-Priorität.
func CanSetTaskEmployeePriority(actor User, task Task) bool {
	return actor.ID == task.AssigneeID
}

// CanSetTaskSupervisorPriority prüft die Vorgesetzten-Priorität.
func CanSetTaskSupervisorPriority(actor User) bool {
	return actor.Role == RoleAdmin || actor.Role == RoleSupervisor
}

// CanChangeTaskStatus prüft einen Statuswechsel.
func CanChangeTaskStatus(actor User, task Task, next TaskStatus) bool {
	if next == TaskStatusDone {
		return (actor.Role == RoleAdmin || actor.Role == RoleSupervisor) && task.Status == TaskStatusReview
	}
	if task.Status == TaskStatusDone {
		return actor.Role == RoleAdmin || actor.Role == RoleSupervisor
	}
	if actor.ID == task.AssigneeID {
		return next == TaskStatusOpen || next == TaskStatusInProgress || next == TaskStatusReview
	}
	return actor.Role == RoleAdmin || actor.Role == RoleSupervisor
}

// UpdateTask ändert Inhalt, Fälligkeit und Zuweisung.
func (s *Store) UpdateTask(ctx context.Context, actor User, id int64, input UpdateTaskInput) (Task, error) {
	if !CanEditTask(actor) {
		return Task{}, ErrForbidden
	}
	title, description, err := validateTaskFields(input.Title, input.Description)
	if err != nil {
		return Task{}, err
	}
	dueDate, err := validateDueDate(input.DueDate)
	if err != nil {
		return Task{}, err
	}
	assignee, err := taskAssignee(ctx, s.db, input.AssigneeID)
	if err != nil {
		return Task{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	task, err := s.taskByID(ctx, tx, id)
	if err != nil {
		return Task{}, err
	}
	if task.Version != input.Version {
		return Task{}, ErrVersionConflict
	}
	if task.Status == TaskStatusDone {
		return Task{}, ErrTaskCompleted
	}
	if title == task.Title && description == task.Description &&
		assignee.ID == task.AssigneeID && dueDate == task.DueDate {
		return task, nil
	}
	status := task.Status
	acceptedByID := any(nil)
	acceptedByName := task.AcceptedByName
	acceptedAt := task.AcceptedAt
	if assignee.ID != task.AssigneeID {
		status = TaskStatusOpen
		acceptedByName = ""
		acceptedAt = ""
	}
	now := s.timestamp()
	if _, err = tx.ExecContext(ctx, `UPDATE tasks SET title = ?, description = ?, assignee_id = ?,
            due_date = ?, status = ?, accepted_by_id = ?, accepted_by_name = ?, accepted_at = ?,
            version = version + 1, updated_at = ? WHERE id = ?`,
		title, description, assignee.ID, dueDate, string(status), acceptedByID,
		acceptedByName, acceptedAt, now, id); err != nil {
		return Task{}, err
	}
	if err = s.insertAudit(ctx, tx, actor.ID, "task.update", "task", id, map[string]any{
		"before": map[string]any{
			"title": task.Title, "description": task.Description,
			"assignee_id": task.AssigneeID, "due_date": task.DueDate,
		},
		"after": map[string]any{
			"title": title, "description": description,
			"assignee_id": assignee.ID, "due_date": dueDate,
		},
	}); err != nil {
		return Task{}, err
	}
	if err = tx.Commit(); err != nil {
		return Task{}, err
	}
	return s.taskByID(ctx, s.db, id)
}

// UpdateTaskStatus setzt den Kanban-Status und speichert eine Abnahme.
func (s *Store) UpdateTaskStatus(ctx context.Context, actor User, id int64, next TaskStatus, version int64) (Task, error) {
	if !next.Valid() {
		return Task{}, invalid("Ungültiger Aufgabenstatus")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	task, err := s.taskByID(ctx, tx, id)
	if err != nil {
		return Task{}, err
	}
	if task.Version != version {
		return Task{}, ErrVersionConflict
	}
	if next == task.Status {
		return task, nil
	}
	if !CanChangeTaskStatus(actor, task, next) {
		if next == TaskStatusDone {
			return Task{}, ErrInvalidStatus
		}
		return Task{}, ErrForbidden
	}
	now := s.timestamp()
	acceptedByID := any(nil)
	acceptedByName := ""
	acceptedAt := ""
	if next == TaskStatusDone {
		acceptedByID = actor.ID
		acceptedByName = actor.Name
		acceptedAt = now
	}
	if _, err = tx.ExecContext(ctx, `UPDATE tasks SET status = ?, accepted_by_id = ?,
            accepted_by_name = ?, accepted_at = ?, version = version + 1, updated_at = ?
        WHERE id = ?`, string(next), acceptedByID, acceptedByName, acceptedAt, now, id); err != nil {
		return Task{}, err
	}
	if err = s.insertAudit(ctx, tx, actor.ID, "task.status", "task", id, map[string]any{
		"before": task.Status, "after": next,
	}); err != nil {
		return Task{}, err
	}
	if err = tx.Commit(); err != nil {
		return Task{}, err
	}
	return s.taskByID(ctx, s.db, id)
}

// UpdateTaskEmployeePriority setzt oder löscht die Mitarbeiter-Priorität.
func (s *Store) UpdateTaskEmployeePriority(ctx context.Context, actor User, id int64, value *int, version int64) (Task, error) {
	return s.updateTaskPriority(ctx, actor, id, value, version, true)
}

// UpdateTaskSupervisorPriority setzt oder löscht die Vorgesetzten-Priorität.
func (s *Store) UpdateTaskSupervisorPriority(ctx context.Context, actor User, id int64, value *int, version int64) (Task, error) {
	return s.updateTaskPriority(ctx, actor, id, value, version, false)
}

func (s *Store) updateTaskPriority(ctx context.Context, actor User, id int64, value *int, version int64, employee bool) (Task, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	task, err := s.taskByID(ctx, tx, id)
	if err != nil {
		return Task{}, err
	}
	if task.Version != version {
		return Task{}, ErrVersionConflict
	}
	if employee {
		if !CanSetTaskEmployeePriority(actor, task) {
			return Task{}, ErrForbidden
		}
	} else if !CanSetTaskSupervisorPriority(actor) {
		return Task{}, ErrForbidden
	}
	current := task.SupervisorPriority
	column := "supervisor_priority"
	action := "task.supervisor_priority"
	if employee {
		current = task.EmployeePriority
		column = "employee_priority"
		action = "task.employee_priority"
	}
	if equalPriority(current, value) {
		return task, nil
	}
	now := s.timestamp()
	var stored any
	if value != nil {
		stored = *value
	}
	if _, err = tx.ExecContext(ctx, `UPDATE tasks SET `+column+` = ?, version = version + 1,
            updated_at = ? WHERE id = ?`, stored, now, id); err != nil {
		return Task{}, err
	}
	if err = s.insertAudit(ctx, tx, actor.ID, action, "task", id, map[string]any{
		"before": current, "after": value,
	}); err != nil {
		return Task{}, err
	}
	if err = tx.Commit(); err != nil {
		return Task{}, err
	}
	return s.taskByID(ctx, s.db, id)
}

// AddTaskComment legt einen signierten Kommentar an.
func (s *Store) AddTaskComment(ctx context.Context, actor User, taskID int64, body string) (Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return Comment{}, invalid("Kommentar darf nicht leer sein")
	}
	if len([]rune(body)) > 2_000 {
		return Comment{}, invalid("Kommentar darf höchstens 2000 Zeichen haben")
	}
	if _, err := s.taskByID(ctx, s.db, taskID); err != nil {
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
        VALUES('task', ?, ?, ?, ?, ?, ?)`, taskID, actor.ID, body, actor.Name, now, now)
	if err != nil {
		return Comment{}, err
	}
	commentID, err := result.LastInsertId()
	if err != nil {
		return Comment{}, err
	}
	if err = s.insertAudit(ctx, tx, actor.ID, "comment.create", "task", taskID,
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
