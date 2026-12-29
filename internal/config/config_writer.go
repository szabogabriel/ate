package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ConfigEntry struct {
	Key   string
	Value string
}

var editableConfigKeys = map[string]struct{}{
	"storage.name":              {},
	"indexing.checksum.enabled": {},
}

func IsEditableConfigKey(key string) bool {
	_, ok := editableConfigKeys[strings.TrimSpace(key)]
	return ok
}

// ListConfigEntries reads config and returns recognized and unknown key/value
// entries in deterministic order. It does not modify the file.
func ListConfigEntries(path string) ([]ConfigEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	if _, err := ParseConfig(data); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	entries, err := parseConfigEntries(data)
	if err != nil {
		return nil, err
	}
	return entries, nil
}

// GetConfigValue reads one config key without modifying the file.
func GetConfigValue(path, key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", fmt.Errorf("config key is empty")
	}

	entries, err := ListConfigEntries(path)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.Key == key {
			return entry.Value, nil
		}
	}
	return "", fmt.Errorf("unknown config key: %s", key)
}

// UpdateConfig validates and atomically replaces one approved editable setting.
func UpdateConfig(path, key, value string) (*Config, error) {
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)

	if key == "" {
		return nil, fmt.Errorf("config key is empty")
	}
	if IsProtectedConfigKey(key) {
		return nil, fmt.Errorf("config key is protected: %s", key)
	}
	if !IsEditableConfigKey(key) {
		return nil, fmt.Errorf("config key is not editable: %s", key)
	}

	if key == "storage.name" && value == "" {
		return nil, fmt.Errorf("storage.name must not be empty")
	}
	if key == "indexing.checksum.enabled" {
		if value != "true" && value != "false" {
			return nil, fmt.Errorf("indexing.checksum.enabled must be true or false")
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	if _, err := ParseConfig(data); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	updated, err := replaceConfigKey(data, key, value)
	if err != nil {
		return nil, err
	}
	parsed, err := ParseConfig(updated)
	if err != nil {
		return nil, fmt.Errorf("updated config is invalid: %w", err)
	}
	if err := atomicReplaceFile(path, updated); err != nil {
		return nil, err
	}
	return parsed, nil
}

// RecordRelocation updates runtime relocation metadata after successful reconciliation.
// It deliberately leaves storage.uuid and storage.initializedPath unchanged.
func RecordRelocation(path, relocatedPath, migrationDate string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	if _, err := ParseConfig(data); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	updated, err := replaceConfigKey(data, "storage.lastKnownPath", relocatedPath)
	if err != nil {
		return nil, err
	}
	updated, err = addOrReplaceConfigKey(updated, "storage", "migrationDate", migrationDate)
	if err != nil {
		return nil, err
	}
	parsed, err := ParseConfig(updated)
	if err != nil {
		return nil, fmt.Errorf("updated relocation config is invalid: %w", err)
	}
	if err := atomicReplaceFile(path, updated); err != nil {
		return nil, err
	}
	return parsed, nil
}

// RecordUpgrade updates format metadata after a successful schema upgrade.
func RecordUpgrade(path string, formatVersion int) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	if _, err := ParseConfig(data); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	updated, err := replaceConfigKey(data, "storage.formatVersion", fmt.Sprintf("%d", formatVersion))
	if err != nil {
		return nil, err
	}
	parsed, err := ParseConfig(updated)
	if err != nil {
		return nil, fmt.Errorf("updated format config is invalid: %w", err)
	}
	if err := atomicReplaceFile(path, updated); err != nil {
		return nil, err
	}
	return parsed, nil
}

