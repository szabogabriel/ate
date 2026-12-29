package search

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/szabogabriel/ate/internal/storage"
	appTag "github.com/szabogabriel/ate/internal/tag"
)

func initializeSearchTest(t *testing.T) (*storage.Root, string) {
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
	config := "[storage]\nuuid = 550e8400-e29b-41d4-a716-446655440000\nname = Search\ncreatedAt = 2026-12-29T00:00:00Z\ncreatedWith = 0.0.1\nupdatedWith = 0.0.1\nformatVersion = 1\ninitializedPath = " + rootPath + "\nlastKnownPath = " + rootPath + "\n\n[indexing]\nchecksum.enabled = true\n"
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
	return root, rootPath
}

func TestExecuteTruthTableAndOrExclude(t *testing.T) {
	root, rootPath := initializeSearchTest(t)
	for _, name := range []string{"one.txt", "two.txt", "three.pdf"} {
		if err := os.WriteFile(filepath.Join(rootPath, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := storage.RunReconciliation(context.Background(), root, rootPath, "", storage.ReconcileOptions{}); err != nil {
		t.Fatal(err)
	}

	layout, err := storage.NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	now := "2026-12-29T00:00:00Z"
	var holidayID, businessID, italyID int64
	result, err := database.SQL().Exec(`INSERT INTO tags(category,value,created_at) VALUES (NULL,'holiday',?)`, now)
	if err != nil {
		t.Fatal(err)
	}
	holidayID, _ = result.LastInsertId()
	result, err = database.SQL().Exec(`INSERT INTO tags(category,value,created_at) VALUES (NULL,'business',?)`, now)
	if err != nil {
		t.Fatal(err)
	}
	businessID, _ = result.LastInsertId()
	result, err = database.SQL().Exec(`INSERT INTO tags(category,value,created_at) VALUES ('location','Italy',?)`, now)
	if err != nil {
		t.Fatal(err)
	}
	italyID, _ = result.LastInsertId()

	for _, tc := range []struct {
		path string
		tags []int64
	}{
		{"one.txt", []int64{holidayID, italyID}},
		{"two.txt", []int64{holidayID, businessID}},
		{"three.pdf", []int64{businessID}},
	} {
		var objectID int64
		if err := database.SQL().QueryRow(`SELECT id FROM objects WHERE root_relative_path=?`, tc.path).Scan(&objectID); err != nil {
			t.Fatal(err)
		}
		for _, tagID := range tc.tags {
			if _, err := database.SQL().Exec(`INSERT INTO assignments(object_id,tag_id,assigned_at) VALUES (?,?,?)`, objectID, tagID, now); err != nil {
				t.Fatal(err)
			}
		}
	}

	positive, _ := appTagList("holiday")
	andHoliday, _ := appTagList("holiday,location:Italy")
	anyHoliday, _ := appTagList("holiday,business")
	excluded, _ := appTagList("business")

	if results, err := Execute(context.Background(), root, rootPath, Query{PositiveTags: andHoliday}); err != nil {
		t.Fatal(err)
	} else if len(results) != 1 || results[0].RootRelative != "one.txt" {
		t.Fatalf("AND results=%#v", results)
	}
	if results, err := Execute(context.Background(), root, rootPath, Query{PositiveTags: positive}); err != nil {
		t.Fatal(err)
	} else if len(results) != 2 {
		t.Fatalf("positive results=%#v", results)
	}
	if results, err := Execute(context.Background(), root, rootPath, Query{PositiveTags: anyHoliday, AnyMatch: true}); err != nil {
		t.Fatal(err)
	} else if len(results) != 3 {
		t.Fatalf("OR results=%#v", results)
	}
	if results, err := Execute(context.Background(), root, rootPath, Query{PositiveTags: positive, ExcludedTags: excluded}); err != nil {
		t.Fatal(err)
	} else if len(results) != 1 || results[0].RootRelative != "one.txt" {
		t.Fatalf("exclusion results=%#v", results)
	}
}

func TestExecuteDeletedIgnoredAndPathReuse(t *testing.T) {
	root, rootPath := initializeSearchTest(t)
	layout, err := storage.NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	now := "2026-12-29T00:00:00Z"
	for _, row := range []struct {
		path      string
		lifecycle string
	}{
		{"reuse.txt", "deleted"},
		{"reuse.txt", "active"},
		{"ignored.tmp", "ignored"},
	} {
		deletedAt := interface{}(nil)
		if row.lifecycle == "deleted" {
			deletedAt = now
		}
		if _, err := database.SQL().Exec(`INSERT INTO objects(root_relative_path,name,object_type,indexed_at,lifecycle_state,deleted_at) VALUES (?,?, 'file', ?, ?, ?)`, row.path, filepath.Base(row.path), now, row.lifecycle, deletedAt); err != nil {
			t.Fatal(err)
		}
	}
	active, err := Execute(context.Background(), root, rootPath, Query{})
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0].RootRelative != "reuse.txt" || active[0].LifecycleState != "active" {
		t.Fatalf("active history results=%#v", active)
	}
	deleted, err := Execute(context.Background(), root, rootPath, Query{DeletedOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 1 || deleted[0].LifecycleState != "deleted" {
		t.Fatalf("deleted history results=%#v", deleted)
	}
	included, err := Execute(context.Background(), root, rootPath, Query{IncludeDeleted: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(included) != 2 {
		t.Fatalf("include-deleted results=%#v", included)
	}
}

func TestEscapeTextAndStableOrdering(t *testing.T) {
	if EscapeText("line\nname\tfile") != "line\\nname\\tfile" {
		t.Fatal("control characters were not escaped")
	}
	root, rootPath := initializeSearchTest(t)
	layout, err := storage.NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	now := "2026-12-29T00:00:00Z"
	for _, lifecycle := range []string{"active", "deleted"} {
		deletedAt := interface{}(nil)
		if lifecycle == "deleted" {
			deletedAt = now
		}
		if _, err := database.SQL().Exec(`INSERT INTO objects(root_relative_path,name,object_type,indexed_at,lifecycle_state,deleted_at) VALUES ('same.txt','same.txt','file',?,?,?)`, now, lifecycle, deletedAt); err != nil {
			t.Fatal(err)
		}
	}
	results, err := Execute(context.Background(), root, rootPath, Query{IncludeDeleted: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].ObjectID >= results[1].ObjectID {
		t.Fatalf("unstable path tie ordering: %#v", results)
	}
}

func appTagList(expression string) ([]appTag.Tag, error) {
	return appTag.ParseList(expression)
}

func TestExecuteUntaggedNameTypeAndScope(t *testing.T) {
	root, rootPath := initializeSearchTest(t)
	photos := filepath.Join(rootPath, "photos")
	if err := os.MkdirAll(photos, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(photos, "one.jpg"), []byte("jpg"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootPath, "other.jpg"), []byte("jpg"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.RunReconciliation(context.Background(), root, rootPath, "", storage.ReconcileOptions{}); err != nil {
		t.Fatal(err)
	}

	if results, err := Execute(context.Background(), root, rootPath, Query{Untagged: true, NamePattern: "*.jpg", ObjectType: "file", Scope: "photos"}); err != nil {
		t.Fatal(err)
	} else if len(results) != 0 {
		t.Fatalf("loaded files should not be untagged: %#v", results)
	}
}
