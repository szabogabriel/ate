package storage

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPruneDeletedDryRunAndApply(t *testing.T) {
	rootPath := t.TempDir()
	metadata := filepath.Join(rootPath, ".ate")
	if err := os.Mkdir(metadata, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	database, err := OpenDatabase(filepath.Join(metadata, "ate.db"), DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.InitializeSchema(context.Background()); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	for _, row := range []struct {
		path, lifecycle string
		deletedAt       interface{}
	}{
		{"active.txt", "active", nil},
		{"ignored.txt", "ignored", nil},
		{"deleted.txt", "deleted", now},
	} {
		if _, err := database.SQL().ExecContext(ctx, `
			INSERT INTO objects(root_relative_path,name,object_type,indexed_at,lifecycle_state,deleted_at)
			VALUES (?,?, 'file', ?, ?, ?)
		`, row.path, row.path, now, row.lifecycle, row.deletedAt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.SQL().ExecContext(ctx, `INSERT INTO tags(category,value,created_at) VALUES (NULL,'unused',?)`, now); err != nil {
		t.Fatal(err)
	}
	var deletedID, tagID int64
	if err := database.SQL().QueryRow(`SELECT id FROM objects WHERE root_relative_path='deleted.txt'`).Scan(&deletedID); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT id FROM tags WHERE value='unused'`).Scan(&tagID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `INSERT INTO assignments(object_id,tag_id,assigned_at) VALUES (?,?,?)`, deletedID, tagID, now); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	dry, err := PruneDeletedHistory(ctx, root, true)
	if err != nil {
		t.Fatal(err)
	}
	if dry.ObjectsDeleted != 1 || dry.AssignmentsRemoved != 1 {
		t.Fatalf("unexpected dry-run result: %#v", dry)
	}

	result, err := PruneDeletedHistory(ctx, root, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.ObjectsDeleted != 1 || result.AssignmentsRemoved != 1 {
		t.Fatalf("unexpected prune result: %#v", result)
	}

	database, err = OpenDatabase(filepath.Join(metadata, "ate.db"), DatabaseReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var active, ignored, deleted, assignments, tags int
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects WHERE lifecycle_state='active'`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects WHERE lifecycle_state='ignored'`).Scan(&ignored); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects WHERE lifecycle_state='deleted'`).Scan(&deleted); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM assignments`).Scan(&assignments); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM tags`).Scan(&tags); err != nil {
		t.Fatal(err)
	}
	if active != 1 || ignored != 1 || deleted != 0 || assignments != 0 || tags != 1 {
		t.Fatalf("active=%d ignored=%d deleted=%d assignments=%d tags=%d", active, ignored, deleted, assignments, tags)
	}
}

func TestPruneSQLTransactionWithoutUserFiles(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO objects(root_relative_path,name,object_type,indexed_at,lifecycle_state,deleted_at)
		VALUES ('deleted.txt','deleted.txt','file',?,'deleted',?)
	`, now, now); err != nil {
		t.Fatal(err)
	}
	var deletedID int64
	if err := database.SQL().QueryRow(`SELECT id FROM objects WHERE root_relative_path='deleted.txt'`).Scan(&deletedID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `INSERT INTO tags(category,value,created_at) VALUES (NULL,'unused',?)`, now); err != nil {
		t.Fatal(err)
	}
	var tagID int64
	if err := database.SQL().QueryRow(`SELECT id FROM tags WHERE value='unused'`).Scan(&tagID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `INSERT INTO assignments(object_id,tag_id,assigned_at) VALUES (?,?,?)`, deletedID, tagID, now); err != nil {
		t.Fatal(err)
	}

	if err := database.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		if _, err := conn.ExecContext(ctx, `DELETE FROM assignments WHERE object_id=?`, deletedID); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `DELETE FROM objects WHERE id=? AND lifecycle_state='deleted'`, deletedID); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var objects, assignments, tags int
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects`).Scan(&objects); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM assignments`).Scan(&assignments); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM tags`).Scan(&tags); err != nil {
		t.Fatal(err)
	}
	if objects != 0 || assignments != 0 || tags != 1 {
		t.Fatalf("objects=%d assignments=%d tags=%d", objects, assignments, tags)
	}
}
