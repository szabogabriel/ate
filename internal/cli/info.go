package cli

import (
	"context"
	"fmt"
	"io"

	appinfo "github.com/szabogabriel/ate/internal/info"
	"github.com/szabogabriel/ate/internal/storage"
)

func runInfo(w io.Writer, args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "info")
	}
	if len(args) != 0 {
		return fmt.Errorf("ate info: too many positional arguments (maximum 0)")
	}

	discovery, err := storage.DiscoverStorage("")
	if err != nil {
		return fmt.Errorf("ate info: %w", err)
	}
	if discovery.Candidate.Kind != storage.CandidateValid {
		return fmt.Errorf("ate info: discovered storage is %s: %s", discovery.Candidate.Kind, discovery.Candidate.Reason)
	}

	layout, err := storage.NewLayout(discovery.Root)
	if err != nil {
		return fmt.Errorf("ate info: %w", err)
	}
	info, err := appinfo.CollectInfo(context.Background(), discovery.Root, layout)
	if err != nil {
		return fmt.Errorf("ate info: %w", err)
	}

	fmt.Fprintf(w, "storage.uuid = %s\n", info.Config.Storage.UUID)
	fmt.Fprintf(w, "storage.name = %s\n", info.Config.Storage.Name)
	fmt.Fprintf(w, "storage.root = %s\n", info.Root)
	fmt.Fprintf(w, "storage.createdAt = %s\n", info.Config.Storage.CreatedAt)
	fmt.Fprintf(w, "storage.createdWith = %s\n", info.Config.Storage.CreatedWith)
	fmt.Fprintf(w, "storage.updatedWith = %s\n", info.Config.Storage.UpdatedWith)
	fmt.Fprintf(w, "storage.formatVersion = %d\n", info.Config.Storage.FormatVersion)
	fmt.Fprintf(w, "storage.initializedPath = %s\n", info.Config.Storage.InitializedPath)
	fmt.Fprintf(w, "storage.lastKnownPath = %s\n", info.Config.Storage.LastKnownPath)
	fmt.Fprintf(w, "indexing.last = %s\n", info.LastIndexing)
	fmt.Fprintf(w, "database.size = %d\n", info.DatabaseSize)
	fmt.Fprintf(w, "objects.total = %d\n", info.ObjectCounts["total"])
	fmt.Fprintf(w, "objects.active = %d\n", info.ObjectCounts["active"])
	fmt.Fprintf(w, "objects.ignored = %d\n", info.ObjectCounts["ignored"])
	fmt.Fprintf(w, "objects.deleted = %d\n", info.ObjectCounts["deleted"])
	fmt.Fprintf(w, "objects.file = %d\n", info.ObjectCounts["active_file"]+info.ObjectCounts["ignored_file"]+info.ObjectCounts["deleted_file"])
	fmt.Fprintf(w, "objects.directory = %d\n", info.ObjectCounts["active_directory"]+info.ObjectCounts["ignored_directory"]+info.ObjectCounts["deleted_directory"])
	fmt.Fprintf(w, "objects.symlink = %d\n", info.ObjectCounts["active_symlink"]+info.ObjectCounts["ignored_symlink"]+info.ObjectCounts["deleted_symlink"])
	fmt.Fprintf(w, "objects.taggedActive = %d\n", info.TaggedActive)
	fmt.Fprintf(w, "objects.untaggedActive = %d\n", info.UntaggedActive)
	fmt.Fprintf(w, "tags.total = %d\n", info.TagCount)
	fmt.Fprintf(w, "assignments.total = %d\n", info.AssignmentCount)
	return nil
}
