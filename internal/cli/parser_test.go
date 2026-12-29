package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestInitParser(t *testing.T) {
	root := t.TempDir()
	var out bytes.Buffer
	if err := DispatchTo([]string{"init", "--load", root}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "initialized storage and reconciled") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestLoadParser(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("photos", 0o700); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"load", "--dry-run", "--verify", "photos"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "create photos") {
		t.Fatalf("unexpected reconciliation output: %q", out.String())
	}
}

func TestTagParser(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("photos", 0o700); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"tag", "--recursive", "--autoload", "holiday", "photos"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "assigned") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestFindParser(t *testing.T) {
	root := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
	var out bytes.Buffer
	if err := DispatchTo([]string{"init"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("photos", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("photos/photo.jpg", []byte("photo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DispatchTo([]string{"load", "--verify", "photos"}, &out); err != nil {
		t.Fatal(err)
	}
	if err := DispatchTo([]string{"tag", "holiday", "photos/photo.jpg"}, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := DispatchTo([]string{"find", "--exclude", "work", "--scope", "photos", "holiday"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "photos/photo.jpg") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestTagHelp(t *testing.T) {
	var out bytes.Buffer
	if err := DispatchTo([]string{"tag", "--help"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage: ate tag") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestReconciliationOutput(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(root+"/photos", 0o700); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := DispatchTo([]string{"init", "--load", root}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "reconciled") {
		t.Fatalf("unexpected reconciliation output: %q", out.String())
	}
}

func TestInitLoadIgnoredFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(root+"/.ateignore", []byte("*.tmp\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root+"/drop.tmp", []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := DispatchTo([]string{"init", "--load", root}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "reconciled") {
		t.Fatalf("unexpected ignored-load output: %q", out.String())
	}
}
