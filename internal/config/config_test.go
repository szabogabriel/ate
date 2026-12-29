package config

import (
	"os"
	"path/filepath"
	"testing"
)

const validConfig = `[storage]
uuid = 550e8400-e29b-41d4-a716-446655440000
name = Personal Archive
createdAt = 2026-12-27T10:00:00Z
createdWith = 0.1.0
updatedWith = 0.1.0
formatVersion = 1
initializedPath = /original/path/personal
lastKnownPath = /current/path/personal

[indexing]
checksum.enabled = true
`

func TestParseValidConfig(t *testing.T) {
	config, err := ParseConfig([]byte(validConfig))
	if err != nil {
		t.Fatal(err)
	}
	if config.Storage.UUID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Fatalf("uuid = %q", config.Storage.UUID)
	}
	if config.Storage.FormatVersion != 1 {
		t.Fatalf("format = %d", config.Storage.FormatVersion)
	}
	if !config.Indexing.ChecksumEnabled {
		t.Fatal("checksum should be enabled")
	}
}

func TestParseConfigCRLFAndComments(t *testing.T) {
	text := "# comment\r\n[storage]\r\n" + validConfig[len("[storage]\n"):]
	text = text[:len(text)-1]
	text = stringsReplace(text, "\n", "\r\n")
	config, err := ParseConfig([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if config.Storage.Name != "Personal Archive" {
		t.Fatalf("name = %q", config.Storage.Name)
	}
}

func stringsReplace(text, old, replacement string) string {
	result := ""
	for _, chunk := range splitText(text, old) {
		if result != "" {
			result += replacement
		}
		result += chunk
	}
	return result
}

func splitText(text, separator string) []string {
	var parts []string
	for {
		index := -1
		for i := 0; i+len(separator) <= len(text); i++ {
			if text[i:i+len(separator)] == separator {
				index = i
				break
			}
		}
		if index < 0 {
			parts = append(parts, text)
			return parts
		}
		parts = append(parts, text[:index])
		text = text[index+len(separator):]
	}
}

func TestParseConfigRejectsDuplicateKey(t *testing.T) {
	text := validConfig + "[storage]\nname = duplicate\n"
	if _, err := ParseConfig([]byte(text)); err == nil {
		t.Fatal("expected duplicate section to be rejected")
	}
}

func TestParseConfigRejectsMalformedSection(t *testing.T) {
	if _, err := ParseConfig([]byte("[storage\nuuid=x\n")); err == nil {
		t.Fatal("expected malformed section to be rejected")
	}
}

func TestParseConfigRejectsMissingKey(t *testing.T) {
	text := validConfig
	text = removeLine(text, "name = Personal Archive")
	if _, err := ParseConfig([]byte(text)); err == nil {
		t.Fatal("expected missing name to be rejected")
	}
}

func TestParseConfigRejectsInvalidUUIDAndTimestamp(t *testing.T) {
	if _, err := ParseConfig([]byte(replaceText(validConfig, "550e8400-e29b-41d4-a716-446655440000", "bad"))); err == nil {
		t.Fatal("expected invalid UUID to be rejected")
	}
	if _, err := ParseConfig([]byte(replaceText(validConfig, "2026-12-27T10:00:00Z", "not-a-time"))); err == nil {
		t.Fatal("expected invalid timestamp to be rejected")
	}
}

func TestParseConfigPreservesUnknownKeys(t *testing.T) {
	text := validConfig + "future.enabled = maybe\n"
	config, err := ParseConfig([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if config.Extra["indexing"]["future.enabled"] != "maybe" {
		t.Fatalf("unknown indexing key was not preserved: %#v", config.Extra)
	}
}

func TestReadConfigWithoutMutation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(validConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadConfig(path); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("ReadConfig modified the config file")
	}
}

func TestProtectedConfigKeys(t *testing.T) {
	keys := []string{"storage.uuid", "storage.createdAt", "storage.formatVersion", "storage.updatedWith", "indexing.checksum.enabled"}
	if !IsProtectedConfigKey(keys[0]) || !IsProtectedConfigKey(keys[1]) || !IsProtectedConfigKey(keys[2]) || !IsProtectedConfigKey(keys[3]) {
		t.Fatal("expected storage metadata keys to be protected")
	}
	if IsProtectedConfigKey(keys[4]) {
		t.Fatal("checksum policy should remain editable")
	}
}

func removeLine(text, line string) string {
	text = replaceText(text, line+"\n", "")
	return text
}

func replaceText(text, old, replacement string) string {
	for {
		index := -1
		for i := 0; i+len(old) <= len(text); i++ {
			if text[i:i+len(old)] == old {
				index = i
				break
			}
		}
		if index < 0 {
			return text
		}
		text = text[:index] + replacement + text[index+len(old):]
	}
}

func TestParseConfigRejectsWrongCaseNames(t *testing.T) {
	if _, err := ParseConfig([]byte(replaceText(validConfig, "[storage]", "[Storage]"))); err == nil {
		t.Fatal("expected wrong-case section to be rejected")
	}
	if _, err := ParseConfig([]byte(replaceText(validConfig, "createdAt", "createdat"))); err == nil {
		t.Fatal("expected wrong-case key to be rejected")
	}
}
