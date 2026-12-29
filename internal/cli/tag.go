package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
	appTag "github.com/szabogabriel/ate/internal/tag"
)

func runTag(w io.Writer, args []string) error {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "tag")
	}

	fs := flag.NewFlagSet("tag", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	recursive := fs.Bool("recursive", false, "include existing descendants")
	fs.BoolVar(recursive, "r", false, "include existing descendants")
	autoload := fs.Bool("autoload", false, "load unindexed targets")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("ate tag: %w", err)
	}
	operands := fs.Args()
	if err := requireMinimumOperands("tag", operands, 2); err != nil {
		return err
	}

	tags, err := appTag.ParseList(operands[0])
	if err != nil {
		return fmt.Errorf("ate tag: invalid tags: %w", err)
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate tag: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate tag: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	result, err := appTag.Assign(context.Background(), discovery.Root, discovery.WorkingDirectory, tags, operands[1:], *recursive, *autoload)
	if err != nil {
		return fmt.Errorf("ate tag: %w", err)
	}
	fmt.Fprintf(w, "assigned %d tag(s) to %d object(s); %d assignment(s) created\n", result.TagCount, len(result.ObjectPaths), result.Assignments)
	return nil
}
