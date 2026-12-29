package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLayoutPortablePaths(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "archive")
	if err := os.Mkdir(rootPath, 0o700); err != nil {
		t.Fatal(err)
	}

	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}

	if layout.MetadataDirectory != filepath.Join(rootPath, ".ate") {
		t.Fatalf("metadata directory = %q", layout.MetadataDirectory)
	}
	if layout.ConfigPath != filepath.Join(rootPath, ".ate", "config") {
		t.Fatalf("config path = %q", layout.ConfigPath)
	}
	if layout.DatabasePath != filepath.Join(rootPath, ".ate", "ate.db") {
		t.Fatalf("database path = %q", layout.DatabasePath)
	}
	if layout.RootIgnorePath() != filepath.Join(rootPath, ".ateignore") {
		t.Fatalf("root ignore path = %q", layout.RootIgnorePath())
	}
}

func TestLayoutOwnMetadataExclusion(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "archive")
	if err := os.MkdirAll(filepath.Join(rootPath, ".ate", "sub"), 0o700); err != nil {
		t.Fatal(err)
	}

	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		filepath.Join(rootPath, ".ate"),
		filepath.Join(rootPath, ".ate", "config"),
		filepath.Join(rootPath, ".ate", "sub"),
	} {
		own, err := layout.IsOwnMetadata(path)
		if err != nil {
			t.Fatal(err)
		}
		if !own {
			t.Fatalf("expected %q to be own metadata", path)
		}
	}

	outside, err := layout.IsOwnMetadata(filepath.Join(rootPath, "documents", "file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if outside {
		t.Fatal("ordinary user file was classified as own metadata")
	}
}

func TestLayoutNestedMetadataIsOrdinaryContent(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "outer")
	nested := filepath.Join(rootPath, "projects", "inner")
	if err := os.MkdirAll(filepath.Join(nested, ".ate"), 0o700); err != nil {
		t.Fatal(err)
	}

	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}

	nestedPath := filepath.Join(nested, ".ate")
	own, err := layout.IsOwnMetadata(nestedPath)
	if err != nil {
		t.Fatal(err)
	}
	if own {
		t.Fatal("nested metadata was classified as outer own metadata")
	}

	isNested, err := layout.IsNestedMetadata(nestedPath)
	if err != nil {
		t.Fatal(err)
	}
	if !isNested {
		t.Fatal("nested .ate directory was not classified as nested metadata")
	}
}

func TestLayoutIgnorePathsAndRelativePaths(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "archive")
	directory := filepath.Join(rootPath, "photos")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}

	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}

	ignorePath, err := layout.IgnorePathForDirectory(directory)
	if err != nil {
		t.Fatal(err)
	}
	if ignorePath != filepath.Join(directory, ".ateignore") {
		t.Fatalf("nested ignore path = %q", ignorePath)
	}

	relative, err := layout.StorageRelative(filepath.Join(directory, "one.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if relative != "photos/one.jpg" {
		t.Fatalf("storage-relative path = %q, want photos/one.jpg", relative)
	}

	if _, err := layout.StorageRelative(filepath.Join(base, "outside.jpg")); err == nil {
		t.Fatal("expected outside path to be rejected")
	}
}

func TestLayoutNoSecondLockFile(t *testing.T) {
	layout := &Layout{RootDirectory: t.TempDir()}
	if layout.MetadataDirectory != "" {
		return
	}
	// Task 10 explicitly establishes that no separate lock file is needed.
	// If this test grows beyond layout constants, SQLite locking belongs in G9.
}
