package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenDatabaseReadWriteAndClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ate.db")
	database, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if database.Path != path {
		t.Fatalf("database path = %q, want %q", database.Path, path)
	}
	if database.Mode != DatabaseReadWrite {
		t.Fatalf("database mode = %q", database.Mode)
	}

	if _, err := database.SQL().Exec("CREATE TABLE test (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	if info, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if !info.Mode().IsRegular() {
		t.Fatal("SQLite database is not a regular file")
	}
}

func TestOpenDatabaseReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ate.db")
	writeDB, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeDB.SQL().Exec("CREATE TABLE test (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if err := writeDB.Close(); err != nil {
		t.Fatal(err)
	}

	readDB, err := OpenDatabase(path, DatabaseReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer readDB.Close()

	var count int
	if err := readDB.SQL().QueryRow("SELECT count(*) FROM test").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("row count = %d, want 0", count)
	}
	if _, err := readDB.SQL().Exec("CREATE TABLE forbidden (id INTEGER)"); err == nil {
		t.Fatal("read-only database accepted a write")
	}
}

func TestOpenDatabaseMissingReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	if _, err := OpenDatabase(path, DatabaseReadOnly); err == nil {
		t.Fatal("read-only open unexpectedly created or opened a missing database")
	}
}

func TestOpenDatabaseRejectsSymlinkAndDirectory(t *testing.T) {
	base := t.TempDir()
	directoryPath := filepath.Join(base, "directory")
	if err := os.Mkdir(directoryPath, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenDatabase(directoryPath, DatabaseReadWrite); err == nil {
		t.Fatal("directory accepted as database path")
	}

	target := filepath.Join(base, "target.db")
	writeDB, err := OpenDatabase(target, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDB.Close(); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(base, "ate.db")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks unavailable")
	}
	if _, err := OpenDatabase(link, DatabaseReadWrite); err == nil {
		t.Fatal("symlink database path was accepted")
	}
}

func TestOpenDatabaseRejectsMissingParent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "ate.db")
	if _, err := OpenDatabase(path, DatabaseReadWrite); err == nil {
		t.Fatal("missing parent was accepted")
	}
}

func TestOpenDatabaseRejectsUnsupportedMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ate.db")
	if _, err := OpenDatabase(path, DatabaseMode("invalid")); err == nil {
		t.Fatal("unsupported database mode was accepted")
	}
}
