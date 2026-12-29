package storage

import (
	"context"
	"database/sql"
	"fmt"
)

type PruneResult struct {
	ObjectsDeleted     int64
	AssignmentsRemoved int64
	DeletedPaths       []string
}

// PruneDeletedHistory removes only deleted object metadata and assignments.
// Dry-run performs a read-only count and never changes database state.
func PruneDeletedHistory(ctx context.Context, root *Root, dryRun bool) (*PruneResult, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	layout, err := NewLayout(root)
	if err != nil {
		return nil, err
	}
	mode := DatabaseReadWrite
	if dryRun {
		mode = DatabaseReadOnly
	}
	database, err := OpenDatabase(layout.DatabasePath, mode)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer database.Close()

	result := &PruneResult{DeletedPaths: []string{}}
	rows, err := database.SQL().QueryContext(ctx, `
		SELECT id, root_relative_path
		FROM objects
		WHERE lifecycle_state='deleted'
		ORDER BY root_relative_path, id
	`)
	if err != nil {
		return nil, fmt.Errorf("list deleted objects: %w", err)
	}
	defer rows.Close()
	deletedIDs := []int64{}
	for rows.Next() {
		var id int64
		var objectPath string
		if err := rows.Scan(&id, &objectPath); err != nil {
			return nil, fmt.Errorf("scan deleted object: %w", err)
		}
		deletedIDs = append(deletedIDs, id)
		result.DeletedPaths = append(result.DeletedPaths, objectPath)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate deleted objects: %w", err)
	}
	rows.Close()

	if len(deletedIDs) == 0 {
		return result, nil
	}
	placeholders := make([]string, len(deletedIDs))
	args := make([]interface{}, len(deletedIDs))
	for i, id := range deletedIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	var countAssignments int64
	assignmentQuery := `SELECT COUNT(*) FROM assignments WHERE object_id IN (` + joinPlaceholders(placeholders) + `)`
	if err := database.SQL().QueryRowContext(ctx, assignmentQuery, args...).Scan(&countAssignments); err != nil {
		return nil, fmt.Errorf("count deleted assignments: %w", err)
	}
	result.AssignmentsRemoved = countAssignments
	result.ObjectsDeleted = int64(len(deletedIDs))

	if dryRun {
		return result, nil
	}
	if err := database.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		deleteAssignments := `DELETE FROM assignments WHERE object_id IN (` + joinPlaceholders(placeholders) + `)`
		if _, err := conn.ExecContext(ctx, deleteAssignments, args...); err != nil {
			return fmt.Errorf("remove deleted assignments: %w", err)
		}
		deleteObjects := `DELETE FROM objects WHERE lifecycle_state='deleted' AND id IN (` + joinPlaceholders(placeholders) + `)`
		if _, err := conn.ExecContext(ctx, deleteObjects, args...); err != nil {
			return fmt.Errorf("remove deleted objects: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return result, nil
}

func joinPlaceholders(placeholders []string) string {
	joined := ""
	for i, placeholder := range placeholders {
		if i > 0 {
			joined += ","
		}
		joined += placeholder
	}
	return joined
}
