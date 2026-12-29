package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
	appTag "github.com/szabogabriel/ate/internal/tag"
)

func runUntag(w io.Writer, args []string) error {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "untag")
	}

	fs := flag.NewFlagSet("untag", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	recursive := fs.Bool("recursive", false, "include existing descendants")
	fs.BoolVar(recursive, "r", false, "include existing descendants")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("ate untag: %w", err)
	}
	operands := fs.Args()
	if err := requireMinimumOperands("untag", operands, 2); err != nil {
		return err
	}

	tags, err := appTag.ParseList(operands[0])
	if err != nil {
		return fmt.Errorf("ate untag: invalid tags: %w", err)
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate untag: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate untag: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	result, err := appTag.Unassign(context.Background(), discovery.Root, discovery.WorkingDirectory, tags, operands[1:], *recursive)
	if err != nil {
		return fmt.Errorf("ate untag: %w", err)
	}
	fmt.Fprintf(w, "removed %d assignment(s) from %d object(s)\n", result.Assignments, len(result.ObjectPaths))
	return nil
}
