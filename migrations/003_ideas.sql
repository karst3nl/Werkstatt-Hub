-- Gemeinsame Beitragsbasis und Ideenboard.

-- Sitzungen können zur Admin-Anmeldung oder zur optionalen Namenssitzung gehören.
ALTER TABLE sessions ADD COLUMN kind TEXT NOT NULL DEFAULT 'admin'
    CHECK (kind IN ('admin', 'name'));

CREATE TABLE ideas (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    title               TEXT NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    category            TEXT NOT NULL,
    status              TEXT NOT NULL DEFAULT 'neu'
        CHECK (status IN ('neu', 'in_pruefung', 'geplant', 'umgesetzt', 'abgelehnt')),
    author_id           INTEGER NOT NULL REFERENCES users(id),
    signature_name      TEXT NOT NULL,
    signed_at           TEXT NOT NULL,
    employee_priority   INTEGER,
    supervisor_priority INTEGER,
    version             INTEGER NOT NULL DEFAULT 1,
    created_at          TEXT NOT NULL,
    updated_at          TEXT NOT NULL
);

CREATE INDEX ideas_status ON ideas(status);
CREATE INDEX ideas_category ON ideas(category COLLATE NOCASE);
CREATE INDEX ideas_author ON ideas(author_id);
CREATE INDEX ideas_employee_priority ON ideas(employee_priority);
CREATE INDEX ideas_supervisor_priority ON ideas(supervisor_priority);
CREATE INDEX ideas_updated ON ideas(updated_at);

CREATE TABLE comments (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    entity_type    TEXT NOT NULL,
    entity_id      INTEGER NOT NULL,
    author_id      INTEGER NOT NULL REFERENCES users(id),
    body           TEXT NOT NULL,
    signature_name TEXT NOT NULL,
    signed_at      TEXT NOT NULL,
    created_at     TEXT NOT NULL
);

CREATE INDEX comments_entity ON comments(entity_type, entity_id, id);
CREATE INDEX comments_author ON comments(author_id);
