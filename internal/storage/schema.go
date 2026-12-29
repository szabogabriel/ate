package storage

import (
	"context"
	"fmt"
	"time"
)

const InitialSchemaVersion = 1

const initialSchemaSQL = `
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS schema_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    version INTEGER NOT NULL,
    applied_at TEXT NOT NULL,
    outcome TEXT NOT NULL,
    detail TEXT,
    CHECK (outcome IN ('applied', 'failed'))
);

CREATE TABLE IF NOT EXISTS objects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    root_relative_path TEXT NOT NULL,
    name TEXT NOT NULL,
    object_type TEXT NOT NULL,
    size INTEGER,
    mtime TEXT,
    ctime TEXT,
    checksum_sha256 TEXT,
    filesystem_hint TEXT,
    indexed_at TEXT NOT NULL,
    lifecycle_state TEXT NOT NULL,
    deleted_at TEXT,
    CHECK (object_type IN ('file', 'directory', 'symlink')),
    CHECK (lifecycle_state IN ('active', 'ignored', 'deleted')),
    CHECK (checksum_sha256 IS NULL OR length(checksum_sha256) = 64),
    CHECK ((lifecycle_state = 'deleted') = (deleted_at IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_objects_one_active_per_path
    ON objects(root_relative_path)
    WHERE lifecycle_state = 'active';
CREATE INDEX IF NOT EXISTS idx_objects_lifecycle
    ON objects(lifecycle_state);
CREATE INDEX IF NOT EXISTS idx_objects_path
    ON objects(root_relative_path);

CREATE TABLE IF NOT EXISTS tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category TEXT,
    value TEXT NOT NULL,
    created_at TEXT NOT NULL,
    CHECK (category IS NULL OR category <> ''),
    CHECK (value <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_identity
    ON tags(COALESCE(category, ''), value);
CREATE INDEX IF NOT EXISTS idx_tags_category
    ON tags(category);

CREATE TABLE IF NOT EXISTS assignments (
    object_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    assigned_at TEXT NOT NULL,
    PRIMARY KEY (object_id, tag_id),
    FOREIGN KEY (object_id) REFERENCES objects(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_assignments_tag
    ON assignments(tag_id);
`

// InitializeSchema creates the provisional first ATE schema. It is not a
// migration engine and does not alter an existing schema version.
func (d *Database) InitializeSchema(ctx context.Context) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not open")
	}
	if d.Mode != DatabaseReadWrite {
		return fmt.Errorf("cannot initialize a read-only database")
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin schema initialization: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		return fmt.Errorf("enable SQLite foreign keys: %w", err)
	}
	if _, err := tx.ExecContext(ctx, initialSchemaSQL); err != nil {
		return fmt.Errorf("create initial schema: %w", err)
	}

	var existing int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM schema_history WHERE version = ?", InitialSchemaVersion).Scan(&existing); err != nil {
		return fmt.Errorf("inspect schema history: %w", err)
	}
	if existing == 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO schema_history(version, applied_at, outcome, detail)
			VALUES (?, ?, 'applied', 'initial schema')
		`, InitialSchemaVersion, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			return fmt.Errorf("record initial schema migration: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit initial schema: %w", err)
	}
	return nil
}

// SchemaHistoryEntry describes one applied or failed schema migration.
type SchemaHistoryEntry struct {
	ID        int64
	Version   int
	AppliedAt string
	Outcome   string
	Detail    string
}

func (d *Database) SchemaHistory(ctx context.Context) ([]SchemaHistoryEntry, error) {
	if d == nil || d.db == nil {
		return nil, fmt.Errorf("database is not open")
	}
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, version, applied_at, outcome, COALESCE(detail, '')
		FROM schema_history
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("read schema history: %w", err)
	}
	defer rows.Close()

	entries := []SchemaHistoryEntry{}
	for rows.Next() {
		var entry SchemaHistoryEntry
		if err := rows.Scan(&entry.ID, &entry.Version, &entry.AppliedAt, &entry.Outcome, &entry.Detail); err != nil {
			return nil, fmt.Errorf("scan schema history: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schema history: %w", err)
	}
	return entries, nil
}
