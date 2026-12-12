-- Mitarbeiterarten: Azubi, Geselle und Büro.
-- Büro-Mitarbeiter tragen die Rolle "vorgesetzter".

ALTER TABLE users ADD COLUMN employee_type TEXT NOT NULL DEFAULT ''
    CHECK (employee_type IN ('', 'azubi', 'geselle', 'buero'));

UPDATE users SET employee_type = CASE
    WHEN role IN ('admin', 'vorgesetzter') THEN 'buero'
    ELSE 'geselle'
END
WHERE employee_type = '';
