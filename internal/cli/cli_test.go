package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szabogabriel/ate/internal/storage"
)

func TestDispatchTopLevelHelp(t *testing.T) {
	var out bytes.Buffer
	if err := DispatchTo(nil, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage: ate <command>") {
		t.Fatalf("unexpected help output: %q", out.String())
	}
}

func TestDispatchHelpCommand(t *testing.T) {
	var out bytes.Buffer
	if err := DispatchTo([]string{"help", "tag"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage: ate tag") {
		t.Fatalf("unexpected tag help: %q", out.String())
	}
}

func TestDispatchVersion(t *testing.T) {
	var out bytes.Buffer
	if err := DispatchTo([]string{"--version"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ate version ") {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}

func TestDispatchUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	err := DispatchTo([]string{"not-a-command"}, &out)
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInitOutput(t *testing.T) {
	dir := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "initialized empty storage") {
		t.Fatalf("unexpected init output: %q", out.String())
	}
}

func TestMetadataCreation(t *testing.T) {
	dir := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"meta", "create"}, &out); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("unexpected meta result: %v", err)
	}
}

func TestInitCreatesStorage(t *testing.T) {
	root := t.TempDir()
	var out bytes.Buffer
	if err := DispatchTo([]string{"init", root}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "initialized empty storage") {
		t.Fatalf("unexpected output: %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(root, ".ate", "config")); err != nil {
		t.Fatalf("config missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".ate", "ate.db")); err != nil {
		t.Fatalf("database missing: %v", err)
	}
}

func TestInitRefusesOverwrite(t *testing.T) {
	root := t.TempDir()
	var out bytes.Buffer
	if err := DispatchTo([]string{"init", root}, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"init", root}, &out); err == nil || !strings.Contains(err.Error(), "storage already exists") {
		t.Fatalf("unexpected overwrite result: %v", err)
	}
}

func TestInitMissingTargetIsRejected(t *testing.T) {
	var out bytes.Buffer
	missing := filepath.Join(t.TempDir(), "missing")
	if err := DispatchTo([]string{"init", missing}, &out); err == nil || !strings.Contains(err.Error(), "target directory does not exist") {
		t.Fatalf("unexpected missing-target result: %v", err)
	}
}

func TestConfigListReadAndUpdate(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	if err := DispatchTo([]string{"config"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "storage.name = ") || !strings.Contains(out.String(), "indexing.checksum.enabled = true") {
		t.Fatalf("unexpected config list: %q", out.String())
	}

	out.Reset()
	if err := DispatchTo([]string{"config", "storage.name"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != filepath.Base(root) {
		t.Fatalf("unexpected config read: %q", out.String())
	}

	out.Reset()
	if err := DispatchTo([]string{"config", "storage.name", "Research Archive"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "storage.name = Research Archive") {
		t.Fatalf("unexpected config update: %q", out.String())
	}

	out.Reset()
	if err := DispatchTo([]string{"config", "storage.name"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "Research Archive" {
		t.Fatalf("updated config read: %q", out.String())
	}
}

func TestConfigRejectsUnknownAndProtectedKeys(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}

	if err := DispatchTo([]string{"config", "storage.unknown", "value"}, &out); err == nil || !strings.Contains(err.Error(), "not editable") {
		t.Fatalf("unknown key result: %v", err)
	}
	if err := DispatchTo([]string{"config", "storage.uuid", "replacement"}, &out); err == nil || !strings.Contains(err.Error(), "protected") {
		t.Fatalf("protected key result: %v", err)
	}
}

// Real info acceptance coverage follows.

func TestInfoCountsPopulatedDatabase(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}

	layout, err := storage.NewLayout(mustRoot(t, root))
	if err != nil {
		t.Fatal(err)
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
		VALUES ('tagged.txt', 'tagged.txt', 'file', '2026-12-29T00:00:00Z', 'active')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
		VALUES ('untagged.txt', 'untagged.txt', 'file', '2026-12-29T00:00:00Z', 'active')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO tags(category, value, created_at) VALUES (NULL, 'holiday', '2026-12-29T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().ExecContext(ctx, `
		INSERT INTO assignments(object_id, tag_id, assigned_at)
		SELECT o.id, t.id, '2026-12-29T00:00:00Z'
		FROM objects o, tags t
		WHERE o.root_relative_path = 'tagged.txt' AND t.value = 'holiday'
	`); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	if err := DispatchTo([]string{"info"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"objects.total = 2",
		"objects.active = 2",
		"objects.file = 2",
		"objects.taggedActive = 1",
		"objects.untaggedActive = 1",
		"tags.total = 1",
		"assignments.total = 1",
	} {
		if !strings.Contains(out.String(), expected) {
			t.Fatalf("missing %q in populated info: %q", expected, out.String())
		}
	}
}

func TestLoadStatusDryRunAndVerify(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "photo.jpg"), []byte("photo"), 0o600); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	if err := DispatchTo([]string{"status", "photo.jpg"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "create photo.jpg") {
		t.Fatalf("unexpected status output: %q", out.String())
	}

	out.Reset()
	if err := DispatchTo([]string{"load", "--dry-run", "--verify", "photo.jpg"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "create photo.jpg") {
		t.Fatalf("unexpected dry-run output: %q", out.String())
	}

	out.Reset()
	if err := DispatchTo([]string{"load", "--verify", "photo.jpg"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "create photo.jpg") {
		t.Fatalf("unexpected load output: %q", out.String())
	}

	report, err := os.ReadFile(filepath.Join(root, ".ate", "ate.db"))
	if err != nil {
		t.Fatal(err)
	}
	if len(report) == 0 {
		t.Fatal("database unexpectedly empty")
	}
}

func TestStatusDoesNotApplyChanges(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new.txt"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DispatchTo([]string{"status"}, &out); err != nil {
		t.Fatal(err)
	}

	database, err := storage.OpenDatabase(filepath.Join(root, ".ate", "ate.db"), storage.DatabaseReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var count int
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("status changed database: object count=%d", count)
	}
}

func TestMigratePreservesIdentity(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"migrate", "--dry-run"}, &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "uuid = ") || !strings.Contains(text, "initializedPath = "+root) || !strings.Contains(text, "relocatedPath = "+root) {
		t.Fatalf("unexpected migrate output: %q", text)
	}
	if strings.Contains(text, "relocation metadata committed") {
		t.Fatal("dry-run committed relocation metadata")
	}
}

func TestMigrateReconcileIsExplicit(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "photo.jpg"), []byte("photo"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"migrate", "--reconcile"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "relocation metadata committed") {
		t.Fatalf("reconcile did not commit relocation metadata: %q", out.String())
	}

	var errResult error
	errResult = DispatchTo([]string{"migrate", "--dry-run", "--reconcile"}, &out)
	if errResult == nil || !strings.Contains(errResult.Error(), "conflicting") {
		t.Fatalf("unexpected conflicting migrate result: %v", errResult)
	}
}

func TestUpgradeDryRunNoMutation(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	configBefore, err := os.ReadFile(filepath.Join(root, ".ate", "config"))
	if err != nil {
		t.Fatal(err)
	}
	databaseBefore, err := os.ReadFile(filepath.Join(root, ".ate", "ate.db"))
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"upgrade", "--dry-run"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "no migrations required") {
		t.Fatalf("unexpected upgrade output: %q", out.String())
	}
	configAfter, err := os.ReadFile(filepath.Join(root, ".ate", "config"))
	if err != nil {
		t.Fatal(err)
	}
	databaseAfter, err := os.ReadFile(filepath.Join(root, ".ate", "ate.db"))
	if err != nil {
		t.Fatal(err)
	}
	if string(configBefore) != string(configAfter) {
		t.Fatal("dry-run changed config")
	}
	if string(databaseBefore) != string(databaseAfter) {
		t.Fatal("dry-run changed database")
	}
}

func TestTagAndUntagParseTagLists(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "photo.jpg"), []byte("photo"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"tag", "--autoload", " holiday,location:Italy,holiday ", "photo.jpg"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "assigned 2 tag") {
		t.Fatalf("unexpected tag output: %q", out.String())
	}

	out.Reset()
	if err := DispatchTo([]string{"untag", "location:", "photo.jpg"}, &out); err == nil || !strings.Contains(err.Error(), "invalid tags") {
		t.Fatalf("invalid untag result: %v", err)
	}
}

func TestInitFaultLeavesNoPartialStorage(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir); storage.SetFaultHook(nil) })
	storage.SetFaultHook(func(point storage.FaultPoint) error {
		if point == storage.FaultInitConfigPublished {
			return fmt.Errorf("forced init config fault")
		}
		return nil
	})
	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err == nil {
		t.Fatal("init fault was not reported")
	}
	if _, err := os.Stat(filepath.Join(root, ".ate")); !os.IsNotExist(err) {
		t.Fatalf("partial storage remains after init fault: %v", err)
	}
}

func TestFindHelpListsOptions(t *testing.T) {
	var out bytes.Buffer
	if err := DispatchTo([]string{"find", "--help"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"Usage: ate find [options] [tag-list]",
		"--exclude <tag-list>",
		"--ignore-case",
		"--scope <path>",
		"--name <pattern>",
		"--type <type>",
		"--untagged",
		"--include-deleted",
		"--deleted",
		"Examples:",
	} {
		if !strings.Contains(out.String(), expected) {
			t.Fatalf("find help missing %q: %q", expected, out.String())
		}
	}
}

func TestReconcileProgressRendererNonTTY(t *testing.T) {
	var progress bytes.Buffer
	renderer := newReconcileProgressRenderer(&progress)
	renderer(storage.ReconcileProgress{Stage: storage.ReconcileProgressIndexing, Current: 13, Total: 287, Path: "MyFile.txt"})
	if !strings.Contains(progress.String(), "Calculating checksums (13/287) MyFile.txt") {
		t.Fatalf("unexpected progress output: %q", progress.String())
	}
}

func TestLocateHelp(t *testing.T) {
	var out bytes.Buffer
	if err := DispatchTo([]string{"locate", "--help"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage: ate locate") {
		t.Fatalf("unexpected locate help: %q", out.String())
	}
}

func TestLocateExternalFileByChecksum(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	vaultFile := filepath.Join(root, "photos", "report.pdf")
	if err := os.MkdirAll(filepath.Dir(vaultFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(vaultFile, []byte("identical report"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"load"}, &out); err != nil {
		t.Fatal(err)
	}

	externalDir := t.TempDir()
	externalFile := filepath.Join(externalDir, "report-copy.pdf")
	if err := os.WriteFile(externalFile, []byte("identical report"), 0o600); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	if err := DispatchTo([]string{"locate", externalFile}, &out); err != nil {
		t.Fatalf("locate failed: %v", err)
	}
	if !strings.Contains(out.String(), vaultFile) {
		t.Fatalf("locate did not return vault path: %q", out.String())
	}
	if !strings.Contains(out.String(), "checksum") {
		t.Fatalf("locate did not report checksum match: %q", out.String())
	}
}

func TestLocateNoMatch(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	externalFile := filepath.Join(t.TempDir(), "missing.bin")
	if err := os.WriteFile(externalFile, []byte("nothing matches"), 0o600); err != nil {
		t.Fatal(err)
	}

	err = DispatchTo([]string{"locate", externalFile}, &out)
	if err == nil || !strings.Contains(err.Error(), "no matches") {
		t.Fatalf("unexpected locate no-match result: %v", err)
	}
}

func mustRoot(t *testing.T, path string) *storage.Root {
	t.Helper()
	root, err := storage.NewRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	return root
}
