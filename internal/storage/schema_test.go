package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func openInitializedDatabase(t *testing.T) *Database {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ate.db")
	database, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := database.InitializeSchema(ctx); err != nil {
		database.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestInitializeInitialSchema(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()

	var tableCount int
	if err := database.SQL().QueryRowContext(ctx, `
		SELECT count(*) FROM sqlite_master
		WHERE type = 'table' AND name IN ('schema_history', 'objects', 'tags', 'assignments')
	`).Scan(&tableCount); err != nil {
		t.Fatal(err)
	}
	if tableCount != 4 {
		t.Fatalf("table count = %d, want 4", tableCount)
	}

	history, err := database.SchemaHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 {
		t.Fatalf("schema history length = %d, want 1", len(history))
	}
	if history[0].Version != InitialSchemaVersion || history[0].Outcome != "applied" {
		t.Fatalf("unexpected schema history: %#v", history[0])
	}
}

func TestInitializeSchemaIsIdempotent(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()
	if err := database.InitializeSchema(ctx); err != nil {
		t.Fatal(err)
	}

	history, err := database.SchemaHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 {
		t.Fatalf("idempotent initialization added history: %#v", history)
	}
}

func TestSchemaObjectConstraints(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()

	insert := `
		INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
		VALUES (?, ?, 'file', ?, 'active')
	`
	if _, err := database.SQL().ExecContext(ctx, insert, "photos/one.jpg", "one.jpg", time.Now().UTC().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, insert, "photos/one.jpg", "one.jpg", time.Now().UTC().Format(time.RFC3339)); err == nil {
		t.Fatal("second active object at same path was accepted")
	}

	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state, deleted_at)
		VALUES ('photos/one.jpg', 'one.jpg', 'file', ?, 'deleted', ?)
	`, time.Now().UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaTagAndAssignmentConstraints(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)

	objectResult, err := database.SQL().ExecContext(ctx, `
		INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
		VALUES ('notes.txt', 'notes.txt', 'file', ?, 'active')
	`, now)
	if err != nil {
		t.Fatal(err)
	}
	objectID, err := objectResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	tagResult, err := database.SQL().ExecContext(ctx, `
		INSERT INTO tags(category, value, created_at) VALUES ('location', 'Italy', ?)
	`, now)
	if err != nil {
		t.Fatal(err)
	}
	tagID, err := tagResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO tags(category, value, created_at) VALUES ('location', 'Italy', ?)
	`, now); err == nil {
		t.Fatal("duplicate tagged identity was accepted")
	}

	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO assignments(object_id, tag_id, assigned_at) VALUES (?, ?, ?)
	`, objectID, tagID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO assignments(object_id, tag_id, assigned_at) VALUES (?, ?, ?)
	`, objectID, tagID, now); err == nil {
		t.Fatal("duplicate assignment was accepted")
	}

	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO assignments(object_id, tag_id, assigned_at) VALUES (?, ?, ?)
	`, 999999, 999999, now); err == nil {
		t.Fatal("assignment with invalid foreign keys was accepted")
	}
}

func TestSchemaUncategorizedTagIdentity(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)

	for i := 0; i < 2; i++ {
		_, err := database.SQL().ExecContext(ctx, `
			INSERT INTO tags(category, value, created_at) VALUES (NULL, 'holiday', ?)
		`, now)
		if i == 0 && err != nil {
			t.Fatal(err)
		}
		if i == 1 && err == nil {
			t.Fatal("duplicate uncategorized tag was accepted")
		}
	}
}

func TestSchemaRejectsReadOnlyInitialization(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ate.db")
	writeDB, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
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
	if err := readDB.InitializeSchema(context.Background()); err == nil {
		t.Fatal("read-only database accepted schema initialization")
	}
}
