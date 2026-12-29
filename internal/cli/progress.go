package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/szabogabriel/ate/internal/storage"
)

func newReconcileProgressRenderer(w io.Writer) func(storage.ReconcileProgress) {
	if w == nil {
		return func(storage.ReconcileProgress) {}
	}
	tty := false
	if file, ok := w.(*os.File); ok {
		tty = isatty.IsTerminal(file.Fd()) || isatty.IsCygwinTerminal(file.Fd())
	}

	return func(update storage.ReconcileProgress) {
		var line string
		switch update.Stage {
		case storage.ReconcileProgressScanning:
			if update.Current > 0 && update.Total > 0 {
				line = fmt.Sprintf("Scanned %d objects", update.Current)
			} else {
				line = "Scanning storage"
			}
		case storage.ReconcileProgressIndexing:
			line = fmt.Sprintf("(%d/%d) %s — indexing", update.Current, update.Total, escapeProgressPath(update.Path))
		case storage.ReconcileProgressApplying:
			line = fmt.Sprintf("(%d/%d) reconciliation items — applying", update.Current, update.Total)
		case storage.ReconcileProgressComplete:
			if tty {
				fmt.Fprint(w, "\n")
			}
			return
		}

		if tty {
			fmt.Fprintf(w, "\r%-120s", line)
		} else if update.Stage == storage.ReconcileProgressIndexing || update.Stage == storage.ReconcileProgressApplying {
			fmt.Fprintln(w, line)
		}
	}
}

func escapeProgressPath(path string) string {
	var builder strings.Builder
	for _, r := range path {
		switch r {
		case '\n':
			builder.WriteString("\\n")
		case '\r':
			builder.WriteString("\\r")
		case '\t':
			builder.WriteString("\\t")
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&builder, "\\x%02x", r)
			} else {
				builder.WriteRune(r)
			}
		}
	}
	return builder.String()
}
