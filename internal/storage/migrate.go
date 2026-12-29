package storage

import (
	"context"
	"fmt"
	"time"

	appconfig "github.com/szabogabriel/ate/internal/config"
)

type MigrateOptions struct {
	DryRun    bool
	Reconcile bool
}

type MigrateResult struct {
	UUID              string
	OriginalPath      string
	RelocatedPath     string
	Reconciliation    *ReconcileResult
	MetadataCommitted bool
}

// RunMigrate validates a relocated storage without schema migration or file mutation.
// Relocation metadata is committed only after an explicitly requested reconciliation succeeds.
func RunMigrate(ctx context.Context, root *Root, options MigrateOptions) (*MigrateResult, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	layout, err := NewLayout(root)
	if err != nil {
		return nil, err
	}

	config, err := appconfig.ReadConfig(layout.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if _, err := ValidateStorageCompatibility(ctx, layout); err != nil {
		return nil, err
	}

	result := &MigrateResult{
		UUID:          config.Storage.UUID,
		OriginalPath:  config.Storage.InitializedPath,
		RelocatedPath: root.Absolute(),
	}

	if options.Reconcile && !options.DryRun {
		reconciliation, err := RunReconciliation(ctx, root, root.Absolute(), "", ReconcileOptions{DryRun: false})
		if err != nil {
			return nil, fmt.Errorf("reconcile relocated storage: %w", err)
		}
		if reconciliation.Plan == nil || !reconciliation.Plan.Complete {
			return nil, fmt.Errorf("cannot commit relocation metadata for incomplete reconciliation")
		}
		migrationDate := time.Now().UTC().Format(time.RFC3339)
		if _, err := appconfig.RecordRelocation(layout.ConfigPath, root.Absolute(), migrationDate); err != nil {
			return nil, fmt.Errorf("commit relocation metadata: %w", err)
		}
		result.MetadataCommitted = true
		result.Reconciliation = reconciliation
	} else if options.Reconcile && options.DryRun {
		return nil, fmt.Errorf("--dry-run and --reconcile are conflicting options")
	} else {
		// Plain migrate and --dry-run validate relocation metadata only.
		// Reconciliation is never implied without --reconcile.
	}

	return result, nil
}
