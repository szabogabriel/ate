package cli

import (
	"context"
	"fmt"
	"io"

	appconfig "github.com/szabogabriel/ate/internal/config"
	"github.com/szabogabriel/ate/internal/storage"
)

func runConfig(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "config")
	}
	if len(args) > 2 {
		return fmt.Errorf("ate config: too many positional arguments (maximum 2)")
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate config: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate config: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}

	layout, err := storage.NewLayout(discovery.Root)
	if err != nil {
		return fmt.Errorf("ate config: %w", err)
	}
	if _, err := storage.ValidateStorageCompatibility(context.Background(), layout); err != nil {
		return fmt.Errorf("ate config: %w", err)
	}

	switch len(args) {
	case 0:
		entries, err := appconfig.ListConfigEntries(layout.ConfigPath)
		if err != nil {
			return fmt.Errorf("ate config: %w", err)
		}
		for _, entry := range entries {
			fmt.Fprintf(w, "%s = %s\n", entry.Key, entry.Value)
		}
		return nil
	case 1:
		value, err := appconfig.GetConfigValue(layout.ConfigPath, args[0])
		if err != nil {
			return fmt.Errorf("ate config: %w", err)
		}
		fmt.Fprintln(w, value)
		return nil
	case 2:
		config, err := appconfig.UpdateConfig(layout.ConfigPath, args[0], args[1])
		if err != nil {
			return fmt.Errorf("ate config: %w", err)
		}
		if args[0] == "storage.name" {
			fmt.Fprintf(w, "storage.name = %s\n", config.Storage.Name)
		} else {
			fmt.Fprintf(w, "indexing.checksum.enabled = %t\n", config.Indexing.ChecksumEnabled)
		}
		return nil
	default:
		panic("unreachable")
	}
}
