// Package database öffnet die lokale SQLite-Datei, setzt die Betriebs-PRAGMAs
// und wendet die versionierten Migrationen aus dem Root-Ordner migrations/ an.
package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/karst3nl/werkstatt-hub/migrations"
)

// CurrentSchema ist die Schemaversion, die dieses Binary erwartet.
const CurrentSchema = 1

const openConnections = 4

type migration struct {
	version  int
	name     string
	body     string
	checksum string
}

// Open öffnet eine Datenbank, deren Schema bereits aktuell ist. Ein älteres
// Schema wird nicht stillschweigend verändert.
func Open(path string) (*sql.DB, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	version, err := SchemaVersion(context.Background(), db)
	if err != nil {
		db.Close()
		return nil, err
	}
	if version != CurrentSchema {
		db.Close()
		return nil, fmt.Errorf("Schemaversion %d gefunden, %d erwartet; OpenWithMigration verwenden", version, CurrentSchema)
	}
	return db, nil
}

// OpenWithMigration öffnet die Datenbank und wendet fehlende Migrationen an.
// Vor einem Upgrade einer bestehenden Datei wird eine Sicherung angelegt.
func OpenWithMigration(path string) (*sql.DB, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*sql.DB, error) {
		db.Close()
		return nil, err
	}
	ctx := context.Background()
	version, fresh, err := schemaState(ctx, db)
	if err != nil {
		return fail(err)
	}
	if version > CurrentSchema {
		return fail(fmt.Errorf("Datenbank hat Schemaversion %d, dieses Programm unterstützt höchstens %d", version, CurrentSchema))
	}
	if version < CurrentSchema {
		if !fresh {
			if err = createBackup(ctx, db, path); err != nil {
				return fail(err)
			}
		}
		if err = migrate(ctx, db, version); err != nil {
			return fail(err)
		}
	} else if version == CurrentSchema {
		// Auch ohne anstehende Migration muss die aufgezeichnete Historie
		// unverändert sein. Eine bearbeitete Migration würde sonst erst beim
		// nächsten Upgrade auffallen.
		files, loadErr := loadMigrations()
		if loadErr != nil {
			return fail(loadErr)
		}
		if err = verifyApplied(ctx, db, files, version); err != nil {
			return fail(err)
		}
	}
	db.SetMaxOpenConns(openConnections)
	db.SetMaxIdleConns(openConnections)
	_, _ = db.ExecContext(ctx, "PRAGMA optimize")
	return db, nil
}

// SchemaVersion liest die höchste angewendete Migration. Eine Datenbank ohne
// schema_migrations-Tabelle gilt als Version 0.
func SchemaVersion(ctx context.Context, db *sql.DB) (int, error) {
	var exists int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'").Scan(&exists); err != nil {
		return 0, err
	}
	if exists == 0 {
		return 0, nil
	}
	var version int
	if err := db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version); err != nil {
		return 0, err
	}
	return version, nil
}

func open(path string) (*sql.DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("Datenbankpfad darf nicht leer sein")
	}
	var dsn string
	if path == ":memory:" {
		dsn = ":memory:?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	} else {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		if err = os.MkdirAll(filepath.Dir(absolute), 0700); err != nil {
			return nil, fmt.Errorf("Datenbankverzeichnis: %w", err)
		}
		file, err := os.OpenFile(absolute, os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			return nil, fmt.Errorf("Datenbankdatei: %w", err)
		}
		if err = file.Close(); err != nil {
			return nil, err
		}
		u := url.URL{Scheme: "file", Path: absolute}
		dsn = u.String() + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_txlock=immediate"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// Während der Migration bleiben alle PRAGMAs auf derselben Verbindung.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err = db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("Datenbank öffnen: %w", err)
	}
	return db, nil
}

func schemaState(ctx context.Context, db *sql.DB) (version int, fresh bool, err error) {
	var exists int
	if err = db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'").Scan(&exists); err != nil {
		return 0, false, err
	}
	if exists == 0 {
		var others int
		if err = db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'").Scan(&others); err != nil {
			return 0, false, err
		}
		return 0, others == 0, nil
	}
	version, err = SchemaVersion(ctx, db)
	return version, false, err
}

