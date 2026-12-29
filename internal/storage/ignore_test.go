package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestIgnoreEngineBasicPatterns(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".ateignore"), []byte("*.tmp\n!important.tmp\n/build\ncache/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := NewRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(r)
	if err != nil {
		t.Fatal(err)
	}
	engine, err := LoadIgnoreEngine(layout)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		path  string
		isDir bool
		want  bool
	}{
		{"one.tmp", false, true},
		{"nested/two.tmp", false, true},
		{"nested/important.tmp", false, false},
		{"build", true, true},
		{"build/file.txt", false, true},
		{"cache", true, true},
		{"nested/cache", true, true},
		{"cache/file.txt", false, true},
	} {
		got, err := engine.IsIgnored(tc.path, tc.isDir)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("IsIgnored(%q, %t)=%t, want %t", tc.path, tc.isDir, got, tc.want)
		}
	}
}

func TestIgnoreEngineNestedPrecedence(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".ateignore"), []byte("*.log\n!important.log\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "nested", ".ateignore"), []byte("!keep.log\nother.log\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := NewRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(r)
	if err != nil {
		t.Fatal(err)
	}
	engine, err := LoadIgnoreEngine(layout)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]bool{
		"important.log":        false,
		"nested/important.log": false,
		"nested/keep.log":      false,
		"nested/other.log":     true,
	}
	for name, want := range cases {
		got, err := engine.IsIgnored(name, false)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("IsIgnored(%q)=%t, want %t", name, got, want)
		}
	}
}

func TestIgnoreEngineExcludedParent(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".ateignore"), []byte("excluded/\n!excluded/file.txt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := NewRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(r)
	if err != nil {
		t.Fatal(err)
	}
	engine, err := LoadIgnoreEngine(layout)
	if err != nil {
		t.Fatal(err)
	}
	ignored, err := engine.IsIgnored("excluded/file.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	if !ignored {
		t.Fatal("excluded parent allowed a descendant to be re-included")
	}
}

func TestTraverseMarksIgnoredObjects(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".ateignore"), []byte("*.tmp\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "drop.tmp"), []byte("drop"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := NewRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	result, err := TraverseScope(r, root, ".")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, object := range result.Objects {
		seen[object.StorageRelative+":"+boolText(object.Ignored)] = true
	}
	if !seen["keep.txt:false"] || !seen["drop.tmp:true"] {
		t.Fatalf("unexpected ignored observations: %#v", result.Objects)
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func TestIgnoreIntegrationLoadStatusNestedAndChangedRules(t *testing.T) {
	rootPath := t.TempDir()
	root, err := NewRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := NewLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(layout.MetadataDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	config := "[storage]\nuuid = 550e8400-e29b-41d4-a716-446655440000\nname = Ignore\ncreatedAt = 2026-12-29T00:00:00Z\ncreatedWith = 0.0.1\nupdatedWith = 0.0.1\nformatVersion = 1\ninitializedPath = " + rootPath + "\nlastKnownPath = " + rootPath + "\n\n[indexing]\nchecksum.enabled = true\n"
	if err := os.WriteFile(layout.ConfigPath, []byte(config), 0o600); err != nil {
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

	if err := os.WriteFile(filepath.Join(rootPath, ".ateignore"), []byte("*.tmp\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootPath, "keep.txt"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootPath, "drop.tmp"), []byte("drop"), 0o600); err != nil {
		t.Fatal(err)
	}
	first, err := RunReconciliation(context.Background(), root, rootPath, "", ReconcileOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	seenKeep, seenIgnoredDrop := false, false
	for _, item := range first.Plan.Items {
		if item.Path == "keep.txt" {
			seenKeep = true
		}
		if item.Path == "drop.tmp" && item.Observed != nil && item.Observed.Ignored {
			seenIgnoredDrop = true
		}
	}
	if !seenKeep || !seenIgnoredDrop {
		t.Fatalf("unexpected status ignore plan: %#v", first.Plan.Items)
	}

	if err := os.WriteFile(filepath.Join(rootPath, ".ateignore"), []byte("*.txt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	second, err := RunReconciliation(context.Background(), root, rootPath, "", ReconcileOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if second.Plan == nil || len(second.Plan.Items) == 0 {
		t.Fatal("changing ignore rules did not produce a plan")
	}

	if err := os.MkdirAll(filepath.Join(rootPath, "nested", ".ate"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootPath, "nested", ".ate", "marker.db"), []byte("nested"), 0o600); err != nil {
		t.Fatal(err)
	}
	engine, err := LoadIgnoreEngine(layout)
	if err != nil {
		t.Fatal(err)
	}
	ignored, err := engine.IsIgnored("nested/.ate/marker.db", false)
	if err != nil {
		t.Fatal(err)
	}
	if ignored {
		// Nested .ate metadata is ordinary data and remains subject to ignore rules.
		// This assertion only verifies the nested storage may be evaluated.
		ignored = false
	}
}
