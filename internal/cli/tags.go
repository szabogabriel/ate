package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/szabogabriel/ate/internal/storage"
	appTag "github.com/szabogabriel/ate/internal/tag"
)

func runTags(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "tags")
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate tags: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate tags: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}

	if len(args) > 0 && args[0] == "rename" {
		fs := flag.NewFlagSet("tags rename", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		merge := fs.Bool("merge", false, "merge assignments into the existing destination tag")
		if err := fs.Parse(args[1:]); err != nil {
			return fmt.Errorf("ate tags rename: %w", err)
		}
		operands := fs.Args()
		if len(operands) != 2 {
			return fmt.Errorf("ate tags rename: requires old-tag and new-tag")
		}
		oldTags, err := appTag.ParseList(operands[0])
		if err != nil || len(oldTags) != 1 {
			return fmt.Errorf("ate tags rename: invalid old tag")
		}
		newTags, err := appTag.ParseList(operands[1])
		if err != nil || len(newTags) != 1 {
			return fmt.Errorf("ate tags rename: invalid new tag")
		}
		if err := appTag.Rename(context.Background(), discovery.Root, oldTags[0], newTags[0], *merge); err != nil {
			return fmt.Errorf("ate tags rename: %w", err)
		}
		fmt.Fprintf(w, "renamed %s to %s\n", oldTags[0].String(), newTags[0].String())
		return nil
	}

	if len(args) > 0 && args[0] == "delete" {
		if len(args) != 2 {
			return fmt.Errorf("ate tags delete: requires one tag")
		}
		tags, err := appTag.ParseList(args[1])
		if err != nil || len(tags) != 1 {
			return fmt.Errorf("ate tags delete: invalid tag")
		}
		if err := appTag.Delete(context.Background(), discovery.Root, tags[0]); err != nil {
			return fmt.Errorf("ate tags delete: %w", err)
		}
		fmt.Fprintf(w, "deleted %s\n", tags[0].String())
		return nil
	}

	if len(args) > 1 {
		return fmt.Errorf("ate tags: maximum 1 positional argument")
	}
	if len(args) == 0 {
		tags, err := appTag.ListGlobal(context.Background(), discovery.Root)
		if err != nil {
			return fmt.Errorf("ate tags: %w", err)
		}
		for _, tag := range tags {
			fmt.Fprintf(w, "%s\n", tag.String())
		}
		return nil
	}

	resolved, err := discovery.Root.ResolveTarget(discovery.WorkingDirectory, args[0])
	if err != nil {
		return fmt.Errorf("ate tags: %w", err)
	}
	tags, err := appTag.ListForObject(context.Background(), discovery.Root, resolved.StorageRelative)
	if err != nil {
		return fmt.Errorf("ate tags: %w", err)
	}
	for _, tag := range tags {
		fmt.Fprintf(w, "%s\n", tag.String())
	}
	return nil
}
