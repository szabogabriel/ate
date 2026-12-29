package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPlanMigrationsSequential(t *testing.T) {
	migrations := []Migration{
		{Version: 2, Description: "add synthetic marker", Statements: []string{"SELECT 1"}},
		{Version: 3, Description: "add second synthetic marker", Statements: []string{"SELECT 1"}},
	}
	planned, err := PlanMigrations(1, 3, migrations)
	if err != nil {
		t.Fatal(err)
	}
	if len(planned) != 2 || planned[0].Version != 2 || planned[1].Version != 3 {
		t.Fatalf("unexpected plan: %#v", planned)
	}
	if _, err := PlanMigrations(1, 4, migrations); err == nil {
		t.Fatal("missing migration was accepted")
	}
	if _, err := PlanMigrations(3, 2, migrations); err == nil {
		t.Fatal("downgrade was accepted")
	}
}

func TestApplySyntheticMigrationPreservesAssignments(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
		VALUES ('photo.jpg', 'photo.jpg', 'file', ?, 'active')
	`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO tags(category, value, created_at) VALUES (NULL, 'holiday', ?)
	`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO assignments(object_id, tag_id, assigned_at)
		SELECT o.id, t.id, ? FROM objects o, tags t
		WHERE o.root_relative_path = 'photo.jpg' AND t.value = 'holiday'
	`, now); err != nil {
		t.Fatal(err)
	}

	migration := Migration{
		Version:     2,
		Description: "synthetic migration marker",
		Statements:  []string{"CREATE TABLE IF NOT EXISTS migration_marker (id INTEGER PRIMARY KEY)"},
	}
	if err := database.ApplyMigration(ctx, migration); err != nil {
		t.Fatal(err)
	}

	var assignments, marker int
	if err := database.SQL().QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments`).Scan(&assignments); err != nil {
		t.Fatal(err)
	}
	if err := database.SQL().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='migration_marker'
	`).Scan(&marker); err != nil {
		t.Fatal(err)
	}
	if assignments != 1 || marker != 1 {
		t.Fatalf("assignments=%d marker=%d", assignments, marker)
	}

	history, err := database.SchemaHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[1].Version != 2 || history[1].Outcome != "applied" {
		t.Fatalf("unexpected migration history: %#v", history)
	}
}

func TestApplyMigrationFailureIsRecorded(t *testing.T) {
	database := openInitializedDatabase(t)
	migration := Migration{
		Version:     2,
		Description: "invalid synthetic migration",
		Statements:  []string{"CREATE TABLE broken("},
	}
	if err := database.ApplyMigration(context.Background(), migration); err == nil {
		t.Fatal("invalid migration unexpectedly succeeded")
	}
	history, err := database.SchemaHistory(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[1].Outcome != "failed" {
		t.Fatalf("unexpected failed history: %#v", history)
	}
}

func TestMigrationBackupFiles(t *testing.T) {
	root := t.TempDir()
	layout := &Layout{
		MetadataDirectory: filepath.Join(root, ".ate"),
		ConfigPath:        filepath.Join(root, ".ate", "config"),
		DatabasePath:      filepath.Join(root, ".ate", "ate.db"),
	}
	if err := os.MkdirAll(layout.MetadataDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.ConfigPath, []byte("config"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.DatabasePath, []byte("database"), 0o600); err != nil {
		t.Fatal(err)
	}
	backup, err := BackupMigrationFiles(layout, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config", "ate.db"} {
		if _, err := os.Stat(filepath.Join(backup, name)); err != nil {
			t.Fatalf("missing backup %s: %v", name, err)
		}
	}
}
