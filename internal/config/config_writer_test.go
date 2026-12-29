package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestConfig(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestListAndGetConfig(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	entries, err := ListConfigEntries(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("expected config entries")
	}
	if entries[0].Key > entries[len(entries)-1].Key {
		t.Fatal("config entries are not sorted")
	}

	value, err := GetConfigValue(path, "storage.name")
	if err != nil {
		t.Fatal(err)
	}
	if value != "Personal Archive" {
		t.Fatalf("storage.name = %q", value)
	}
}

func TestGetConfigUnknownKey(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	if _, err := GetConfigValue(path, "storage.unknown"); err == nil {
		t.Fatal("expected unknown key to be rejected")
	}
}

func TestUpdateStorageName(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	config, err := UpdateConfig(path, "storage.name", "Research Archive")
	if err != nil {
		t.Fatal(err)
	}
	if config.Storage.Name != "Research Archive" {
		t.Fatalf("updated name = %q", config.Storage.Name)
	}

	value, err := GetConfigValue(path, "storage.name")
	if err != nil {
		t.Fatal(err)
	}
	if value != "Research Archive" {
		t.Fatalf("persisted name = %q", value)
	}
	if string(before) == readFileString(t, path) {
		t.Fatal("config was not replaced")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("config permissions = %o, want 640", info.Mode().Perm())
	}
}

func TestUpdateChecksumPolicy(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	config, err := UpdateConfig(path, "indexing.checksum.enabled", "false")
	if err != nil {
		t.Fatal(err)
	}
	if config.Indexing.ChecksumEnabled {
		t.Fatal("checksum policy should be disabled")
	}

	for _, invalid := range []string{"TRUE", "1", "yes", ""} {
		if _, err := UpdateConfig(path, "indexing.checksum.enabled", invalid); err == nil {
			t.Fatalf("invalid boolean %q was accepted", invalid)
		}
	}
}

func TestUpdateRejectsProtectedAndUnknownKeys(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	for _, key := range []string{
		"storage.uuid",
		"storage.createdAt",
		"storage.formatVersion",
		"storage.initializedPath",
		"storage.unknown",
	} {
		if _, err := UpdateConfig(path, key, "replacement"); err == nil {
			t.Fatalf("key %q was accepted", key)
		}
	}
}

func TestUpdateRejectsEmptyName(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	if _, err := UpdateConfig(path, "storage.name", " "); err == nil {
		t.Fatal("empty storage name was accepted")
	}
}

func TestUpdatePreservesCRLF(t *testing.T) {
	text := strings.ReplaceAll(validConfig, "\n", "\r\n")
	path := writeTestConfig(t, text)
	if _, err := UpdateConfig(path, "storage.name", "CRLF Archive"); err != nil {
		t.Fatal(err)
	}
	updated := readFileString(t, path)
	if !strings.Contains(updated, "name = CRLF Archive\r") {
		t.Fatalf("CRLF was not preserved: %q", updated)
	}
}

func TestUpdateFailureLeavesOriginalValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "config")
	if _, err := UpdateConfig(path, "storage.name", "new name"); err == nil {
		t.Fatal("expected missing config failure")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("missing config unexpectedly exists: %v", err)
	}
}

func TestInjectedConfigPublicationFaultLeavesOriginalValid(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	before := readFileString(t, path)
	SetFaultHook(func() error { return fmt.Errorf("forced publication failure") })
	t.Cleanup(func() { SetFaultHook(nil) })
	if _, err := UpdateConfig(path, "storage.name", "Should Not Publish"); err == nil {
		t.Fatal("injected config publication fault was not reported")
	}
	if after := readFileString(t, path); after != before {
		t.Fatal("fault changed original config")
	}
}

func TestUpdateRejectsMissingKey(t *testing.T) {
	text := strings.Replace(validConfig, "name = Personal Archive\n", "", 1)
	path := writeTestConfig(t, text)
	if _, err := UpdateConfig(path, "storage.name", "New Name"); err == nil {
		t.Fatal("expected missing required key to be rejected")
	}
}

func TestRecordRelocationPreservesIdentity(t *testing.T) {
	path := writeTestConfig(t, validConfig)
	config, err := RecordRelocation(path, "/new/location", "2026-12-29T12:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if config.Storage.UUID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Fatalf("uuid changed: %s", config.Storage.UUID)
	}
	if config.Storage.InitializedPath != "/original/path/personal" {
		t.Fatalf("initialized path changed: %s", config.Storage.InitializedPath)
	}
	if config.Storage.LastKnownPath != "/new/location" {
		t.Fatalf("last known path: %s", config.Storage.LastKnownPath)
	}
	if config.Storage.MigrationDate != "2026-12-29T12:00:00Z" {
		t.Fatalf("migration date: %s", config.Storage.MigrationDate)
	}
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
