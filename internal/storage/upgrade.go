package storage

import (
	"context"
	"fmt"

	appconfig "github.com/szabogabriel/ate/internal/config"
)

type UpgradeResult struct {
	FromVersion int
	ToVersion   int
	Planned     []Migration
	Applied     []Migration
	BackupDir   string
	DryRun      bool
}

// RunUpgrade plans and optionally applies sequential forward migrations.
// The executable currently supports format version 1 and has no older migration chain.
func RunUpgrade(ctx context.Context, layout *Layout, migrations []Migration, dryRun bool) (*UpgradeResult, error) {
	if layout == nil {
		return nil, fmt.Errorf("storage layout is nil")
	}
	compatibility, err := ValidateStorageCompatibility(ctx, layout)
	if err != nil {
		return nil, err
	}
	config, err := appconfig.ReadConfig(layout.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	planned, err := PlanMigrations(config.Storage.FormatVersion, SupportedFormatVersion, migrations)
	if err != nil {
		return nil, fmt.Errorf("plan migrations: %w", err)
	}
	result := &UpgradeResult{
		FromVersion: compatibility.ConfigVersion,
		ToVersion:   SupportedFormatVersion,
		Planned:     planned,
		DryRun:      dryRun,
	}
	if dryRun {
		return result, nil
	}
	if len(planned) == 0 {
		return result, nil
	}

	backupDir, err := BackupMigrationFiles(layout, config.Storage.FormatVersion)
	if err != nil {
		return nil, err
	}
	result.BackupDir = backupDir

	database, err := OpenDatabase(layout.DatabasePath, DatabaseReadWrite)
	if err != nil {
		return nil, fmt.Errorf("open database for upgrade: %w", err)
	}
	defer database.Close()

	for _, migration := range planned {
		if err := database.ApplyMigration(ctx, migration); err != nil {
			return nil, fmt.Errorf("upgrade migration %d: %w", migration.Version, err)
		}
		result.Applied = append(result.Applied, migration)
	}

	if _, err := appconfig.RecordUpgrade(layout.ConfigPath, SupportedFormatVersion); err != nil {
		return nil, fmt.Errorf("update upgraded format metadata: %w", err)
	}
	if _, err := ValidateStorageCompatibility(ctx, layout); err != nil {
		return nil, fmt.Errorf("validate upgraded storage: %w", err)
	}
	return result, nil
}
