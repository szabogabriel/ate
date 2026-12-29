package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTraverseScopeFileDirectoryAndSymlink(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "root")
	if err := os.MkdirAll(filepath.Join(rootPath, "photos"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootPath, "photos", "one.jpg"), []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("one.jpg", filepath.Join(rootPath, "photos", "link.jpg")); err != nil {
		t.Skip("symlinks unavailable")
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	for _, scope := range []string{".", "photos", "photos/one.jpg", "photos/link.jpg"} {
		result, err := TraverseScope(root, rootPath, scope)
		if err != nil {
			t.Fatal(err)
		}
		if !result.Complete {
			t.Fatalf("scope %q incomplete: %#v", scope, result.Failures)
		}
		if len(result.Objects) == 0 {
			t.Fatalf("scope %q returned no observations", scope)
		}
	}
}

func TestTraverseScopeExcludesOwnMetadataAndIncludesNestedMetadata(t *testing.T) {
	rootPath := t.TempDir()
	if err := os.MkdirAll(filepath.Join(rootPath, ".ate"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootPath, ".ate", "ate.db"), []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rootPath, "nested", ".ate"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootPath, "nested", ".ate", "marker"), []byte("nested"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	result, err := TraverseScope(root, rootPath, ".")
	if err != nil {
		t.Fatal(err)
	}
	seenNested := false
	for _, object := range result.Objects {
		if object.StorageRelative == ".ate/ate.db" || object.StorageRelative == ".ate" {
			t.Fatalf("own metadata was observed: %#v", object)
		}
		if object.StorageRelative == "nested/.ate/marker" {
			seenNested = true
		}
	}
	if !seenNested {
		t.Fatalf("nested metadata was not ordinary outer content: %#v", result.Objects)
	}
}

func TestTraverseScopeDoesNotFollowExternalSymlinkDirectory(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(rootPath, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(rootPath, "external")); err != nil {
		t.Skip("symlinks unavailable")
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	result, err := TraverseScope(root, rootPath, "external")
	if err == nil {
		if len(result.Objects) != 1 || result.Objects[0].Type != "symlink" {
			t.Fatalf("final symlink should be observed itself: %#v", result.Objects)
		}
		return
	}
	if _, err := os.Stat(filepath.Join(rootPath, "external", "secret.txt")); err == nil {
		t.Fatal("test setup unexpectedly follows external symlink")
	}
}

func TestTraverseScopeMissingTargetIsConfirmedAbsence(t *testing.T) {
	rootPath := t.TempDir()
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	result, err := TraverseScope(root, rootPath, "missing.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Complete || len(result.Objects) != 0 {
		t.Fatalf("unexpected missing target result: %#v", result)
	}
}

func TestPopulateTechnicalMetadata(t *testing.T) {
	rootPath := t.TempDir()
	path := filepath.Join(rootPath, "holiday.JPG")
	if err := os.WriteFile(path, []byte("not actually jpeg data"), 0o600); err != nil {
		t.Fatal(err)
	}
	observed := ObservedObject{Absolute: path, StorageRelative: "holiday.JPG", Type: "file"}
	populateTechnicalMetadata(&observed)
	if observed.MIMEType != "image/jpeg" {
		t.Fatalf("MIME type=%q, want image/jpeg", observed.MIMEType)
	}
	if observed.Extension != "jpg" {
		t.Fatalf("extension=%q, want jpg", observed.Extension)
	}
	if observed.FileName != "holiday.JPG" {
		t.Fatalf("file name=%q, want holiday.JPG", observed.FileName)
	}
}
