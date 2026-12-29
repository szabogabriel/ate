package cli

import (
	"io"
	"os"
)

func Dispatch(args []string) error {
	return DispatchTo(args, os.Stdout)
}

func DispatchTo(args []string, stdout io.Writer) error {
	return DispatchToWithWriters(args, stdout, io.Discard)
}

func DispatchToWithWriters(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return showHelp(stdout)
	}

	switch args[0] {
	case "help", "--help", "-h":
		if len(args) > 1 && (args[1] == "--help" || args[1] == "-h") {
			return showHelp(stdout)
		}
		if len(args) > 1 {
			return showCommandHelp(stdout, args[1])
		}
		return showHelp(stdout)
	case "version", "--version":
		return showVersion(stdout)
	case "init":
		return runInit(stdout, stderr, args[1:])
	case "load":
		return runLoad(stdout, stderr, args[1:])
	case "tag":
		return runTag(stdout, args[1:])
	case "untag":
		return runUntag(stdout, args[1:])
	case "find":
		return runFind(stdout, args[1:])
	case "locate":
		return runLocate(stdout, args[1:])
	case "config":
		return runConfig(stdout, args[1:])
	case "info":
		return runInfo(stdout, args[1:])
	case "status":
		return runStatus(stdout, args[1:])
	case "migrate":
		return runMigrate(stdout, args[1:])
	case "upgrade":
		return runUpgrade(stdout, args[1:])
	case "tags":
		return runTags(stdout, args[1:])
	case "prune":
		return runPrune(stdout, args[1:])
	default:
		return usageError("unknown command: %s", args[0])
	}
}
