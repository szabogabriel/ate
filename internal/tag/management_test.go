package tag

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/szabogabriel/ate/internal/storage"
)

func TestListRenameMergeAndDeleteTags(t *testing.T) {
	root, _, rootPath := initializeTagTestStorage(t)
	for _, name := range []string{"one.txt", "two.txt"} {
		if err := os.WriteFile(filepath.Join(rootPath, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := storage.RunReconciliation(context.Background(), root, rootPath, "", storage.ReconcileOptions{}); err != nil {
		t.Fatal(err)
	}

	holiday, _ := ParseList("holiday")
	business, _ := ParseList("business")
	if _, err := Assign(context.Background(), root, rootPath, holiday, []string{"one.txt", "two.txt"}, false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := Assign(context.Background(), root, rootPath, business, []string{"two.txt"}, false, false); err != nil {
		t.Fatal(err)
	}

	global, err := ListGlobal(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(global) != 6 {
		t.Fatalf("global tags=%#v", global)
	}
	objectTags, err := ListForObject(context.Background(), root, "two.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(objectTags) != 5 {
		t.Fatalf("object tags=%#v", objectTags)
	}

	if err := Rename(context.Background(), root, holiday[0], business[0], false); err == nil {
		t.Fatal("rename collision was accepted without merge")
	}
	if err := Rename(context.Background(), root, holiday[0], business[0], true); err != nil {
		t.Fatal(err)
	}

	objectTags, err = ListForObject(context.Background(), root, "one.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(objectTags) != 4 {
		t.Fatalf("merged object tags=%#v", objectTags)
	}

	if err := Delete(context.Background(), root, business[0]); err != nil {
		t.Fatal(err)
	}
	objectTags, err = ListForObject(context.Background(), root, "one.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(objectTags) != 3 {
		t.Fatalf("deleted tag remains assigned: %#v", objectTags)
	}
	global, err = ListGlobal(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(global) != 4 {
		t.Fatalf("deleted tag definition remains: %#v", global)
	}
}

func TestRenameCaseOnlyIsDistinctOrCollision(t *testing.T) {
	root, _, rootPath := initializeTagTestStorage(t)
	if err := os.WriteFile(filepath.Join(rootPath, "one.txt"), []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.RunReconciliation(context.Background(), root, rootPath, "", storage.ReconcileOptions{}); err != nil {
		t.Fatal(err)
	}
	italy, _ := ParseList("Italy")
	if _, err := Assign(context.Background(), root, rootPath, italy, []string{"one.txt"}, false, false); err != nil {
		t.Fatal(err)
	}

	lower, _ := ParseList("italy")
	if err := Rename(context.Background(), root, italy[0], lower[0], false); err != nil {
		t.Fatal(err)
	}
	global, err := ListGlobal(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	foundItaly := false
	for _, tagInfo := range global {
		if tagInfo.String() == "italy" {
			foundItaly = true
		}
	}
	if len(global) != 4 || !foundItaly {
		t.Fatalf("case-only rename: %#v", global)
	}
}

func TestDeleteUnknownTag(t *testing.T) {
	root, _, _ := initializeTagTestStorage(t)
	unknown, _ := ParseList("unknown")
	if err := Delete(context.Background(), root, unknown[0]); err == nil {
		t.Fatal("unknown tag deletion succeeded")
	}
}
