package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
)

func runUpgrade(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "upgrade")
	}
	fs := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dryRun := fs.Bool("dry-run", false, "preview migrations without mutation")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("ate upgrade: %w", err)
	}
	if len(fs.Args()) != 0 {
		return fmt.Errorf("ate upgrade: maximum 0 positional arguments")
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate upgrade: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate upgrade: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	layout, err := storage.NewLayout(discovery.Root)
	if err != nil {
		return fmt.Errorf("ate upgrade: %w", err)
	}
	result, err := storage.RunUpgrade(context.Background(), layout, nil, *dryRun)
	if err != nil {
		return fmt.Errorf("ate upgrade: %w", err)
	}

	fmt.Fprintf(w, "format %d -> %d\n", result.FromVersion, result.ToVersion)
	if len(result.Planned) == 0 {
		fmt.Fprintln(w, "no migrations required")
		return nil
	}
	for _, migration := range result.Planned {
		fmt.Fprintf(w, "migration %d: %s\n", migration.Version, migration.Description)
	}
	if !*dryRun {
		fmt.Fprintf(w, "applied %d migration(s)\n", len(result.Applied))
	}
	return nil
}
