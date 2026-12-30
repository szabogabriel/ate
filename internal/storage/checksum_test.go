package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestHashFileEmptyAndLarge(t *testing.T) {
	root := t.TempDir()
	empty := filepath.Join(root, "empty")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	emptyResult := HashFile(context.Background(), empty)
	if emptyResult.State != ChecksumValid || len(emptyResult.SHA256) != 64 {
		t.Fatalf("unexpected empty hash: %#v", emptyResult)
	}
	if emptyResult.SHA256 != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatalf("wrong empty SHA-256: %s", emptyResult.SHA256)
	}

	large := filepath.Join(root, "large.bin")
	file, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(2*1024*1024, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	largeResult := HashFile(context.Background(), large)
	if largeResult.State != ChecksumValid || largeResult.Size != 2*1024*1024+1 {
		t.Fatalf("unexpected large hash: %#v", largeResult)
	}
}

func TestHashFileRejectsSymlinkAndDirectory(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "directory")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if result := HashFile(context.Background(), directory); result.State != ChecksumFailed {
		t.Fatalf("directory hash result = %#v", result)
	}

	link := filepath.Join(root, "link")
	if err := os.Symlink("directory", link); err != nil {
		t.Skip("symlinks unavailable")
	}
	if result := HashFile(context.Background(), link); result.State != ChecksumFailed {
		t.Fatalf("symlink hash result = %#v", result)
	}
}

func TestChecksumReuseVerifyAndDisabledPolicy(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "file.txt")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	observation := ObservedObject{Absolute: path, StorageRelative: "file.txt", Type: "file", Size: 7}
	initial := HashFile(context.Background(), path)
	if initial.State != ChecksumValid {
		t.Fatal(initial.Error)
	}
	observation.ModTime = initial.ModTime
	observation.FilesystemHint = initial.FilesystemHint
	record := &ChecksumRecord{
		SHA256: initial.SHA256, Size: initial.Size, ModTime: initial.ModTime,
		FilesystemHint: initial.FilesystemHint,
	}

	reused := ChecksumForObservation(context.Background(), observation, record, true, false)
	if reused.State != ChecksumValid || reused.SHA256 != initial.SHA256 {
		t.Fatalf("checksum was not reused: %#v", reused)
	}
	verified := ChecksumForObservation(context.Background(), observation, record, true, true)
	if verified.State != ChecksumValid || verified.SHA256 != initial.SHA256 {
		t.Fatalf("verify did not hash: %#v", verified)
	}
	disabled := ChecksumForObservation(context.Background(), observation, record, false, true)
	if disabled.State != ChecksumAbsent {
		t.Fatalf("disabled checksum state = %#v", disabled)
	}
}

func TestChecksumMissingCacheIsRecalculated(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "file.txt")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	observation := HashFile(context.Background(), path)
	observedObject := ObservedObject{Absolute: path, StorageRelative: "file.txt", Type: "file", Size: observation.Size, ModTime: observation.ModTime, FilesystemHint: observation.FilesystemHint}
	emptyRecord := &ChecksumRecord{Size: observation.Size, ModTime: observation.ModTime, FilesystemHint: observation.FilesystemHint}

	result := ChecksumForObservation(context.Background(), observedObject, emptyRecord, true, false)
	if result.State != ChecksumValid || result.SHA256 == "" {
		t.Fatalf("missing checksum was not recalculated: %#v", result)
	}
}

func TestHashFileCancellationAndMissingPath(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root := t.TempDir()
	path := filepath.Join(root, "file")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if result := HashFile(ctx, path); result.State != ChecksumFailed {
		t.Fatalf("cancelled hash result = %#v", result)
	}
	if result := HashFile(context.Background(), filepath.Join(root, "missing")); result.State != ChecksumFailed {
		t.Fatalf("missing hash result = %#v", result)
	}
}

func TestModifiedFileProducesNewChecksum(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "file")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := HashFile(context.Background(), path)
	if before.State != ChecksumValid {
		t.Fatal(before.Error)
	}
	if err := os.WriteFile(path, []byte("after modification"), 0o600); err != nil {
		t.Fatal(err)
	}
	after := HashFile(context.Background(), path)
	if after.State != ChecksumValid {
		t.Fatal(after.Error)
	}
	if after.SHA256 == before.SHA256 {
		t.Fatal("modified file retained the previous checksum")
	}
}
