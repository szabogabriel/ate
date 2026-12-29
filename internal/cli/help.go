package cli

import (
	"fmt"
	"io"
)

func showHelp(w io.Writer) error {
	fmt.Fprintln(w, "ate - another tag extension")
	fmt.Fprintln(w, "Usage: ate <command> [arguments]")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  help      Show this help message")
	fmt.Fprintln(w, "  init      Initialize a storage")
	fmt.Fprintln(w, "  load      Reconcile files and folders")
	fmt.Fprintln(w, "  status    Preview reconciliation read-only")
	fmt.Fprintln(w, "  tag       Assign tags to objects")
	fmt.Fprintln(w, "  untag     Remove assignments")
	fmt.Fprintln(w, "  find      Search indexed objects")
	fmt.Fprintln(w, "  locate    Find an external file inside the indexed storage")
	fmt.Fprintln(w, "  version   Show the executable version")
	fmt.Fprintln(w, "  config    List, read, or update storage configuration")
	fmt.Fprintln(w, "  info      Show stored metadata and database statistics")
	fmt.Fprintln(w, "  migrate   Validate relocated storage metadata")
	fmt.Fprintln(w, "  upgrade   Upgrade storage format explicitly")
	fmt.Fprintln(w, "  tags      List or manage tags")
	fmt.Fprintln(w, "  prune     Permanently remove deleted object history")
	return nil
}

func showCommandHelp(w io.Writer, command string) error {
	switch command {
	case "init":
		fmt.Fprintln(w, "Usage: ate init [--load] [directory]")
		fmt.Fprintln(w, "  --load  Initially reconcile the storage")
	case "load":
		fmt.Fprintln(w, "Usage: ate load [--dry-run] [--verify] [target]")
		fmt.Fprintln(w, "  --dry-run  Preview reconciliation")
		fmt.Fprintln(w, "  --verify   Recalculate selected checksums")
	case "tag":
		fmt.Fprintln(w, "Usage: ate tag [--recursive|-r] [--autoload] <tags> <target>...")
	case "untag":
		fmt.Fprintln(w, "Usage: ate untag [--recursive|-r] <tags> <target>...")
	case "find":
		fmt.Fprintln(w, "Usage: ate find [options] [tag-list]")
		fmt.Fprintln(w, "  --any                  Match any positive tag (default: AND)")
		fmt.Fprintln(w, "  --exclude <tag-list>   Exclude objects with any listed tag")
		fmt.Fprintln(w, "  -i, --ignore-case      Match tag names and values case-insensitively")
		fmt.Fprintln(w, "  --scope <path>         Restrict results to a storage-relative or working-directory-relative scope")
		fmt.Fprintln(w, "  --name <pattern>       Match filenames using *, ?, character classes, or **")
		fmt.Fprintln(w, "  --type <type>          Filter by file, directory, or symlink")
		fmt.Fprintln(w, "  --untagged             Match active objects without assignments")
		fmt.Fprintln(w, "  --include-deleted      Include active and deleted history")
		fmt.Fprintln(w, "  --deleted              Match deleted history only")
		fmt.Fprintln(w, "  --                     End option parsing")
		fmt.Fprintln(w, "Examples:")
		fmt.Fprintln(w, "  ate find holiday")
		fmt.Fprintln(w, "  ate find --any holiday,business")
		fmt.Fprintln(w, "  ate find --exclude work holiday")
		fmt.Fprintln(w, "  ate find -i location:italy")
		fmt.Fprintln(w, "  ate find --scope photos --name '*.jpg' holiday")
		fmt.Fprintln(w, "  ate find --type file --untagged")
	case "locate":
		fmt.Fprintln(w, "Usage: ate locate <external-file>")
		fmt.Fprintln(w, "  Match by checksum, filename, size, and modification time")
		fmt.Fprintln(w, "  Prints absolute paths for the strongest matching indexed files")
		fmt.Fprintln(w, "Examples:")
		fmt.Fprintln(w, "  ate locate ~/Downloads/report.pdf")
		fmt.Fprintln(w, "  ate locate /mnt/incoming/photo.jpg")
	case "help":
		fmt.Fprintln(w, "Usage: ate help [command]")
		fmt.Fprintln(w, "  Shows help about a specific command")
		fmt.Fprintln(w, "  If COMMAND is not given, the general help is shown")
		fmt.Fprintln(w, "  Examples:")
		fmt.Fprintln(w, "    ate help")
		fmt.Fprintln(w, "    ate help init")
		fmt.Fprintln(w, "    ate help tag")
	case "version":
		fmt.Fprintln(w, "Usage: ate version")
	case "config":
		fmt.Fprintln(w, "Usage: ate config [key] [value]")
		fmt.Fprintln(w, "  no arguments  List configuration")
		fmt.Fprintln(w, "  key           Read configuration value")
		fmt.Fprintln(w, "  key value     Update an editable configuration value")
	case "info":
		fmt.Fprintln(w, "Usage: ate info")
		fmt.Fprintln(w, "  Reports stored metadata and database statistics without scanning the tree")
	case "status":
		fmt.Fprintln(w, "Usage: ate status [target]")
		fmt.Fprintln(w, "  Reports reconciliation read-only")
	case "migrate":
		fmt.Fprintln(w, "Usage: ate migrate [--dry-run|--reconcile]")
		fmt.Fprintln(w, "  --dry-run     Validate relocation without mutation")
		fmt.Fprintln(w, "  --reconcile   Reconcile and commit relocation metadata")
	case "upgrade":
		fmt.Fprintln(w, "Usage: ate upgrade [--dry-run]")
		fmt.Fprintln(w, "  --dry-run  Report migrations without mutation")
	case "tags":
		fmt.Fprintln(w, "Usage: ate tags [object]")
		fmt.Fprintln(w, "       ate tags rename [--merge] <old-tag> <new-tag>")
		fmt.Fprintln(w, "       ate tags delete <tag>")
	case "prune":
		fmt.Fprintln(w, "Usage: ate prune [--dry-run]")
		fmt.Fprintln(w, "  --dry-run  Preview deleted object and assignment removal")
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
	return nil
}