func createBackup(ctx context.Context, db *sql.DB, path string) error {
	if path == ":memory:" {
		return nil
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	var integrity string
	if err = db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil {
		return err
	}
	if integrity != "ok" {
		return errors.New("Integritätsprüfung fehlgeschlagen; keine Migration ohne gültige Sicherung")
	}
	backup := absolute + ".backup-" + time.Now().UTC().Format("20060102T150405.000000000Z")
	if _, err = db.ExecContext(ctx, "VACUUM INTO ?", backup); err != nil {
		return fmt.Errorf("Sicherung vor Migration fehlgeschlagen: %w", err)
	}
	if err = os.Chmod(backup, 0600); err != nil {
		return err
	}
	return nil
}

func migrate(ctx context.Context, db *sql.DB, version int) error {
	files, err := loadMigrations()
	if err != nil {
		return err
	}
	if version < 0 || version > len(files) {
		return fmt.Errorf("Schemaversion %d passt nicht zu %d verfügbaren Migrationen", version, len(files))
	}

	// Ein Tabellenumbau kann später Fremdschlüssel kurz abschalten. Die
	// Prüfung am Ende stellt sicher, dass keine Verletzung übrig bleibt.
	if _, err = db.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
		return err
	}
	defer func() {
		_, _ = db.ExecContext(context.Background(), "PRAGMA foreign_keys=ON")
	}()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
        version INTEGER PRIMARY KEY,
        name TEXT NOT NULL,
        checksum TEXT NOT NULL,
        applied_at TEXT NOT NULL
    )`); err != nil {
		return err
	}
	if err = verifyApplied(ctx, tx, files, version); err != nil {
		return err
	}

	for _, current := range files[version:] {
		if _, err = tx.ExecContext(ctx, current.body); err != nil {
			return fmt.Errorf("%s: %w", current.name, err)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations(version, name, checksum, applied_at) VALUES(?, ?, ?, ?)", current.version, current.name, current.checksum, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}

	foreignKeys, err := tx.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	violation := foreignKeys.Next()
	queryErr := foreignKeys.Err()
	foreignKeys.Close()
	if queryErr != nil {
		return queryErr
	}
	if violation {
		return errors.New("Migration verletzt Fremdschlüssel; Änderungen zurückgerollt")
	}
	return tx.Commit()
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func verifyApplied(ctx context.Context, q queryer, files []migration, version int) error {
	rows, err := q.QueryContext(ctx, "SELECT version, name, checksum FROM schema_migrations ORDER BY version")
	if err != nil {
		return err
	}
	defer rows.Close()
	last := 0
	for rows.Next() {
		var current int
		var name, checksum string
		if err = rows.Scan(&current, &name, &checksum); err != nil {
			return err
		}
		if current != last+1 {
			return fmt.Errorf("Migrationshistorie hat eine Lücke bei %d", last+1)
		}
		if current > len(files) {
			return fmt.Errorf("Datenbank enthält unbekannte Migration %d; neuere Programmversion verwenden", current)
		}
		known := files[current-1]
		if known.name != name || known.checksum != checksum {
			return fmt.Errorf("Migration %d stimmt nicht mit der Datenbank überein (%s)", current, name)
		}
		last = current
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if last != version {
		return fmt.Errorf("Migrationshistorie endet bei %d, erwartet %d", last, version)
	}
	return nil
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrations.Files, ".")
	if err != nil {
		return nil, err
	}
	result := make([]migration, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		name := entry.Name()
		prefix, _, ok := strings.Cut(name, "_")
		if !ok {
			return nil, fmt.Errorf("Migrationsdatei ohne Versionspräfix: %s", name)
		}
		version, err := strconv.Atoi(prefix)
		if err != nil || version < 1 {
			return nil, fmt.Errorf("ungültige Migrationsversion in %s", name)
		}
		body, err := migrations.Files.ReadFile(name)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(body)
		result = append(result, migration{
			version:  version,
			name:     name,
			body:     string(body),
			checksum: hex.EncodeToString(sum[:]),
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].version < result[j].version })
	for index, current := range result {
		if current.version != index+1 {
			return nil, fmt.Errorf("Migrationen müssen lückenlos bei 1 beginnen; gefunden: %s", current.name)
		}
	}
	if len(result) != CurrentSchema {
		return nil, fmt.Errorf("CurrentSchema ist %d, es gibt aber %d Migrationsdateien", CurrentSchema, len(result))
	}
	return result, nil
}
