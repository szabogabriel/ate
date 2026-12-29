package storage

import (
	"context"
	"fmt"

	appconfig "github.com/szabogabriel/ate/internal/config"
)

const SupportedFormatVersion = InitialSchemaVersion

type FormatCompatibilityStatus string

const (
	FormatSupported    FormatCompatibilityStatus = "supported"
	FormatOlder        FormatCompatibilityStatus = "older"
	FormatNewer        FormatCompatibilityStatus = "newer"
	FormatMissing      FormatCompatibilityStatus = "missing"
	FormatInconsistent FormatCompatibilityStatus = "inconsistent"
)

type FormatCompatibility struct {
	Status            FormatCompatibilityStatus
	ConfigVersion     int
	SchemaVersion     int
	ExecutableVersion int
	Reason            string
}

// CheckFormatCompatibility compares storage config and schema versions without
// mutating config or database state.
func CheckFormatCompatibility(configVersion int, history []SchemaHistoryEntry) (FormatCompatibility, error) {
	result := FormatCompatibility{
		ConfigVersion:     configVersion,
		ExecutableVersion: SupportedFormatVersion,
	}

	if configVersion < 1 {
		result.Status = FormatMissing
		result.Reason = "storage format version is missing"
		return result, nil
	}
	if len(history) == 0 {
		result.Status = FormatMissing
		result.Reason = "schema history is missing"
		return result, nil
	}

	highest := 0
	for _, entry := range history {
		if entry.Outcome == "failed" {
			result.Status = FormatInconsistent
			result.SchemaVersion = highest
			result.Reason = fmt.Sprintf("schema migration %d has failed outcome", entry.Version)
			return result, nil
		}
		if entry.Outcome != "applied" {
			result.Status = FormatInconsistent
			result.SchemaVersion = highest
			result.Reason = fmt.Sprintf("schema migration %d has unknown outcome %q", entry.Version, entry.Outcome)
			return result, nil
		}
		if entry.Version > highest {
			highest = entry.Version
		}
	}
	result.SchemaVersion = highest

	if configVersion > SupportedFormatVersion || highest > SupportedFormatVersion {
		result.Status = FormatNewer
		result.Reason = "storage format is newer than this executable supports"
		return result, nil
	}
	if configVersion != highest {
		result.Status = FormatInconsistent
		result.Reason = fmt.Sprintf("config format version %d differs from schema version %d", configVersion, highest)
		return result, nil
	}
	if configVersion < SupportedFormatVersion {
		result.Status = FormatOlder
		result.Reason = "storage format is older than this executable support level"
		return result, nil
	}

	result.Status = FormatSupported
	result.Reason = "storage format is supported"
	return result, nil
}

func (c FormatCompatibility) MutationAllowed() bool {
	return c.Status == FormatSupported
}

// ValidateStorageCompatibility checks config and schema versions without
// changing either file. It is shared by normal operations and future upgrade/migrate commands.
func ValidateStorageCompatibility(ctx context.Context, layout *Layout) (FormatCompatibility, error) {
	if layout == nil {
		return FormatCompatibility{}, fmt.Errorf("storage layout is nil")
	}
	config, err := appconfig.ReadConfig(layout.ConfigPath)
	if err != nil {
		return FormatCompatibility{}, err
	}
	database, err := OpenDatabase(layout.DatabasePath, DatabaseReadOnly)
	if err != nil {
		return FormatCompatibility{}, fmt.Errorf("open database read-only: %w", err)
	}
	defer database.Close()
	history, err := database.SchemaHistory(ctx)
	if err != nil {
		return FormatCompatibility{}, fmt.Errorf("read schema history: %w", err)
	}
	compatibility, err := CheckFormatCompatibility(config.Storage.FormatVersion, history)
	if err != nil {
		return FormatCompatibility{}, err
	}
	if !compatibility.MutationAllowed() {
		return compatibility, fmt.Errorf("storage format compatibility: %s: %s", compatibility.Status, compatibility.Reason)
	}
	return compatibility, nil
}
