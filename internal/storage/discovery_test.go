package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func createValidCandidate(t *testing.T, root string) string {
	t.Helper()
	candidate := filepath.Join(root, ".ate")
	if err := os.Mkdir(candidate, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(candidate, "config"), []byte("[storage]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(candidate, "ate.db"), []byte("sqlite-placeholder"), 0o600); err != nil {
		t.Fatal(err)
	}
	return candidate
}

func TestDiscoverStorageNearestRoot(t *testing.T) {
	base := t.TempDir()
	outer := filepath.Join(base, "outer")
	nested := filepath.Join(outer, "nested")
	working := filepath.Join(nested, "photos")
	if err := os.MkdirAll(working, 0o700); err != nil {
		t.Fatal(err)
	}

	createValidCandidate(t, outer)
	createValidCandidate(t, nested)

	discovery, err := DiscoverStorage(working)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Root.Absolute() != nested {
		t.Fatalf("root = %q, want nearest root %q", discovery.Root.Absolute(), nested)
	}
	if discovery.Candidate.Kind != CandidateValid {
		t.Fatalf("candidate kind = %q, want %q", discovery.Candidate.Kind, CandidateValid)
	}
	if discovery.Candidate.Path != filepath.Join(nested, ".ate") {
		t.Fatalf("candidate path = %q", discovery.Candidate.Path)
	}
}

func TestDiscoverStorageFallsBackToOuterWithoutNestedCandidate(t *testing.T) {
	base := t.TempDir()
	outer := filepath.Join(base, "outer")
	working := filepath.Join(outer, "photos")
	if err := os.MkdirAll(working, 0o700); err != nil {
		t.Fatal(err)
	}
	outerCandidate := createValidCandidate(t, outer)

	discovery, err := DiscoverStorage(working)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Root.Absolute() != outer {
		t.Fatalf("root = %q, want %q", discovery.Root.Absolute(), outer)
	}
	if discovery.Candidate.Path != outerCandidate {
		t.Fatalf("candidate = %q, want %q", discovery.Candidate.Path, outerCandidate)
	}
}

func TestDiscoverStorageStopsAtInvalidNearerCandidate(t *testing.T) {
	base := t.TempDir()
	outer := filepath.Join(base, "outer")
	working := filepath.Join(outer, "nested", "photos")
	if err := os.MkdirAll(working, 0o700); err != nil {
		t.Fatal(err)
	}
	createValidCandidate(t, outer)

	invalidCandidate := filepath.Join(outer, "nested", ".ate")
	if err := os.MkdirAll(filepath.Join(outer, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invalidCandidate, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}

	discovery, err := DiscoverStorage(working)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Root.Absolute() != filepath.Join(outer, "nested") {
		t.Fatalf("root = %q, want invalid candidate root", discovery.Root.Absolute())
	}
	if discovery.Candidate.Kind != CandidateInvalid {
		t.Fatalf("candidate kind = %q, want invalid", discovery.Candidate.Kind)
	}
	if discovery.Candidate.Path != invalidCandidate {
		t.Fatalf("candidate = %q, want %q", discovery.Candidate.Path, invalidCandidate)
	}
}

func TestDiscoverStorageReportsPartialCandidate(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	working := filepath.Join(root, "photos")
	if err := os.MkdirAll(working, 0o700); err != nil {
		t.Fatal(err)
	}

	candidate := filepath.Join(root, ".ate")
	if err := os.Mkdir(candidate, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(candidate, "config"), []byte("[storage]\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	discovery, err := DiscoverStorage(working)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Candidate.Kind != CandidatePartial {
		t.Fatalf("candidate kind = %q, want partial", discovery.Candidate.Kind)
	}
	if discovery.Candidate.Reason != "missing ate.db" {
		t.Fatalf("candidate reason = %q", discovery.Candidate.Reason)
	}
}

func TestDiscoverStorageNoWriteSideEffects(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}

	before, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DiscoverStorage(root); !errors.Is(err, ErrStorageNotFound) {
		t.Fatalf("error = %v, want ErrStorageNotFound", err)
	}
	after, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != len(after) {
		t.Fatalf("discovery changed directory contents: before=%d after=%d", len(before), len(after))
	}
}

func TestDiscoverStorageRejectsSymlinkCandidate(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".ate")); err != nil {
		t.Skip("symlinks unavailable")
	}

	discovery, err := DiscoverStorage(root)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Candidate.Kind != CandidateInvalid {
		t.Fatalf("candidate kind = %q, want invalid", discovery.Candidate.Kind)
	}
}
