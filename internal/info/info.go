package info

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	appconfig "github.com/szabogabriel/ate/internal/config"
	"github.com/szabogabriel/ate/internal/storage"
)

// StorageInfo is a deterministic summary of stored metadata and database counts.
type StorageInfo struct {
	Config          *appconfig.Config
	Root            string
	DatabaseSize    int64
	LastIndexing    string
	ObjectCounts    map[string]int
	TaggedActive    int
	UntaggedActive  int
	TagCount        int
	AssignmentCount int
}

// CollectInfo reads config and database statistics without scanning the tree.
func CollectInfo(ctx context.Context, root *storage.Root, layout *storage.Layout) (*StorageInfo, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	if layout == nil {
		return nil, fmt.Errorf("storage layout is nil")
	}

	config, err := appconfig.ReadConfig(layout.ConfigPath)
	if err != nil {
		return nil, err
	}

	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadOnly)
	if err != nil {
		return nil, fmt.Errorf("open database read-only: %w", err)
	}
	defer database.Close()

	history, err := database.SchemaHistory(ctx)
	if err != nil {
		return nil, fmt.Errorf("read schema history: %w", err)
	}
	compatibility, err := storage.CheckFormatCompatibility(config.Storage.FormatVersion, history)
	if err != nil {
		return nil, err
	}
	if !compatibility.MutationAllowed() {
		return nil, fmt.Errorf("storage format compatibility: %s: %s", compatibility.Status, compatibility.Reason)
	}

	info := &StorageInfo{
		Config:       config,
		Root:         root.Absolute(),
		ObjectCounts: map[string]int{},
	}

	if err := database.WithReadTransaction(ctx, func(conn *sql.Conn) error {
		return collectInfoRows(ctx, conn, info)
	}); err != nil {
		return nil, err
	}

	stat, err := os.Stat(layout.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("inspect database size: %w", err)
	}
	info.DatabaseSize = stat.Size()
	return info, nil
}

func collectInfoRows(ctx context.Context, conn *sql.Conn, info *StorageInfo) error {
	rows, err := conn.QueryContext(ctx, `
		SELECT object_type, lifecycle_state, COUNT(*)
		FROM objects
		GROUP BY object_type, lifecycle_state
		ORDER BY lifecycle_state, object_type
	`)
	if err != nil {
		return fmt.Errorf("count objects: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var objectType, lifecycleState string
		var count int
		if err := rows.Scan(&objectType, &lifecycleState, &count); err != nil {
			return fmt.Errorf("scan object count: %w", err)
		}
		info.ObjectCounts[lifecycleState+"_"+objectType] = count
		info.ObjectCounts["total"] += count
		info.ObjectCounts[lifecycleState] += count
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate object counts: %w", err)
	}

	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM objects o
		WHERE o.lifecycle_state = 'active'
		AND EXISTS (SELECT 1 FROM assignments a WHERE a.object_id = o.id)
	`).Scan(&info.TaggedActive); err != nil {
		return fmt.Errorf("count tagged active objects: %w", err)
	}
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM objects o
		WHERE o.lifecycle_state = 'active'
		AND NOT EXISTS (SELECT 1 FROM assignments a WHERE a.object_id = o.id)
	`).Scan(&info.UntaggedActive); err != nil {
		return fmt.Errorf("count untagged active objects: %w", err)
	}
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM tags`).Scan(&info.TagCount); err != nil {
		return fmt.Errorf("count tags: %w", err)
	}
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments`).Scan(&info.AssignmentCount); err != nil {
		return fmt.Errorf("count assignments: %w", err)
	}
	if err := conn.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(indexed_at), '') FROM objects
	`).Scan(&info.LastIndexing); err != nil {
		return fmt.Errorf("read last indexing state: %w", err)
	}
	return nil
}
