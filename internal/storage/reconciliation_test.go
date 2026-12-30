package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildReconcilePlanLifecycleTransitions(t *testing.T) {
	stored := []StoredObject{
		{ID: 1, Path: "keep.txt", Name: "keep.txt", Type: "file", Lifecycle: "active"},
		{ID: 2, Path: "missing.txt", Name: "missing.txt", Type: "file", Lifecycle: "active"},
		{ID: 3, Path: "ignored.tmp", Name: "ignored.tmp", Type: "file", Lifecycle: "active"},
	}
	result := &TraversalResult{Complete: true, Objects: []ObservedObject{
		{StorageRelative: "keep.txt", Type: "file", Size: 10, ModTime: "new", FilesystemHint: "dev=1,ino=1"},
		{StorageRelative: "ignored.tmp", Type: "file", Ignored: true},
		{StorageRelative: "new.txt", Type: "file", FilesystemHint: "dev=1,ino=2"},
	}}
	plan := BuildReconcilePlan(result, stored, ".")

	actions := map[string]ReconcileAction{}
	for _, item := range plan.Items {
		actions[item.Path+":"+item.Reason] = item.Action
	}
	found := map[ReconcileAction]bool{}
	for _, item := range plan.Items {
		found[item.Action] = true
	}
	for _, action := range []ReconcileAction{ActionUpdate, ActionIgnore, ActionCreate, ActionDelete} {
		if !found[action] {
			t.Fatalf("missing action %s in %#v", action, plan.Items)
		}
	}
	if len(plan.Ambiguities) != 0 {
		t.Fatalf("unexpected ambiguities: %#v", plan.Ambiguities)
	}
}

func TestBuildReconcilePlanIncompleteExcludesDeletion(t *testing.T) {
	result := &TraversalResult{Complete: false, Objects: []ObservedObject{{StorageRelative: "one.txt", Type: "file"}}}
	stored := []StoredObject{{ID: 1, Path: "missing.txt", Name: "missing.txt", Type: "file", Lifecycle: "active"}}
	plan := BuildReconcilePlan(result, stored, ".")
	for _, item := range plan.Items {
		if item.Action == ActionDelete {
			t.Fatal("incomplete traversal produced deletion plan")
		}
	}
	if len(plan.Ambiguities) == 0 {
		t.Fatal("incomplete traversal did not report uncertainty")
	}
}

func TestBuildReconcilePlanUniqueHintMove(t *testing.T) {
	stored := []StoredObject{{ID: 7, Path: "old/name.txt", Name: "name.txt", Type: "file", Lifecycle: "active", FilesystemHint: "dev=1,ino=7"}}
	observed := ObservedObject{StorageRelative: "new/name.txt", Type: "file", FilesystemHint: "dev=1,ino=7"}
	plan := BuildReconcilePlan(&TraversalResult{Complete: true, Objects: []ObservedObject{observed}}, stored, ".")
	foundMove := false
	for _, item := range plan.Items {
		if item.Action == ActionMove && item.ObjectID == 7 && item.Path == "new/name.txt" {
			foundMove = true
		}
	}
	if !foundMove {
		t.Fatalf("unique hint did not plan move: %#v", plan.Items)
	}
}

func TestBuildReconcilePlanIdenticalContentAloneNoMove(t *testing.T) {
	stored := []StoredObject{{ID: 9, Path: "old.txt", Name: "old.txt", Type: "file", Lifecycle: "active", Checksum: "same"}}
	observed := ObservedObject{StorageRelative: "copy.txt", Type: "file"}
	plan := BuildReconcilePlan(&TraversalResult{Complete: true, Objects: []ObservedObject{observed}}, stored, ".")
	for _, item := range plan.Items {
		if item.Action == ActionMove && item.ObjectID == 9 {
			t.Fatal("identical content inherited identity")
		}
	}
}

