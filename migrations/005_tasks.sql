-- Aufgabenboard mit Fälligkeit, Zuweisung, Abnahme und Prioritäten.

CREATE TABLE tasks (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    title               TEXT NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    status              TEXT NOT NULL DEFAULT 'offen'
        CHECK (status IN ('offen', 'in_arbeit', 'zur_kontrolle', 'erledigt')),
    assignee_id         INTEGER NOT NULL REFERENCES users(id),
    creator_id          INTEGER NOT NULL REFERENCES users(id),
    signature_name      TEXT NOT NULL,
    signed_at           TEXT NOT NULL,
    due_date            TEXT NOT NULL,
    employee_priority   INTEGER,
    supervisor_priority INTEGER,
    accepted_by_id      INTEGER REFERENCES users(id),
    accepted_by_name    TEXT NOT NULL DEFAULT '',
    accepted_at         TEXT NOT NULL DEFAULT '',
    version             INTEGER NOT NULL DEFAULT 1,
    created_at          TEXT NOT NULL,
    updated_at          TEXT NOT NULL
);

CREATE INDEX tasks_status ON tasks(status);
CREATE INDEX tasks_assignee ON tasks(assignee_id);
CREATE INDEX tasks_due ON tasks(due_date);
CREATE INDEX tasks_updated ON tasks(updated_at);
