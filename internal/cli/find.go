package cli

import (
	"context"
	"fmt"
	"io"

	appSearch "github.com/szabogabriel/ate/internal/search"
	"github.com/szabogabriel/ate/internal/storage"
)

func runFind(w io.Writer, args []string) error {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "find")
	}

	query, _, err := appSearch.ParseFindArgs(args)
	if err != nil {
		return fmt.Errorf("ate find: %w", err)
	}
	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate find: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate find: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}
	if query.Scope != "" {
		resolved, err := appSearch.ResolveScope(discovery.Root, discovery.WorkingDirectory, query.Scope)
		if err != nil {
			return fmt.Errorf("ate find: invalid scope: %w", err)
		}
		query.Scope = resolved.StorageRelative
	}
	results, err := appSearch.Execute(context.Background(), discovery.Root, discovery.WorkingDirectory, query)
	if err != nil {
		return fmt.Errorf("ate find: %w", err)
	}
	for _, result := range results {
		fmt.Fprintln(w, appSearch.EscapeText(result.WorkingRelative))
	}
	if len(results) == 0 {
		return noMatchesError()
	}
	return nil
}
