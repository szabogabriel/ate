package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
)

func runLoad(w, progress io.Writer, args []string) error {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "load")
	}

	fs := flag.NewFlagSet("load", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dryRun := fs.Bool("dry-run", false, "preview reconciliation")
	verify := fs.Bool("verify", false, "recalculate selected checksums")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("ate load: %w", err)
	}
	operands := fs.Args()
	if err := rejectExtraOperands("load", operands, 1); err != nil {
		return err
	}

	target := ""
	if len(operands) == 1 {
		target = operands[0]
	}
	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate load: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate load: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	progressRenderer := newReconcileProgressRenderer(progress)
	progressCallback := func(update storage.ReconcileProgress) { progressRenderer(update) }
	if *dryRun {
		progressCallback = nil
	}
	result, err := storage.RunReconciliation(context.Background(), discovery.Root, discovery.WorkingDirectory, target, storage.ReconcileOptions{Verify: *verify, DryRun: *dryRun, Progress: progressCallback})
	if err != nil {
		return fmt.Errorf("ate load: %w", err)
	}
	printReconcilePlan(w, result.Plan)
	return nil
}
