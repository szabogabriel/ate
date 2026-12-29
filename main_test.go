package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The process entrypoint helper is defined in main.go.

func TestRunSuccessWritesOnlyToStdout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if stdout.Len() == 0 || stderr.Len() != 0 {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunFailureWritesOnlyToStderr(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"not-a-command"}, &stdout, &stderr); code != 2 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunNoMatchExitCode(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
	var stdout, stderr bytes.Buffer
	if code := run([]string{"init"}, &stdout, &stderr); code != 0 {
		t.Fatalf("init exit code=%d stderr=%q", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"find", "holiday"}, &stdout, &stderr); code != 3 {
		t.Fatalf("no-match exit code=%d stderr=%q", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("no-match output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestBuiltExecutableEndToEnd(t *testing.T) {
	projectDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	buildDir := t.TempDir()
	executable := filepath.Join(buildDir, "ate")
	build := exec.Command("go", "build", "-o", executable, ".")
	build.Dir = projectDir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build executable: %v: %s", err, output)
	}

	workspace := t.TempDir()
	cmd := exec.Command(executable, "init")
	cmd.Dir = workspace
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("init process: %v: %s", err, output)
	} else if !bytes.Contains(output, []byte("initialized empty storage")) {
		t.Fatalf("unexpected init output: %q", output)
	}

	unknown := exec.Command(executable, "not-a-command")
	unknown.Dir = workspace
	if err := unknown.Run(); err == nil {
		t.Fatal("unknown command unexpectedly succeeded")
	} else if exitError, ok := err.(*exec.ExitError); !ok || exitError.ExitCode() != 2 {
		t.Fatalf("unknown command exit error=%v", err)
	}

	find := exec.Command(executable, "find", "holiday")
	find.Dir = workspace
	output, err := find.CombinedOutput()
	if err == nil {
		t.Fatal("no-match find unexpectedly succeeded")
	} else if exitError, ok := err.(*exec.ExitError); !ok || exitError.ExitCode() != 3 {
		t.Fatalf("find no-match exit error=%v", err)
	}
	if len(output) != 0 {
		t.Fatalf("no-match process produced output: %q", output)
	}
}
