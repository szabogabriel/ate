package storage

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type DatabaseMode string

const (
	DatabaseReadWrite DatabaseMode = "read-write"
	DatabaseReadOnly  DatabaseMode = "read-only"
)

// Database owns a database/sql connection pool for one SQLite database.
type Database struct {
	Path string
	Mode DatabaseMode
	db   *sql.DB
}

// OpenDatabase validates the database path and opens a real SQLite database.
// It does not create schema or perform any application migration.
func OpenDatabase(path string, mode DatabaseMode) (*Database, error) {
	if path == "" {
		return nil, fmt.Errorf("database path is empty")
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}
	absolute = filepath.Clean(absolute)

	info, err := os.Lstat(absolute)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("database path may not be a symbolic link: %s", absolute)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("database path is not a regular file: %s", absolute)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("inspect database path %s: %w", absolute, err)
	}

	parent := filepath.Dir(absolute)
	parentInfo, err := os.Lstat(parent)
	if err != nil {
		return nil, fmt.Errorf("inspect database parent %s: %w", parent, err)
	}
	if parentInfo.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("database parent may not be a symbolic link: %s", parent)
	}
	if !parentInfo.IsDir() {
		return nil, fmt.Errorf("database parent is not a directory: %s", parent)
	}

	dsn, err := sqliteDSN(absolute, mode)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database %s: %w", absolute, err)
	}

	if mode == DatabaseReadWrite {
		db.SetMaxOpenConns(8)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect to SQLite database %s: %w", absolute, err)
	}

	if mode == DatabaseReadWrite {
		var journalMode string
		if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=DELETE").Scan(&journalMode); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("set SQLite DELETE journal mode %s: %w", absolute, err)
		}
		if !strings.EqualFold(journalMode, "delete") {
			_ = db.Close()
			return nil, fmt.Errorf("SQLite journal mode is %q, expected delete", journalMode)
		}
	}

	return &Database{Path: absolute, Mode: mode, db: db}, nil
}

func sqliteDSN(path string, mode DatabaseMode) (string, error) {
	uri := &url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	dsn := uri.String()

	switch mode {
	case DatabaseReadWrite:
		dsn += "?mode=rwc&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	case DatabaseReadOnly:
		dsn += "?mode=ro&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	default:
		return "", fmt.Errorf("unsupported database mode: %q", mode)
	}
	return dsn, nil
}

// Close closes this database handle.
func (d *Database) Close() error {
	if d == nil || d.db == nil {
		return nil
	}
	if err := d.db.Close(); err != nil {
		return fmt.Errorf("close SQLite database %s: %w", d.Path, err)
	}
	return nil
}

// SQL exposes database/sql for package-level operations and later schema work.
// Callers must keep transaction boundaries within this package-level API.
func (d *Database) SQL() *sql.DB {
	if d == nil {
		return nil
	}
	return d.db
}
