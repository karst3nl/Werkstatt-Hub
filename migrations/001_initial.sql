-- Gemeinsame Basis für alle Werkstatt-Hub-Module.
-- Benutzer und Audit-Log werden von Ideen, Aufgaben, Werkzeug, Material und
-- Wartung gemeinsam verwendet.

CREATE TABLE users (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    role       TEXT NOT NULL CHECK (role IN ('mitarbeiter', 'vorgesetzter', 'admin')),
    active     INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    deleted    INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)),
    created_at TEXT NOT NULL
);

CREATE UNIQUE INDEX users_name_current ON users(name) WHERE deleted = 0;
CREATE INDEX users_role_active ON users(role, active);

CREATE TABLE audit_log (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    actor_user_id INTEGER REFERENCES users(id),
    action        TEXT NOT NULL,
    entity_type   TEXT NOT NULL,
    entity_id     INTEGER,
    detail        TEXT NOT NULL DEFAULT '{}',
    created_at    TEXT NOT NULL
);

CREATE INDEX audit_log_entity ON audit_log(entity_type, entity_id, id);
CREATE INDEX audit_log_created ON audit_log(created_at);
