package storage

import (
	"context"
	"fmt"
	"os"

	appconfig "github.com/szabogabriel/ate/internal/config"
)

type ReconcileProgressStage string

const (
	ReconcileProgressScanning ReconcileProgressStage = "scanning"
	ReconcileProgressIndexing ReconcileProgressStage = "indexing"
	ReconcileProgressApplying ReconcileProgressStage = "applying"
	ReconcileProgressComplete ReconcileProgressStage = "complete"
)

type ReconcileProgress struct {
	Stage   ReconcileProgressStage
	Current int
	Total   int
	Path    string
}

type ReconcileOptions struct {
	Verify   bool
	DryRun   bool
	Progress func(ReconcileProgress)
}

type ReconcileResult struct {
	Plan *ReconcilePlan
}

// RunReconciliation traverses one scope, reads stored objects, builds a
// deterministic plan, and optionally applies it in one write transaction.
func RunReconciliation(ctx context.Context, root *Root, workingDir, target string, options ReconcileOptions) (*ReconcileResult, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	layout, err := NewLayout(root)
	if err != nil {
		return nil, err
	}
	if workingDir == "" {
		workingDir, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("get working directory: %w", err)
		}
	}

	reportProgress := func(update ReconcileProgress) {
		if options.Progress != nil {
			options.Progress(update)
		}
	}
	reportProgress(ReconcileProgress{Stage: ReconcileProgressScanning, Path: target})

	config, err := appconfig.ReadConfig(layout.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	mode := DatabaseReadOnly
	if !options.DryRun {
		mode = DatabaseReadWrite
	}
	database, err := OpenDatabase(layout.DatabasePath, mode)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer database.Close()

	stored, err := database.StoredActiveObjects(ctx)
	if err != nil {
		return nil, err
	}
	traversal, err := TraverseScope(root, workingDir, target)
	if err != nil {
		return nil, err
	}

	reportProgress(ReconcileProgress{Stage: ReconcileProgressScanning, Current: len(traversal.Objects), Total: len(traversal.Objects), Path: target})

	regularFiles := 0
	for _, observed := range traversal.Objects {
		if observed.Type == "file" {
			regularFiles++
		}
	}
	currentFile := 0
	for i := range traversal.Objects {
		observed := &traversal.Objects[i]
		if observed.Type != "file" {
			continue
		}
		currentFile++
		reportProgress(ReconcileProgress{Stage: ReconcileProgressIndexing, Current: currentFile, Total: regularFiles, Path: observed.StorageRelative})

		existing := findStoredChecksum(stored, observed.StorageRelative)
		checksum := ChecksumForObservation(ctx, *observed, existing, config.Indexing.ChecksumEnabled, options.Verify)
		if checksum.State == ChecksumValid {
			observed.Checksum = checksum.SHA256
		} else if checksum.State == ChecksumFailed || checksum.State == ChecksumStale {
			traversal.Complete = false
			traversal.Failures = append(traversal.Failures, fmt.Sprintf("checksum %s: %s", observed.StorageRelative, checksum.Error))
		}
	}

	resolvedScope := ""
	if target != "" && target != "." {
		resolved, err := root.ResolveTarget(workingDir, target)
		if err != nil {
			return nil, err
		}
		resolvedScope = resolved.StorageRelative
	}
	plan := BuildReconcilePlan(traversal, stored, resolvedScope)
	if len(traversal.Failures) > 0 {
		for _, failure := range traversal.Failures {
			plan.Ambiguities = append(plan.Ambiguities, failure)
		}
		plan.Sort()
	}

	if !options.DryRun {
		if len(plan.Items) > 0 {
			reportProgress(ReconcileProgress{Stage: ReconcileProgressApplying, Current: 0, Total: len(plan.Items)})
		}
		if err := ApplyReconcilePlan(ctx, database, plan); err != nil {
			return nil, err
		}
		if len(plan.Items) > 0 {
			reportProgress(ReconcileProgress{Stage: ReconcileProgressApplying, Current: len(plan.Items), Total: len(plan.Items)})
		}
	}
	reportProgress(ReconcileProgress{Stage: ReconcileProgressComplete, Current: len(plan.Items), Total: len(plan.Items)})
	return &ReconcileResult{Plan: plan}, nil
}

func findStoredChecksum(stored []StoredObject, relativePath string) *ChecksumRecord {
	for _, object := range stored {
		if object.Path == relativePath {
			return &ChecksumRecord{
				SHA256: object.Checksum, Size: object.Size, FilesystemHint: object.FilesystemHint,
			}
		}
	}
	return nil
}
