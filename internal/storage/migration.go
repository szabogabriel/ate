package storage

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type Migration struct {
	Version     int
	Description string
	Statements  []string
}

func PlanMigrations(from, to int, migrations []Migration) ([]Migration, error) {
	if from < 1 || to < 1 {
		return nil, fmt.Errorf("migration versions must be positive")
	}
	if to < from {
		return nil, fmt.Errorf("downgrades are not supported")
	}
	if to == from {
		return []Migration{}, nil
	}

	byVersion := make(map[int]Migration, len(migrations))
	for _, migration := range migrations {
		if migration.Version <= from {
			continue
		}
		if _, exists := byVersion[migration.Version]; exists {
			return nil, fmt.Errorf("duplicate migration version %d", migration.Version)
		}
		byVersion[migration.Version] = migration
	}

	planned := make([]Migration, 0, to-from)
	for version := from + 1; version <= to; version++ {
		migration, ok := byVersion[version]
		if !ok {
			return nil, fmt.Errorf("missing migration for format version %d", version)
		}
		planned = append(planned, migration)
	}
	return planned, nil
}

func (d *Database) ApplyMigration(ctx context.Context, migration Migration) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not open")
	}
	if d.Mode != DatabaseReadWrite {
		return fmt.Errorf("cannot apply migration to a read-only database")
	}
	if migration.Version < 1 {
		return fmt.Errorf("migration version must be positive")
	}

	var applied int
	if err := d.SQL().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM schema_history
		WHERE version = ? AND outcome = 'applied'
	`, migration.Version).Scan(&applied); err != nil {
		return fmt.Errorf("inspect migration history: %w", err)
	}
	if applied > 0 {
		return fmt.Errorf("migration version %d is already applied", migration.Version)
	}

	if err := injectFault(FaultMigrationBeforeApply); err != nil {
		d.recordFailedMigration(context.Background(), migration, err)
		return err
	}
	tx, err := d.BeginWriteTransaction(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	for _, statement := range migration.Statements {
		if _, err := tx.Conn().ExecContext(ctx, statement); err != nil {
			_ = tx.Rollback(context.Background())
			d.recordFailedMigration(context.Background(), migration, err)
			return fmt.Errorf("apply migration %d: %w", migration.Version, err)
		}
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.Conn().ExecContext(ctx, `
		INSERT INTO schema_history(version, applied_at, outcome, detail)
		VALUES (?, ?, 'applied', ?)
	`, migration.Version, now, migration.Description); err != nil {
		_ = tx.Rollback(context.Background())
		d.recordFailedMigration(context.Background(), migration, err)
		return fmt.Errorf("record migration %d: %w", migration.Version, err)
	}
	if err := tx.Commit(ctx); err != nil {
		d.recordFailedMigration(context.Background(), migration, err)
		return err
	}
	return nil
}

func (d *Database) recordFailedMigration(ctx context.Context, migration Migration, migrationErr error) {
	_ = d.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		_, err := conn.ExecContext(ctx, `
			INSERT INTO schema_history(version, applied_at, outcome, detail)
			VALUES (?, ?, 'failed', ?)
		`, migration.Version, time.Now().UTC().Format(time.RFC3339Nano), migrationErr.Error())
		return err
	})
}

func (d *Database) backup(ctx context.Context) (string, error) {
	if d == nil || d.db == nil {
		return "", fmt.Errorf("database is not open")
	}

	file, err := os.CreateTemp("", "backup-*.sql")
	if err != nil {
		return "", fmt.Errorf("create backup file: %w", err)
	}
	defer file.Close()

	if err := d.dumpSchema(file); err != nil {
		return "", fmt.Errorf("dump schema: %w", err)
	}
	if err := d.dumpData(file); err != nil {
		return "", fmt.Errorf("dump data: %w", err)
	}

	return file.Name(), nil
}

func (d *Database) restore(ctx context.Context, backupFile string) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not open")
	}

	file, err := os.Open(backupFile)
	if err != nil {
		return fmt.Errorf("open backup file: %w", err)
	}
	defer file.Close()

	if err := d.loadSchema(file); err != nil {
		return fmt.Errorf("load schema: %w", err)
	}
	if err := d.loadData(file); err != nil {
		return fmt.Errorf("load data: %w", err)
	}

	return nil
}

func (d *Database) dumpSchema(w io.Writer) error {
	// Implement schema dumping logic
	return nil
}

func (d *Database) dumpData(w io.Writer) error {
	// Implement data dumping logic
	return nil
}

func (d *Database) loadSchema(r io.Reader) error {
	// Implement schema loading logic
	return nil
}

func (d *Database) loadData(r io.Reader) error {
	// Implement data loading logic
	return nil
}

func BackupMigrationFiles(layout *Layout, version int) (string, error) {
	if layout == nil {
		return "", fmt.Errorf("storage layout is nil")
	}
	backupDir := filepath.Join(layout.MetadataDirectory, "backups", fmt.Sprintf("%d", version))
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return "", fmt.Errorf("create migration backup directory: %w", err)
	}
	for _, source := range []string{layout.ConfigPath, layout.DatabasePath} {
		if err := copyMigrationFile(source, filepath.Join(backupDir, filepath.Base(source))); err != nil {
			return "", err
		}
	}
	return backupDir, nil
}

func copyMigrationFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open migration source %s: %w", source, err)
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return fmt.Errorf("inspect migration source %s: %w", source, err)
	}
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("create migration backup %s: %w", destination, err)
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return fmt.Errorf("copy migration backup %s: %w", destination, copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close migration backup %s: %w", destination, closeErr)
	}
	return nil
}
