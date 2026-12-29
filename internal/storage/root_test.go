package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewRootRejectsFileAndSymlinkRoot(t *testing.T) {
	base := t.TempDir()
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewRoot(file); err == nil {
		t.Fatal("expected file root to be rejected")
	}

	target := filepath.Join(base, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks unavailable")
	}
	if _, err := NewRoot(link); err == nil {
		t.Fatal("expected symlink root to be rejected")
	}
}

func TestResolveTargetRejectsLexicalEscapes(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "root")
	if err := os.Mkdir(rootPath, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := root.ResolveTarget(rootPath, "../outside"); err == nil {
		t.Fatal("expected parent traversal to be rejected")
	}

	sibling := filepath.Join(base, "root-sibling", "file")
	if _, err := root.ResolveTarget(rootPath, sibling); err == nil {
		t.Fatal("expected sibling-prefix path to be rejected")
	}
}

func TestResolveTargetAcceptsRelativeAbsoluteAndMissingPaths(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "root")
	if err := os.MkdirAll(filepath.Join(rootPath, "photos"), 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	relative, err := root.ResolveTarget(rootPath, "photos")
	if err != nil {
		t.Fatal(err)
	}
	if relative.StorageRelative != "photos" {
		t.Fatalf("relative path = %q, want photos", relative.StorageRelative)
	}

	absolute, err := root.ResolveTarget(rootPath, filepath.Join(rootPath, "photos", "new.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if absolute.StorageRelative != "photos/new.jpg" {
		t.Fatalf("absolute storage path = %q, want photos/new.jpg", absolute.StorageRelative)
	}
}

func TestResolveTargetSymlinks(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "root")
	inside := filepath.Join(rootPath, "inside")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}

	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	internalLink := filepath.Join(rootPath, "internal-link")
	if err := os.Symlink(inside, internalLink); err != nil {
		t.Skip("symlinks unavailable")
	}
	resolved, err := root.ResolveTarget(rootPath, "internal-link/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.StorageRelative != "inside/file.txt" {
		t.Fatalf("internal symlink path = %q, want inside/file.txt", resolved.StorageRelative)
	}

	externalLink := filepath.Join(rootPath, "external-link")
	if err := os.Symlink(outside, externalLink); err != nil {
		t.Fatal(err)
	}
	if _, err := root.ResolveTarget(rootPath, "external-link/file.txt"); err == nil {
		t.Fatal("expected intermediate external symlink to be rejected")
	}

	if _, err := root.ResolveTarget(rootPath, "external-link"); err != nil {
		t.Fatalf("expected final symlink itself to be accepted: %v", err)
	}
}

func TestWorkingRelative(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "root")
	if err := os.MkdirAll(filepath.Join(rootPath, "photos"), 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	workingDir := filepath.Join(rootPath, "photos")
	rel, err := root.WorkingRelative(workingDir, filepath.Join(rootPath, "photos", "one.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if rel != "one.jpg" {
		t.Fatalf("working-relative path = %q, want one.jpg", rel)
	}
}