func TestApplyReconcilePlanRollbackPreservesAssignments(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO objects(root_relative_path, name, object_type, size, indexed_at, lifecycle_state)
		VALUES ('photo.jpg', 'photo.jpg', 'file', 1, ?, 'active')
	`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `INSERT INTO tags(category, value, created_at) VALUES (NULL, 'holiday', ?)`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO assignments(object_id, tag_id, assigned_at)
		SELECT o.id, t.id, ? FROM objects o, tags t WHERE o.root_relative_path='photo.jpg' AND t.value='holiday'
	`, now); err != nil {
		t.Fatal(err)
	}

	plan := &ReconcilePlan{Complete: true, Items: []ReconcileItem{
		{Action: ActionUpdate, ObjectID: 1, Path: "photo.jpg", Observed: &ObservedObject{StorageRelative: "photo.jpg", Type: "file", Size: 2}},
	}}
	if err := ApplyReconcilePlan(ctx, database, plan); err != nil {
		t.Fatal(err)
	}
	var assignments int
	if err := database.SQL().QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments a JOIN tags t ON t.id=a.tag_id WHERE t.category IS NULL AND t.value='holiday'`).Scan(&assignments); err != nil {
		t.Fatal(err)
	}
	if assignments != 1 {
		t.Fatalf("holiday assignment count=%d, want 1", assignments)
	}
}

func TestApplyIncompletePlanPreservesConfirmedObservations(t *testing.T) {
	database := openInitializedDatabase(t)
	plan := &ReconcilePlan{Complete: false, Items: []ReconcileItem{
		{Action: ActionCreate, Path: "confirmed.txt", Observed: &ObservedObject{StorageRelative: "confirmed.txt", Type: "file", Size: 1}},
		{Action: ActionDelete, ObjectID: 999, Path: "uncertain.txt"},
	}}
	if err := ApplyReconcilePlan(context.Background(), database, plan); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects WHERE root_relative_path='confirmed.txt'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("confirmed object not applied: %d", count)
	}
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects WHERE id=999`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("uncertain deletion was applied: %d", count)
	}
}

