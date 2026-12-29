package storage

import (
	"context"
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
	if err := database.SQL().QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments`).Scan(&assignments); err != nil {
		t.Fatal(err)
	}
	if assignments != 1 {
		t.Fatalf("assignments=%d, want 1", assignments)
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
