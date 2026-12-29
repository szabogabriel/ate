package storage

import (
	"context"
	"database/sql"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func openTransactionDatabase(t *testing.T) *Database {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ate.db")
	database, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := database.InitializeSchema(ctx); err != nil {
		database.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestReadTransaction(t *testing.T) {
	database := openTransactionDatabase(t)
	ctx := context.Background()

	err := database.WithReadTransaction(ctx, func(conn *sql.Conn) error {
		var count int
		return conn.QueryRowContext(ctx, "SELECT count(*) FROM objects").Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestWriteRollback(t *testing.T) {
	database := openTransactionDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)

	xErr := errors.New("force rollback")
	err := database.WithWriteTransaction(ctx, func(tx *sql.Conn) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
			VALUES ('rollback.txt', 'rollback.txt', 'file', ?, 'active')
		`, now)
		if err != nil {
			return err
		}
		return xErr
	})
	if !errors.Is(err, xErr) {
		t.Fatalf("error = %v, want forced rollback", err)
	}

	var count int
	if err := database.SQL().QueryRowContext(ctx, "SELECT count(*) FROM objects WHERE root_relative_path = 'rollback.txt'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rolled-back row count = %d", count)
	}
}

func TestWriteCommit(t *testing.T) {
	database := openTransactionDatabase(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)

	if err := database.WithWriteTransaction(ctx, func(tx *sql.Conn) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
			VALUES ('committed.txt', 'committed.txt', 'file', ?, 'active')
		`, now)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := database.SQL().QueryRowContext(ctx, "SELECT count(*) FROM objects WHERE root_relative_path = 'committed.txt'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("committed row count = %d", count)
	}
}

func TestReadOnlyCannotBeginWriteTransaction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ate.db")
	writeDB, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDB.Close(); err != nil {
		t.Fatal(err)
	}

	readDB, err := OpenDatabase(path, DatabaseReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer readDB.Close()

	_, err = readDB.BeginWriteTransaction(context.Background())
	if err == nil {
		t.Fatal("read-only database began write transaction")
	}
	var txErr *TransactionError
	if !errors.As(err, &txErr) || txErr.Kind != TransactionErrorReadOnly {
		t.Fatalf("error = %v, want read-only transaction error", err)
	}
}

func TestConcurrentReaderAndWriter(t *testing.T) {
	database := openTransactionDatabase(t)
	ctx := context.Background()

	writeStarted := make(chan struct{})
	writeRelease := make(chan struct{})
	writeDone := make(chan error, 1)
	go func() {
		writeDone <- database.WithWriteTransaction(ctx, func(tx *sql.Conn) error {
			close(writeStarted)
			<-writeRelease
			_, err := tx.ExecContext(ctx, `
				INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
				VALUES ('concurrent.txt', 'concurrent.txt', 'file', ?, 'active')
			`, time.Now().UTC().Format(time.RFC3339))
			return err
		})
	}()

	<-writeStarted
	var count int
	if err := database.WithReadTransaction(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT count(*) FROM objects").Scan(&count)
	}); err != nil {
		t.Fatal(err)
	}
	close(writeRelease)
	if err := <-writeDone; err != nil {
		t.Fatal(err)
	}
}

func TestCompetingWriteTransaction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ate.db")
	first, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	second, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	defer second.Close()

	firstTx, err := first.BeginWriteTransaction(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer firstTx.Rollback(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err = second.BeginWriteTransaction(ctx)
	if err == nil {
		t.Fatal("second writer unexpectedly acquired reservation")
	}
	var txErr *TransactionError
	if !errors.As(err, &txErr) {
		t.Fatalf("error = %v, want transaction error", err)
	}
	if txErr.Kind != TransactionErrorLocked && txErr.Kind != TransactionErrorOther {
		t.Fatalf("competing writer error kind = %q", txErr.Kind)
	}
}

func TestProcessFileSystemConcurrency(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ate.db")
	database, err := OpenDatabase(path, DatabaseReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	ctx := context.Background()
	if err := database.InitializeSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := database.WithWriteTransaction(ctx, func(tx *sql.Conn) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO objects(root_relative_path, name, object_type, indexed_at, lifecycle_state)
			VALUES ('process_concurrent.txt', 'process_concurrent.txt', 'file', ?, 'active')
		`, time.Now().UTC().Format(time.RFC3339))
		return err
	}); err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(ctx, "sleep", "1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := database.WithReadTransaction(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT count(*) FROM objects").Scan(&count)
	}); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected 1 row, got %d", count)
	}

	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteJournalMode(t *testing.T) {
	database := openTransactionDatabase(t)
	var mode string
	if err := database.SQL().QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "delete" {
		t.Fatalf("journal mode=%q, want delete", mode)
	}
}

func TestKilledWriterStyleRollback(t *testing.T) {
	database := openTransactionDatabase(t)
	ctx := context.Background()
	tx, err := database.BeginWriteTransaction(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Conn().ExecContext(ctx, `INSERT INTO objects(root_relative_path,name,object_type,indexed_at,lifecycle_state) VALUES ('killed.txt','killed.txt','file',?,'active')`, time.Now().UTC().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM objects WHERE root_relative_path='killed.txt'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rolled-back killed-writer row count=%d", count)
	}
}
