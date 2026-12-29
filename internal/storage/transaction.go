package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type TransactionKind string

const (
	TransactionRead  TransactionKind = "read"
	TransactionWrite TransactionKind = "write"
)

type TransactionErrorKind string

const (
	TransactionErrorOther       TransactionErrorKind = "other"
	TransactionErrorLocked      TransactionErrorKind = "locked"
	TransactionErrorReadOnly    TransactionErrorKind = "read-only"
	TransactionErrorDiskFull    TransactionErrorKind = "disk-full"
	TransactionErrorInterrupted TransactionErrorKind = "interrupted"
)

type TransactionError struct {
	Kind TransactionErrorKind
	Err  error
}

func (e *TransactionError) Error() string {
	return fmt.Sprintf("SQLite %s transaction error: %v", e.Kind, e.Err)
}

func (e *TransactionError) Unwrap() error {
	return e.Err
}

// Transaction is a manually managed SQLite transaction retained on one
// dedicated database connection until commit or rollback.
type Transaction struct {
	kind TransactionKind
	db   *sql.DB
	conn *sql.Conn
	done bool
}

func (d *Database) BeginReadTransaction(ctx context.Context) (*Transaction, error) {
	if d == nil || d.db == nil {
		return nil, &TransactionError{Kind: TransactionErrorOther, Err: fmt.Errorf("database is not open")}
	}
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, translateTransactionError(err)
	}
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
		_ = conn.Close()
		return nil, translateTransactionError(err)
	}
	return &Transaction{kind: TransactionRead, db: d.db, conn: conn}, nil
}

func (d *Database) BeginWriteTransaction(ctx context.Context) (*Transaction, error) {
	if d == nil || d.db == nil {
		return nil, &TransactionError{Kind: TransactionErrorOther, Err: fmt.Errorf("database is not open")}
	}
	if d.Mode != DatabaseReadWrite {
		return nil, &TransactionError{Kind: TransactionErrorReadOnly, Err: fmt.Errorf("database is read-only")}
	}

	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, translateTransactionError(err)
	}
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		_ = conn.Close()
		return nil, translateTransactionError(err)
	}
	return &Transaction{kind: TransactionWrite, db: d.db, conn: conn}, nil
}

func (tx *Transaction) Conn() *sql.Conn {
	if tx == nil {
		return nil
	}
	return tx.conn
}

func (tx *Transaction) Kind() TransactionKind {
	if tx == nil {
		return ""
	}
	return tx.kind
}

func (tx *Transaction) Commit(ctx context.Context) error {
	if tx == nil || tx.done {
		return &TransactionError{Kind: TransactionErrorOther, Err: fmt.Errorf("transaction is already closed")}
	}
	if tx.conn == nil {
		tx.done = true
		return &TransactionError{Kind: TransactionErrorOther, Err: fmt.Errorf("transaction connection is missing")}
	}
	_, err := tx.conn.ExecContext(ctx, "COMMIT")
	tx.done = true
	_ = tx.conn.Close()
	if err != nil {
		return translateTransactionError(err)
	}
	return nil
}

func (tx *Transaction) Rollback(ctx context.Context) error {
	if tx == nil || tx.done {
		return nil
	}
	if tx.conn == nil {
		tx.done = true
		return nil
	}
	_, err := tx.conn.ExecContext(ctx, "ROLLBACK")
	tx.done = true
	closeErr := tx.conn.Close()
	if err != nil {
		return translateTransactionError(err)
	}
	if closeErr != nil {
		return translateTransactionError(closeErr)
	}
	return nil
}

func translateTransactionError(err error) *TransactionError {
	if err == nil {
		return nil
	}
	text := strings.ToLower(err.Error())
	kind := TransactionErrorOther
	switch {
	case strings.Contains(text, "locked") || strings.Contains(text, "busy"):
		kind = TransactionErrorLocked
	case strings.Contains(text, "readonly") || strings.Contains(text, "read-only"):
		kind = TransactionErrorReadOnly
	case strings.Contains(text, "disk full") || strings.Contains(text, "disk is full") || strings.Contains(text, "no space"):
		kind = TransactionErrorDiskFull
	case strings.Contains(text, "interrupted"):
		kind = TransactionErrorInterrupted
	}
	return &TransactionError{Kind: kind, Err: err}
}

// WithReadTransaction runs a callback inside a read transaction.
func (d *Database) WithReadTransaction(ctx context.Context, fn func(*sql.Conn) error) error {
	tx, err := d.BeginReadTransaction(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := fn(tx.Conn()); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// WithWriteTransaction runs a callback inside an immediate write reservation.
func (d *Database) WithWriteTransaction(ctx context.Context, fn func(*sql.Conn) error) error {
	tx, err := d.BeginWriteTransaction(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := fn(tx.Conn()); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
