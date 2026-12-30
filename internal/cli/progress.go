package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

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

	lastRender := time.Now().Add(-time.Second)
	return func(update storage.ReconcileProgress) {
		var line string
		forceRender := false
		switch update.Stage {
		case storage.ReconcileProgressScanning:
			if update.Current > 0 && update.Total > 0 {
				line = fmt.Sprintf("Scanning filesystem... %d/%d objects", update.Current, update.Total)
			} else {
				line = "Scanning filesystem..."
			}
		case storage.ReconcileProgressChecksumming:
			line = fmt.Sprintf("Calculating checksums (%d/%d)", update.Current, update.Total)
		case storage.ReconcileProgressIndexing:
			line = fmt.Sprintf("Calculating checksums (%d/%d) %s", update.Current, update.Total, escapeProgressPath(update.Path))
		case storage.ReconcileProgressPreparing:
			line = "Preparing database changes..."
			forceRender = true
		case storage.ReconcileProgressWriting, storage.ReconcileProgressApplying:
			if update.Action != "" {
				line = fmt.Sprintf("Writing database (%d/%d) %s %s", update.Current, update.Total, update.Action, escapeProgressPath(update.Path))
			} else {
				line = fmt.Sprintf("Writing database (%d/%d)", update.Current, update.Total)
			}
			forceRender = update.Current == update.Total
		case storage.ReconcileProgressCommitting:
			line = "Committing transaction..."
			forceRender = true
		case storage.ReconcileProgressComplete:
			if tty {
				fmt.Fprintf(w, "\r%-120s\n", "Done.")
			} else {
				fmt.Fprintln(w, "Done.")
			}
			return
		}

		if tty {
			now := time.Now()
			if forceRender || now.Sub(lastRender) >= 100*time.Millisecond {
				fmt.Fprintf(w, "\r%-120s", line)
				lastRender = now
			}
		} else if update.Stage == storage.ReconcileProgressIndexing || update.Stage == storage.ReconcileProgressChecksumming || update.Stage == storage.ReconcileProgressPreparing || update.Stage == storage.ReconcileProgressWriting || update.Stage == storage.ReconcileProgressCommitting {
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
