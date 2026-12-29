package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/szabogabriel/ate/internal/storage"
)

func runInit(w, progress io.Writer, args []string) error {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		return showCommandHelp(w, "init")
	}

	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	load := fs.Bool("load", false, "initially reconcile the storage")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("ate init: %w", err)
	}
	operands := fs.Args()
	if err := rejectExtraOperands("init", operands, 1); err != nil {
		return err
	}

	target := "."
	if len(operands) == 1 {
		target = operands[0]
	}
	workingDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("ate init: get working directory: %w", err)
	}
	if err := initializeStorage(workingDir, target); err != nil {
		return fmt.Errorf("ate init: %w", err)
	}

	if *load {
		absoluteTarget := target
		if !filepath.IsAbs(absoluteTarget) {
			absoluteTarget = filepath.Join(workingDir, absoluteTarget)
		}
		discovery, err := storage.DiscoverStorage(absoluteTarget)
		if err != nil {
			return fmt.Errorf("ate init: run initial reconciliation: %w", err)
		}
		progressRenderer := newReconcileProgressRenderer(progress)
		result, err := storage.RunReconciliation(context.Background(), discovery.Root, absoluteTarget, "", storage.ReconcileOptions{Progress: progressRenderer})
		if err != nil {
			return fmt.Errorf("ate init: run initial reconciliation: %w", err)
		}
		if result.Plan != nil && result.Plan.Complete {
			fmt.Fprintln(w, "initialized storage and reconciled")
		} else {
			fmt.Fprintln(w, "initialized storage with partial reconciliation")
		}
		printReconcilePlan(w, result.Plan)
		return nil
	} else {
		fmt.Fprintln(w, "initialized empty storage")
	}
	return nil
}

func initializeStorage(workingDir, target string) error {
	absolute := target
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(workingDir, absolute)
	}
	absolute = filepath.Clean(absolute)

	info, err := os.Lstat(absolute)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("target directory does not exist: %s", target)
		}
		return fmt.Errorf("inspect target directory %s: %w", target, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("target directory may not be a symbolic link: %s", target)
	}
	if !info.IsDir() {
		return fmt.Errorf("target is not a directory: %s", target)
	}

	root, err := storage.NewRoot(absolute)
	if err != nil {
		return err
	}
	layout, err := storage.NewLayout(root)
	if err != nil {
		return err
	}

	if _, err := os.Lstat(layout.MetadataDirectory); err == nil {
		return fmt.Errorf("storage already exists: %s", layout.MetadataDirectory)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect metadata directory %s: %w", layout.MetadataDirectory, err)
	}

	if err := os.Mkdir(layout.MetadataDirectory, 0o700); err != nil {
		return fmt.Errorf("create metadata directory: %w", err)
	}

	configCreated := false
	databaseCreated := false
	cleanup := func() {
		if databaseCreated {
			_ = os.Remove(layout.DatabasePath)
		}
		if configCreated {
			_ = os.Remove(layout.ConfigPath)
		}
		_ = os.Remove(layout.MetadataDirectory)
	}

	uuid, err := newUUID()
	if err != nil {
		cleanup()
		return fmt.Errorf("generate storage UUID: %w", err)
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)
	config := fmt.Sprintf(`[storage]
    uuid = %s
    name = %s
    createdAt = %s
    createdWith = %s
    updatedWith = %s
    formatVersion = %d
    initializedPath = %s
    lastKnownPath = %s

[indexing]
    checksum.enabled = true
`, uuid, filepath.Base(root.Absolute()), createdAt, storageVersion(), storageVersion(), storage.InitialSchemaVersion, root.Absolute(), root.Absolute())

	if err := os.WriteFile(layout.ConfigPath, []byte(config), 0o600); err != nil {
		cleanup()
		return fmt.Errorf("write config: %w", err)
	}
	configCreated = true
	if err := storage.TriggerFault(storage.FaultInitConfigPublished); err != nil {
		cleanup()
		return err
	}

	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		cleanup()
		return fmt.Errorf("create SQLite database: %w", err)
	}
	databaseCreated = true
	if err := storage.TriggerFault(storage.FaultInitDatabaseCreated); err != nil {
		_ = database.Close()
		cleanup()
		return err
	}
	if err := database.InitializeSchema(context.Background()); err != nil {
		_ = database.Close()
		cleanup()
		return fmt.Errorf("initialize SQLite schema: %w", err)
	}
	if err := database.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close SQLite database: %w", err)
	}

	return nil
}

func newUUID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	hexadecimal := hex.EncodeToString(bytes[:])
	return hexadecimal[0:8] + "-" + hexadecimal[8:12] + "-" + hexadecimal[12:16] + "-" + hexadecimal[16:20] + "-" + hexadecimal[20:], nil
}

func storageVersion() string {
	if Version == "" {
		return "0.0.1"
	}
	return Version
}
