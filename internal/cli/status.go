package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
)

func runStatus(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "status")
	}
	if len(args) > 1 {
		return fmt.Errorf("ate status: maximum 1 positional argument")
	}
	target := ""
	if len(args) == 1 {
		target = args[0]
	}
	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate status: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate status: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	result, err := storage.RunReconciliation(context.Background(), discovery.Root, discovery.WorkingDirectory, target, storage.ReconcileOptions{DryRun: true})
	if err != nil {
		return fmt.Errorf("ate status: %w", err)
	}
	printReconcilePlan(w, result.Plan)
	return nil
}
