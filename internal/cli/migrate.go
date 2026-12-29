package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
)

func runMigrate(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "migrate")
	}
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dryRun := fs.Bool("dry-run", false, "validate relocation without mutation")
	reconcile := fs.Bool("reconcile", false, "reconcile relocated storage and commit relocation metadata")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("ate migrate: %w", err)
	}
	if len(fs.Args()) != 0 {
		return fmt.Errorf("ate migrate: maximum 0 positional arguments")
	}
	if *dryRun && *reconcile {
		return fmt.Errorf("ate migrate: --dry-run and --reconcile are conflicting options")
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate migrate: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate migrate: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	result, err := storage.RunMigrate(context.Background(), discovery.Root, storage.MigrateOptions{
		DryRun:    *dryRun,
		Reconcile: *reconcile,
	})
	if err != nil {
		return fmt.Errorf("ate migrate: %w", err)
	}

	fmt.Fprintf(w, "uuid = %s\n", result.UUID)
	fmt.Fprintf(w, "initializedPath = %s\n", result.OriginalPath)
	fmt.Fprintf(w, "relocatedPath = %s\n", result.RelocatedPath)
	if result.MetadataCommitted {
		fmt.Fprintln(w, "relocation metadata committed")
	}
	if result.Reconciliation != nil {
		printReconcilePlan(w, result.Reconciliation.Plan)
	}
	return nil
}
