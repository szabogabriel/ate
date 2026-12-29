package storage

import (
	"context"
	"errors"
	"testing"
)

func TestMigrationFaultLeavesNoAppliedMigration(t *testing.T) {
	database := openInitializedDatabase(t)
	SetFaultHook(func(point FaultPoint) error {
		if point == FaultMigrationBeforeApply {
			return errors.New("forced migration failure")
		}
		return nil
	})
	t.Cleanup(func() { SetFaultHook(nil) })

	migration := Migration{Version: 2, Description: "faulted migration", Statements: []string{"CREATE TABLE should_not_exist (id INTEGER)"}}
	if err := database.ApplyMigration(context.Background(), migration); err == nil {
		t.Fatal("migration fault was not reported")
	}
	var count int
	if err := database.SQL().QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='should_not_exist'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("faulted migration created schema")
	}
}

func TestTransactionErrorKinds(t *testing.T) {
	for _, tc := range []struct {
		errorText string
		kind      TransactionErrorKind
	}{
		{"database is locked", TransactionErrorLocked},
		{"attempt to write a readonly database", TransactionErrorReadOnly},
		{"database or disk is full", TransactionErrorDiskFull},
		{"operation was interrupted", TransactionErrorInterrupted},
	} {
		translated := translateTransactionError(errors.New(tc.errorText))
		if translated.Kind != tc.kind {
			t.Fatalf("%q kind=%q, want %q", tc.errorText, translated.Kind, tc.kind)
		}
	}
}
