package cli

import (
	"fmt"
	"io"
)

var Version = "0.0.1"

func showVersion(w io.Writer) error {
	fmt.Fprintf(w, "ate version %s\n", Version)
	return nil
}
