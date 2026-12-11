package database

import (
	"context"
	"database/sql"
	"encoding/json"
)

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// insertAudit schreibt eine Änderung atomar in derselben Transaktion.
// Passwörter und Hashes dürfen niemals im Detail landen.
func (s *Store) insertAudit(ctx context.Context, q execer, actorID int64, action, entityType string, entityID int64, detail any) error {
	data := []byte("{}")
	if detail != nil {
		encoded, err := json.Marshal(detail)
		if err != nil {
			return err
		}
		data = encoded
	}
	_, err := q.ExecContext(ctx, `INSERT INTO audit_log(actor_user_id, action, entity_type, entity_id, detail, created_at)
        VALUES(?, ?, ?, ?, ?, ?)`, actorID, action, entityType, entityID, string(data), s.timestamp())
	return err
}
