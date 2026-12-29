package tag

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/szabogabriel/ate/internal/storage"
)

func initializeTagTestStorage(t *testing.T) (*storage.Root, *storage.Layout, string) {
	t.Helper()
	rootPath := t.TempDir()
	root, err := storage.NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := storage.NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(layout.MetadataDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	config := fmt.Sprintf(`[storage]
    uuid = 550e8400-e29b-41d4-a716-446655440000
    name = Test
    createdAt = 2026-12-29T00:00:00Z
    createdWith = 0.0.1
    updatedWith = 0.0.1
    formatVersion = 1
    initializedPath = %s
    lastKnownPath = %s

[indexing]
    checksum.enabled = true
`, rootPath, rootPath)
	if err := os.WriteFile(layout.ConfigPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.InitializeSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	return root, layout, rootPath
}

func TestAssignCreatesTagsAndAssignments(t *testing.T) {
	root, _, rootPath := initializeTagTestStorage(t)
	path := filepath.Join(rootPath, "photo.jpg")
	if err := os.WriteFile(path, []byte("photo"), 0o600); err != nil {
		t.Fatal(err)
	}
	reconciliation, err := storage.RunReconciliation(context.Background(), root, rootPath, "", storage.ReconcileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if reconciliation.Plan == nil || !reconciliation.Plan.Complete {
		t.Fatal("test reconciliation incomplete")
	}

	tags, err := ParseList("holiday,location:Italy")
	if err != nil {
		t.Fatal(err)
	}
	result, err := Assign(context.Background(), root, rootPath, tags, []string{"photo.jpg"}, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.TagCount != 2 || result.Assignments != 2 || len(result.ObjectPaths) != 1 {
		t.Fatalf("unexpected assignment result: %#v", result)
	}

	second, err := Assign(context.Background(), root, rootPath, tags, []string{"photo.jpg"}, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if second.Assignments != 0 {
		t.Fatalf("duplicate assignment created: %#v", second)
	}
}

func TestAssignRejectsIgnoredAndUnindexedTargets(t *testing.T) {
	root, _, rootPath := initializeTagTestStorage(t)
	if err := os.WriteFile(filepath.Join(rootPath, ".ateignore"), []byte("*.tmp\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ignored := filepath.Join(rootPath, "drop.tmp")
	if err := os.WriteFile(ignored, []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}
	tags, err := ParseList("holiday")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Assign(context.Background(), root, rootPath, tags, []string{"drop.tmp"}, false, false); err == nil {
		t.Fatal("ignored target was accepted")
	}
	unindexed := filepath.Join(rootPath, "plain.txt")
	if err := os.WriteFile(unindexed, []byte("plain"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Assign(context.Background(), root, rootPath, tags, []string{"plain.txt"}, false, false); err == nil {
		t.Fatal("unindexed target was accepted")
	}
}

func TestAssignAutoloadIndexesTarget(t *testing.T) {
	root, _, rootPath := initializeTagTestStorage(t)
	if err := os.WriteFile(filepath.Join(rootPath, "new.txt"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	tags, err := ParseList("new")
	if err != nil {
		t.Fatal(err)
	}
	result, err := Assign(context.Background(), root, rootPath, tags, []string{"new.txt"}, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if result.Assignments != 1 {
		t.Fatalf("autoload assignment result: %#v", result)
	}
}

func TestAssignmentTimestampIsRFC3339(t *testing.T) {
	if _, err := time.Parse(time.RFC3339Nano, timeNowRFC3339()); err != nil {
		t.Fatalf("invalid timestamp: %v", err)
	}
}

func TestUnassignRemovesAssignmentsNotDefinitions(t *testing.T) {
	root, _, rootPath := initializeTagTestStorage(t)
	path := filepath.Join(rootPath, "photo.jpg")
	if err := os.WriteFile(path, []byte("photo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.RunReconciliation(context.Background(), root, rootPath, "", storage.ReconcileOptions{}); err != nil {
		t.Fatal(err)
	}
	tags, err := ParseList("holiday")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Assign(context.Background(), root, rootPath, tags, []string{"photo.jpg"}, false, false); err != nil {
		t.Fatal(err)
	}
	removed, err := Unassign(context.Background(), root, rootPath, tags, []string{"photo.jpg"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if removed.Assignments != 1 {
		t.Fatalf("unexpected untag result: %#v", removed)
	}

	layout, err := storage.NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var tagsRemaining, assignmentsRemaining int
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM tags WHERE value='holiday'`).Scan(&tagsRemaining); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM assignments`).Scan(&assignmentsRemaining); err != nil {
		t.Fatal(err)
	}
	if tagsRemaining != 1 || assignmentsRemaining != 3 {
		t.Fatalf("tag definitions/assignments: tags=%d assignments=%d", tagsRemaining, assignmentsRemaining)
	}
}

func TestUnassignRecursiveActiveDescendants(t *testing.T) {
	root, _, rootPath := initializeTagTestStorage(t)
	photos := filepath.Join(rootPath, "photos")
	if err := os.MkdirAll(filepath.Join(photos, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.jpg", filepath.Join("nested", "two.jpg")} {
		if err := os.WriteFile(filepath.Join(photos, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := storage.RunReconciliation(context.Background(), root, rootPath, "", storage.ReconcileOptions{}); err != nil {
		t.Fatal(err)
	}
	tags, err := ParseList("holiday")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Assign(context.Background(), root, rootPath, tags, []string{"photos"}, true, false); err != nil {
		t.Fatal(err)
	}
	removed, err := Unassign(context.Background(), root, rootPath, tags, []string{"photos"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if removed.Assignments != 4 {
		t.Fatalf("recursive untag removed %d assignments, want 4", removed.Assignments)
	}
}

func TestScopedAutoloadPathsAreMinimal(t *testing.T) {
	_, layout, _ := initializeTagTestStorage(t)
	paths := scopedAutoloadPaths(layout, []string{"photos/nested/file.txt", "photos/nested", "photos/other.txt"})
	if len(paths) != 2 {
		t.Fatalf("autoload scopes=%v, want 2", paths)
	}
}
