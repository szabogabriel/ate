package cli

import (
	"errors"
	"fmt"
)

type CLIError struct {
	Code    int
	Message string
	Err     error
}

func (e *CLIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		if e.Message == "" {
			return e.Err.Error()
		}
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *CLIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func usageError(format string, args ...interface{}) error {
	return &CLIError{Code: 2, Message: fmt.Sprintf(format, args...)}
}

func noMatchesError() error {
	return &CLIError{Code: 3, Message: "no matches"}
}

func partialError(message string) error {
	return &CLIError{Code: 4, Message: message}
}

func interruptedError(err error) error {
	return &CLIError{Code: 130, Message: "operation interrupted", Err: err}
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var cliErr *CLIError
	if errors.As(err, &cliErr) {
		return cliErr.Code
	}
	return 1
}
