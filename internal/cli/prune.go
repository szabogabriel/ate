package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
)

func runPrune(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "prune")
	}
	fs := flag.NewFlagSet("prune", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dryRun := fs.Bool("dry-run", false, "preview deleted-history removal")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("ate prune: %w", err)
	}
	if len(fs.Args()) != 0 {
		return fmt.Errorf("ate prune: maximum 0 positional arguments")
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate prune: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate prune: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	result, err := storage.PruneDeletedHistory(context.Background(), discovery.Root, *dryRun)
	if err != nil {
		return fmt.Errorf("ate prune: %w", err)
	}
	if *dryRun {
		fmt.Fprintln(w, "prune dry-run")
	}
	fmt.Fprintf(w, "objects deleted: %d\n", result.ObjectsDeleted)
	fmt.Fprintf(w, "assignments removed: %d\n", result.AssignmentsRemoved)
	return nil
}
