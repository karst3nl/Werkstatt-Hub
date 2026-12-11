// Package migrations bündelt die versionierten SQL-Dateien in das Binary.
package migrations

import "embed"

// Files enthält alle Migrationen im Format NNN_name.sql.
//
//go:embed *.sql
var Files embed.FS
