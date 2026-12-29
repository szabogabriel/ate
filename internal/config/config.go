package config

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Config contains the recognized configuration values and preserves unknown
// keys without silently changing or deleting them.
type Config struct {
	Storage  StorageConfig
	Indexing IndexingConfig
	Extra    map[string]map[string]string
}

type StorageConfig struct {
	UUID            string
	Name            string
	CreatedAt       string
	CreatedWith     string
	UpdatedWith     string
	FormatVersion   int
	InitializedPath string
	LastKnownPath   string
	MigrationDate   string
}

type IndexingConfig struct {
	ChecksumEnabled bool
}

var protectedConfigKeys = map[string]struct{}{
	"storage.uuid":            {},
	"storage.createdAt":       {},
	"storage.createdWith":     {},
	"storage.updatedWith":     {},
	"storage.formatVersion":   {},
	"storage.initializedPath": {},
	"storage.lastKnownPath":   {},
	"storage.migrationDate":   {},
}

func IsProtectedConfigKey(key string) bool {
	_, ok := protectedConfigKeys[strings.TrimSpace(key)]
	return ok
}

// ParseConfig parses UTF-8 INI data without changing any file.
func ParseConfig(data []byte) (*Config, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("config is not valid UTF-8")
	}

	sections := map[string]map[string]string{}
	current := ""
	sawConfigLine := false

	scanner := bufio.NewScanner(bytes.NewReader(data))
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(strings.TrimSuffix(scanner.Text(), "\r"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("malformed section at line %d", lineNumber)
			}
			sectionName := strings.TrimSpace(line[1 : len(line)-1])
			if sectionName == "" {
				return nil, fmt.Errorf("empty section name at line %d", lineNumber)
			}
			current = sectionName
			if strings.Contains(current, "[") || strings.Contains(current, "]") {
				return nil, fmt.Errorf("malformed section at line %d", lineNumber)
			}
			if _, exists := sections[current]; exists {
				return nil, fmt.Errorf("duplicate section [%s] at line %d", sectionName, lineNumber)
			}
			sections[current] = map[string]string{}
			sawConfigLine = true
			continue
		}

		if current == "" {
			return nil, fmt.Errorf("key outside a section at line %d", lineNumber)
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("malformed key/value at line %d", lineNumber)
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" {
			return nil, fmt.Errorf("empty key at line %d", lineNumber)
		}
		if strings.ContainsAny(key, "[]") {
			return nil, fmt.Errorf("malformed key at line %d", lineNumber)
		}
		if _, exists := sections[current][key]; exists {
			return nil, fmt.Errorf("duplicate key %s.%s at line %d", current, key, lineNumber)
		}
		sections[current][key] = value
		sawConfigLine = true
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if !sawConfigLine {
		return nil, fmt.Errorf("config is empty")
	}

	return buildConfig(sections)
}

func buildConfig(sections map[string]map[string]string) (*Config, error) {
	config := &Config{
		Storage:  StorageConfig{},
		Indexing: IndexingConfig{},
		Extra:    map[string]map[string]string{},
	}

	for section, keys := range sections {
		if section != "storage" && section != "indexing" {
			config.Extra[section] = cloneValues(keys)
		}
	}

	storage, ok := sections["storage"]
	if !ok {
		return nil, fmt.Errorf("missing [storage] section")
	}
	indexing, ok := sections["indexing"]
	if !ok {
		return nil, fmt.Errorf("missing [indexing] section")
	}

	knownStorage := map[string]bool{
		"uuid": true, "name": true, "createdAt": true, "createdWith": true,
		"updatedWith": true, "formatVersion": true, "initializedPath": true,
		"lastKnownPath": true, "migrationDate": true,
	}
	for key := range storage {
		if !knownStorage[key] {
			config.Extra["storage"] = cloneValuesWithout(storage, knownStorage)
			break
		}
	}

	config.Storage.UUID = storage["uuid"]
	config.Storage.Name = storage["name"]
	config.Storage.CreatedAt = storage["createdAt"]
	config.Storage.CreatedWith = storage["createdWith"]
	config.Storage.UpdatedWith = storage["updatedWith"]
	config.Storage.InitializedPath = storage["initializedPath"]
	config.Storage.LastKnownPath = storage["lastKnownPath"]
	config.Storage.MigrationDate = storage["migrationDate"]

	for key, value := range map[string]string{
		"uuid":            config.Storage.UUID,
		"name":            config.Storage.Name,
		"createdAt":       config.Storage.CreatedAt,
		"createdWith":     config.Storage.CreatedWith,
		"updatedWith":     config.Storage.UpdatedWith,
		"initializedPath": config.Storage.InitializedPath,
		"lastKnownPath":   config.Storage.LastKnownPath,
	} {
		if value == "" {
			return nil, fmt.Errorf("missing required storage.%s", key)
		}
	}

	if _, err := parseUUID(config.Storage.UUID); err != nil {
		return nil, err
	}
	if err := validateTimestamp(config.Storage.CreatedAt, "storage.createdAt"); err != nil {
		return nil, err
	}
	if config.Storage.MigrationDate != "" {
		if err := validateTimestamp(config.Storage.MigrationDate, "storage.migrationDate"); err != nil {
			return nil, err
		}
	}

	formatText, ok := storage["formatVersion"]
	if !ok || formatText == "" {
		return nil, fmt.Errorf("missing required storage.formatVersion")
	}
	formatVersion, err := strconv.Atoi(formatText)
	if err != nil || formatVersion < 1 {
		return nil, fmt.Errorf("storage.formatVersion must be a positive integer")
	}
	config.Storage.FormatVersion = formatVersion

	knownIndexing := map[string]bool{"checksum.enabled": true}
	for key := range indexing {
		if !knownIndexing[key] {
			config.Extra["indexing"] = cloneValuesWithout(indexing, knownIndexing)
			break
		}
	}

	checksumText, ok := indexing["checksum.enabled"]
	if !ok || checksumText == "" {
		return nil, fmt.Errorf("missing required indexing.checksum.enabled")
	}
	checksumEnabled, err := strconv.ParseBool(checksumText)
	if err != nil {
		return nil, fmt.Errorf("indexing.checksum.enabled must be true or false")
	}
	config.Indexing.ChecksumEnabled = checksumEnabled

	return config, nil
}

func parseUUID(value string) (string, error) {
	value = strings.TrimSpace(value)
	parts := strings.Split(value, "-")
	if len(parts) != 5 {
		return "", fmt.Errorf("storage.uuid must be a UUID")
	}
	lengths := []int{8, 4, 4, 4, 12}
	for i, part := range parts {
		if len(part) != lengths[i] {
			return "", fmt.Errorf("storage.uuid must be a UUID")
		}
		for _, char := range part {
			if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
				return "", fmt.Errorf("storage.uuid must be a UUID")
			}
		}
	}
	return value, nil
}

func validateTimestamp(value, key string) error {
	if value == "" {
		return fmt.Errorf("missing required %s", key)
	}
	if _, err := time.Parse(time.RFC3339, value); err != nil {
		return fmt.Errorf("%s must use RFC3339 timestamps", key)
	}
	return nil
}

func cloneValues(values map[string]string) map[string]string {
	cloned := make(map[string]string, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}

func cloneValuesWithout(values map[string]string, known map[string]bool) map[string]string {
	cloned := map[string]string{}
	for key, value := range values {
		if !known[key] {
			cloned[key] = value
		}
	}
	return cloned
}
