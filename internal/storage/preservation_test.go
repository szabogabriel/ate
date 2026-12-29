package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type preservationSnapshot struct {
	ContentHash string
	Mode        os.FileMode
	Size        int64
	ModTime     time.Time
	LinkText    string
	Inode       uint64
	Device      uint64
}

func snapshotPreservedObject(t *testing.T, path string) preservationSnapshot {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := preservationSnapshot{Mode: info.Mode(), Size: info.Size(), ModTime: info.ModTime()}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		snapshot.Inode = stat.Ino
		snapshot.Device = stat.Dev
	}
	if info.Mode()&os.ModeSymlink != 0 {
		link, err := os.Readlink(path)
		if err != nil {
			t.Fatal(err)
		}
		snapshot.LinkText = link
		return snapshot
	}
	if info.Mode().IsRegular() {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(data)
		snapshot.ContentHash = hex.EncodeToString(hash[:])
	}
	return snapshot
}

func assertPreservedObject(t *testing.T, path string, before preservationSnapshot) {
	t.Helper()
	after := snapshotPreservedObject(t, path)
	if after.ContentHash != before.ContentHash || after.Mode != before.Mode || after.Size != before.Size || after.ModTime != before.ModTime || after.LinkText != before.LinkText {
		t.Fatalf("user object changed: before=%#v after=%#v", before, after)
	}
	if after.Inode != before.Inode || after.Device != before.Device {
		t.Fatalf("hard-link identity changed: before=%#v after=%#v", before, after)
	}
}

func TestPreservationAcrossLoadStatusAndPrune(t *testing.T) {
	rootPath := t.TempDir()
	regular := filepath.Join(rootPath, "regular.txt")
	directory := filepath.Join(rootPath, "directory")
	linkTarget := filepath.Join(rootPath, "target.txt")
	link := filepath.Join(rootPath, "link.txt")
	if err := os.WriteFile(regular, []byte("preserve-content"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(linkTarget, []byte("target-content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(directory, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("target.txt", link); err != nil {
		t.Skip("symlinks unavailable")
	}

	beforeRegular := snapshotPreservedObject(t, regular)
	beforeDirectory := snapshotPreservedObject(t, directory)
	beforeTarget := snapshotPreservedObject(t, linkTarget)
	beforeLink := snapshotPreservedObject(t, link)

	hardLink := filepath.Join(rootPath, "hard-link.txt")
	if err := os.Link(regular, hardLink); err != nil {
		t.Fatal(err)
	}
	beforeHardLink := snapshotPreservedObject(t, hardLink)

	sparse := filepath.Join(rootPath, "sparse.bin")
	sparseFile, err := os.Create(sparse)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sparseFile.Seek(1024*1024, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := sparseFile.Write([]byte("tail")); err != nil {
		t.Fatal(err)
	}
	if err := sparseFile.Close(); err != nil {
		t.Fatal(err)
	}
	beforeSparse := snapshotPreservedObject(t, sparse)

	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(layout.MetadataDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	config := "[storage]\nuuid = 550e8400-e29b-41d4-a716-446655440000\nname = Preservation\ncreatedAt = 2026-12-29T00:00:00Z\ncreatedWith = 0.0.1\nupdatedWith = 0.0.1\nformatVersion = 1\ninitializedPath = " + rootPath + "\nlastKnownPath = " + rootPath + "\n\n[indexing]\nchecksum.enabled = true\n"
	if err := os.WriteFile(layout.ConfigPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	database, err := OpenDatabase(layout.DatabasePath, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.InitializeSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := RunReconciliation(context.Background(), root, rootPath, "", ReconcileOptions{DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := RunReconciliation(context.Background(), root, rootPath, "", ReconcileOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := PruneDeletedHistory(context.Background(), root, true); err != nil {
		t.Fatal(err)
	}

	assertPreservedObject(t, regular, beforeRegular)
	assertPreservedObject(t, directory, beforeDirectory)
	assertPreservedObject(t, linkTarget, beforeTarget)
	assertPreservedObject(t, link, beforeLink)
	assertPreservedObject(t, hardLink, beforeHardLink)
	assertPreservedObject(t, sparse, beforeSparse)
}
