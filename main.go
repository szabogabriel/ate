package main

import (
	"fmt"
	"io"
	"os"

	"github.com/szabogabriel/ate/internal/cli"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if err := cli.DispatchToWithWriters(args, stdout, stderr); err != nil {
		code := cli.ExitCode(err)
		if code != 3 {
			fmt.Fprintln(stderr, err)
		}
		return code
	}
	return 0
}
