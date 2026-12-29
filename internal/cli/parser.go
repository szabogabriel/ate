package cli

import (
	"io"
)

func parseOneTarget(args []string, fs interface{ Parse([]string) error }) ([]string, error) {
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	return nil, nil
}

func rejectExtraOperands(command string, operands []string, maximum int) error {
	if len(operands) > maximum {
		return usageError("ate %s: too many positional arguments (maximum %d)", command, maximum)
	}
	return nil
}

func requireMinimumOperands(command string, operands []string, minimum int) error {
	if len(operands) < minimum {
		return usageError("ate %s: requires at least %d positional argument(s)", command, minimum)
	}
	return nil
}

func discardFlagOutput(w io.Writer) io.Writer {
	if w == nil {
		return io.Discard
	}
	return w
}