func replaceConfigKey(data []byte, key, value string) ([]byte, error) {
	parts := strings.SplitN(key, ".", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid config key: %s", key)
	}
	sectionName, keyName := parts[0], parts[1]
	lines := strings.Split(string(data), "\n")
	currentSection := ""
	foundSection := false
	foundKey := false

	for i, original := range lines {
		trimmed := strings.TrimSpace(strings.TrimSuffix(original, "\r"))
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			currentSection = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if currentSection == sectionName {
				foundSection = true
			}
			continue
		}
		if currentSection != sectionName || trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			continue
		}

		pieces := strings.SplitN(trimmed, "=", 2)
		if len(pieces) != 2 {
			continue
		}
		currentKey := strings.TrimSpace(pieces[0])
		if currentKey != keyName {
			continue
		}

		indent := original[:len(original)-len(strings.TrimLeft(original, " \t\r"))]
		lineEnding := ""
		if strings.HasSuffix(original, "\r") {
			lineEnding = "\r"
		}
		lines[i] = indent + strings.TrimSpace(pieces[0]) + " = " + value + lineEnding
		foundKey = true
	}

	if !foundSection {
		return nil, fmt.Errorf("config section is missing: %s", sectionName)
	}
	if !foundKey {
		return nil, fmt.Errorf("config key is missing: %s", key)
	}
	return []byte(strings.Join(lines, "\n")), nil
}

func parseConfigEntries(data []byte) ([]ConfigEntry, error) {
	entries := []ConfigEntry{}
	section := ""
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		pieces := strings.SplitN(line, "=", 2)
		if len(pieces) != 2 || section == "" {
			continue
		}
		entries = append(entries, ConfigEntry{
			Key:   section + "." + strings.TrimSpace(pieces[0]),
			Value: strings.TrimSpace(pieces[1]),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Key == entries[j].Key {
			return entries[i].Value < entries[j].Value
		}
		return entries[i].Key < entries[j].Key
	})
	return entries, nil
}

func atomicReplaceFile(path string, data []byte) error {
	original, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("inspect config %s: %w", path, err)
	}
	if original.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to replace symbolic-link config: %s", path)
	}
	if !original.Mode().IsRegular() {
		return fmt.Errorf("refusing to replace non-regular config: %s", path)
	}

	directory := filepath.Dir(path)
	temporary, err := os.CreateTemp(directory, ".ate-config-*")
	if err != nil {
		return fmt.Errorf("stage config replacement: %w", err)
	}
	temporaryPath := temporary.Name()
	published := false
	defer func() {
		if !published {
			_ = os.Remove(temporaryPath)
		}
	}()

	if err := temporary.Chmod(original.Mode().Perm()); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("preserve config permissions: %w", err)
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write staged config: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync staged config: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close staged config: %w", err)
	}
	if configFaultHook != nil {
		if err := configFaultHook(); err != nil {
			return fmt.Errorf("injected config publication fault: %w", err)
		}
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("publish config replacement: %w", err)
	}
	published = true
	if directoryHandle, err := os.Open(directory); err == nil {
		_ = directoryHandle.Sync()
		_ = directoryHandle.Close()
	}
	return nil
}

func addOrReplaceConfigKey(data []byte, sectionName, keyName, value string) ([]byte, error) {
	lines := strings.Split(string(data), "\n")
	currentSection := ""
	sectionStart := -1
	sectionEnd := len(lines)
	for i, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			sectionNameFound := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if currentSection == sectionName {
				sectionEnd = i
				break
			}
			currentSection = sectionNameFound
			if currentSection == sectionName {
				sectionStart = i
			}
		}
	}
	if sectionStart < 0 {
		return nil, fmt.Errorf("config section is missing: %s", sectionName)
	}

	inSection := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			inSection = strings.TrimSpace(trimmed[1:len(trimmed)-1]) == sectionName
			continue
		}
		if !inSection || trimmed == "" {
			continue
		}
		parts := strings.SplitN(trimmed, "=", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == keyName {
			lineEnding := ""
			if strings.HasSuffix(line, "\r") {
				lineEnding = "\r"
			}
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t\r"))]
			lines[i] = indent + keyName + " = " + value + lineEnding
			return []byte(strings.Join(lines, "\n")), nil
		}
	}
	insertion := sectionEnd
	newLine := "    " + keyName + " = " + value
	if strings.HasSuffix(lines[len(lines)-1], "\r") {
		newLine += "\r"
	}
	lines = append(lines[:insertion], append([]string{newLine}, lines[insertion:]...)...)
	return []byte(strings.Join(lines, "\n")), nil
}

var configFaultHook func() error

// SetFaultHook is intended for deterministic config publication tests.
func SetFaultHook(hook func() error) {
	configFaultHook = hook
}
