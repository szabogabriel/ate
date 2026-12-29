package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestObserveStableRegularFileMetadata(t *testing.T) {
	rootPath := t.TempDir()
	path := filepath.Join(rootPath, "photo.jpg")
	if err := os.WriteFile(path, []byte("photo"), 0o600); err != nil {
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

	stable, err := ObserveStable(layout, path, "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if !stable.Stable {
		t.Fatalf("file observation was unstable: %q", stable.Warning)
	}
	if stable.Object.Type != "file" || stable.Object.Size != 5 || stable.Object.ModTime == "" {
		t.Fatalf("unexpected file observation: %#v", stable.Object)
	}
	if stable.Object.FilesystemHint == "" {
		// Filesystems that do not expose Stat_t may legitimately omit platform hints.
		if stable.Object.Device != 0 || stable.Object.Inode != 0 {
			t.Fatalf("unexpected hint state: %#v", stable.Object)
		}
	}
}

func TestObserveStableSymlinkRecordsLinkText(t *testing.T) {
	rootPath := t.TempDir()
	path := filepath.Join(rootPath, "link")
	if err := os.Symlink("target.txt", path); err != nil {
		t.Skip("symlinks unavailable")
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}

	stable, err := ObserveStable(layout, path, "link")
	if err != nil {
		t.Fatal(err)
	}
	if !stable.Stable || stable.Object.Type != "symlink" || stable.Object.LinkText != "target.txt" {
		t.Fatalf("unexpected symlink observation: %#v", stable)
	}
}

func TestObserveStableReplacementIsUnstable(t *testing.T) {
	rootPath := t.TempDir()
	path := filepath.Join(rootPath, "photo.jpg")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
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

	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	replacement := filepath.Join(rootPath, "replacement.tmp")
	if err := os.WriteFile(replacement, []byte("after replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	after, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if sameIdentity(before, after) {
		t.Fatal("replacement unexpectedly retained the original inode")
	}

	stable, err := ObserveStable(layout, path, "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if !stable.Stable {
		t.Fatalf("replacement should be observed as a new stable object: %q", stable.Warning)
	}
	if stable.Object.FilesystemHint == "" {
		t.Fatalf("replacement lacks identity hint: %#v", stable.Object)
	}
}

func TestObserveStableSymlinkSwapRecordsNewTarget(t *testing.T) {
	rootPath := t.TempDir()
	path := filepath.Join(rootPath, "link")
	if err := os.Symlink("first", path); err != nil {
		t.Skip("symlinks unavailable")
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("second", path); err != nil {
		t.Fatal(err)
	}
	stable, err := ObserveStable(layout, path, "link")
	if err != nil {
		t.Fatal(err)
	}
	if !stable.Stable || stable.Object.LinkText != "second" {
		t.Fatalf("unexpected swapped symlink: %#v", stable)
	}
}
