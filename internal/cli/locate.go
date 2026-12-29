package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
)

func runLocate(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "locate")
	}
	if len(args) != 1 {
		return fmt.Errorf("ate locate: exactly 1 external file argument is required")
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate locate: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate locate: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}

	matches, err := storage.LocateFile(context.Background(), discovery.Root, args[0])
	if err != nil {
		return fmt.Errorf("ate locate: %w", err)
	}
	if len(matches) == 0 {
		return noMatchesError()
	}
	for _, match := range matches {
		fmt.Fprintf(w, "%s\t%s\n", match.Absolute, match.Reason)
	}
	return nil
}