func TestApplyCreateAddsTechnicalTags(t *testing.T) {
	database := openInitializedDatabase(t)
	plan := &ReconcilePlan{Complete: true, Items: []ReconcileItem{{
		Action:   ActionCreate,
		Path:     "photos/holiday.JPG",
		Observed: &ObservedObject{StorageRelative: "photos/holiday.JPG", Type: "file", MIMEType: "image/jpeg", Extension: "jpg", FileName: "holiday.JPG"},
	}}}
	if err := ApplyReconcilePlan(context.Background(), database, plan); err != nil {
		t.Fatal(err)
	}
	var objectID int64
	if err := database.SQL().QueryRow(`SELECT id FROM objects WHERE root_relative_path='photos/holiday.JPG'`).Scan(&objectID); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"mime-type:image/jpeg", "file.extension:jpg", "file.name:holiday.JPG"} {
		var count int
		if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM assignments a JOIN tags t ON t.id=a.tag_id WHERE a.object_id=? AND (COALESCE(t.category,'') || ':' || t.value)=?`, objectID, expected).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("missing technical tag %s", expected)
		}
	}
}

func TestBuildReconcilePlanRejectsOneToManyMove(t *testing.T) {
	stored := []StoredObject{{ID: 7, Path: "old.txt", Name: "old.txt", Type: "file", Lifecycle: "active", FilesystemHint: "dev=1,ino=7"}}
	observed := []ObservedObject{
		{StorageRelative: "new.txt", Type: "file", FilesystemHint: "dev=1,ino=7"},
		{StorageRelative: "another.txt", Type: "file", FilesystemHint: "dev=1,ino=7"},
	}
	plan := BuildReconcilePlan(&TraversalResult{Complete: true, Objects: observed}, stored, ".")
	moves := 0
	creates := 0
	deletes := 0
	for _, item := range plan.Items {
		switch item.Action {
		case ActionMove:
			moves++
		case ActionCreate:
			creates++
		case ActionDelete:
			deletes++
		}
	}
	if moves != 0 || creates != 2 || deletes != 0 || len(plan.Ambiguities) == 0 {
		t.Fatalf("unexpected one-to-many plan: moves=%d creates=%d deletes=%d ambiguities=%v items=%#v", moves, creates, deletes, plan.Ambiguities, plan.Items)
	}
}

func TestBuildReconcilePlanSamePathReplacementHasNoTagInheritance(t *testing.T) {
	stored := []StoredObject{{ID: 9, Path: "report.pdf", Name: "report.pdf", Type: "file", Lifecycle: "active", FilesystemHint: "dev=1,ino=9"}}
	observed := ObservedObject{StorageRelative: "report.pdf", Type: "file", FilesystemHint: "dev=1,ino=10"}
	plan := BuildReconcilePlan(&TraversalResult{Complete: true, Objects: []ObservedObject{observed}}, stored, ".")
	foundDelete, foundCreate := false, false
	for _, item := range plan.Items {
		if item.Action == ActionDelete && item.ObjectID == 9 {
			foundDelete = true
		}
		if item.Action == ActionCreate && item.Path == "report.pdf" {
			foundCreate = true
		}
		if item.Action == ActionUpdate && item.ObjectID == 9 {
			t.Fatal("replacement inherited existing identity")
		}
	}
	if !foundDelete || !foundCreate || len(plan.Ambiguities) == 0 {
		t.Fatalf("unexpected replacement plan: %#v ambiguities=%v", plan.Items, plan.Ambiguities)
	}
}

func TestApplyMoveRefreshesTechnicalTags(t *testing.T) {
	database := openInitializedDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := database.SQL().ExecContext(ctx, `INSERT INTO objects(root_relative_path,name,object_type,indexed_at,lifecycle_state,filesystem_hint) VALUES ('photo.jpg','photo.jpg','file',?,'active','dev=1,ino=1')`, now); err != nil {
		t.Fatal(err)
	}
	var objectID int64
	if err := database.SQL().QueryRow(`SELECT id FROM objects WHERE root_relative_path='photo.jpg'`).Scan(&objectID); err != nil {
		t.Fatal(err)
	}
	for _, tag := range []struct{ category, value string }{
		{"mime-type", "image/jpeg"}, {"file.extension", "jpg"}, {"file.name", "photo.jpg"}, {"", "holiday"},
	} {
		var tagID int64
		var err error
		if tag.category == "" {
			err = database.SQL().QueryRow(`SELECT id FROM tags WHERE category IS NULL AND value=?`, tag.value).Scan(&tagID)
			if err == sql.ErrNoRows {
				inserted, err := database.SQL().Exec(`INSERT INTO tags(category,value,created_at) VALUES (NULL,?,?)`, tag.value, now)
				if err != nil {
					t.Fatal(err)
				}
				tagID, _ = inserted.LastInsertId()
			} else if err != nil {
				t.Fatal(err)
			}
		} else {
			err = database.SQL().QueryRow(`SELECT id FROM tags WHERE category=? AND value=?`, tag.category, tag.value).Scan(&tagID)
			if err == sql.ErrNoRows {
				inserted, err := database.SQL().Exec(`INSERT INTO tags(category,value,created_at) VALUES (?,?,?)`, tag.category, tag.value, now)
				if err != nil {
					t.Fatal(err)
				}
				tagID, _ = inserted.LastInsertId()
			} else if err != nil {
				t.Fatal(err)
			}
		}
		if _, err := database.SQL().Exec(`INSERT INTO assignments(object_id,tag_id,assigned_at) VALUES (?,?,?)`, objectID, tagID, now); err != nil {
			t.Fatal(err)
		}
	}

	plan := &ReconcilePlan{Complete: true, Items: []ReconcileItem{{Action: ActionMove, ObjectID: objectID, Path: "holiday.png", Observed: &ObservedObject{StorageRelative: "holiday.png", Type: "file", MIMEType: "image/png", Extension: "png", FileName: "holiday.png", FilesystemHint: "dev=1,ino=1"}}}}
	if err := ApplyReconcilePlan(ctx, database, plan); err != nil {
		t.Fatal(err)
	}
	rows, err := database.SQL().Query(`SELECT COALESCE(t.category,'')||':'||t.value FROM assignments a JOIN tags t ON t.id=a.tag_id WHERE a.object_id=?`, objectID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatal(err)
		}
		values = append(values, value)
	}
	joined := strings.Join(values, "|")
	for _, obsolete := range []string{"mime-type:image/jpeg", "file.extension:jpg", "file.name:photo.jpg"} {
		if strings.Contains(joined, obsolete) {
			t.Fatalf("obsolete technical tag remains: %s", obsolete)
		}
	}
	for _, current := range []string{"mime-type:image/png", "file.extension:png", "file.name:holiday.png", ":holiday"} {
		if !strings.Contains(joined, current) {
			t.Fatalf("missing current tag %s in %s", current, joined)
		}
	}
}

func TestRunReconciliationReportsProgress(t *testing.T) {
	rootPath := t.TempDir()
	layout, err := NewLayout(func() *Root { root, _ := NewRoot(rootPath); return root }())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(layout.MetadataDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	configText := "[storage]\nuuid = 550e8400-e29b-41d4-a716-446655440000\nname = Progress\ncreatedAt = 2026-12-29T00:00:00Z\ncreatedWith = 0.0.1\nupdatedWith = 0.0.1\nformatVersion = 1\ninitializedPath = " + rootPath + "\nlastKnownPath = " + rootPath + "\n\n[indexing]\nchecksum.enabled = true\n"
	if err := os.WriteFile(layout.ConfigPath, []byte(configText), 0o600); err != nil {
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
	if err := os.WriteFile(filepath.Join(rootPath, "one.txt"), []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	updates := []ReconcileProgress{}
	result, err := RunReconciliation(context.Background(), root, rootPath, "", ReconcileOptions{Progress: func(update ReconcileProgress) {
		updates = append(updates, update)
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Plan == nil || !result.Plan.Complete {
		t.Fatal("progress reconciliation incomplete")
	}
	indexing, complete := false, false
	for _, update := range updates {
		if update.Stage == ReconcileProgressIndexing && update.Current == 1 && update.Total == 1 && update.Path == "one.txt" {
			indexing = true
		}
		if update.Stage == ReconcileProgressComplete {
			complete = true
		}
	}
	if !indexing || !complete {
		t.Fatalf("missing progress updates: %#v", updates)
	}
}

func TestBuildReconcilePlanUnchangedObjectNoUpdate(t *testing.T) {
	observed := ObservedObject{StorageRelative: "keep.txt", Type: "file", Size: 10, ModTime: "2026-12-29T00:00:00Z", ChangeTime: "2026-12-29T00:00:01Z", Checksum: "a", FilesystemHint: "dev=1,ino=1"}
	stored := []StoredObject{{ID: 1, Path: "keep.txt", Name: "keep.txt", Type: "file", Size: 10, ModTime: "2026-12-29T00:00:00Z", ChangeTime: "2026-12-29T00:00:01Z", Checksum: "a", FilesystemHint: "dev=1,ino=1", Lifecycle: "active"}}
	plan := BuildReconcilePlan(&TraversalResult{Complete: true, Objects: []ObservedObject{observed}}, stored, ".")
	if len(plan.Items) != 0 {
		t.Fatalf("unchanged object produced actions: %#v", plan.Items)
	}
}

func BenchmarkBuildReconcilePlanSynthetic(b *testing.B) {
	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprintf("objects-%d", size), func(b *testing.B) {
			stored := make([]StoredObject, size)
			observed := make([]ObservedObject, size)
			for i := 0; i < size; i++ {
				path := fmt.Sprintf("folder-%d/file-%d.txt", i%100, i)
				stored[i] = StoredObject{ID: int64(i + 1), Path: path, Name: fmt.Sprintf("file-%d.txt", i), Type: "file", Size: 10, ModTime: "2026-12-29T00:00:00Z", FilesystemHint: fmt.Sprintf("dev=1,ino=%d", i+1), Lifecycle: "active"}
				observed[i] = ObservedObject{StorageRelative: path, Type: "file", Size: 10, ModTime: "2026-12-29T00:00:00Z", FilesystemHint: fmt.Sprintf("dev=1,ino=%d", i+1)}
			}
			result := &TraversalResult{Complete: true, Objects: observed}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = BuildReconcilePlan(result, stored, ".")
			}
		})
	}
}
