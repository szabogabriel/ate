package tag

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/szabogabriel/ate/internal/storage"
)

type AssignmentResult struct {
	ObjectPaths []string
	TagCount    int
	Assignments int
}

// Assign validates every target and tag first, then creates tag definitions and
// assignments in one SQLite write transaction.
func Assign(ctx context.Context, root *storage.Root, workingDir string, tags []Tag, targets []string, recursive, autoload bool) (*AssignmentResult, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	if len(tags) == 0 {
		return nil, fmt.Errorf("tag list is empty")
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("at least one target is required")
	}

	layout, err := storage.NewLayout(root)
	if err != nil {
		return nil, err
	}
	ignoreEngine, err := storage.LoadIgnoreEngine(layout)
	if err != nil {
		return nil, fmt.Errorf("load ignore rules: %w", err)
	}

	objectPaths := map[string]struct{}{}
	for _, target := range targets {
		resolved, err := root.ResolveTarget(workingDir, target)
		if err != nil {
			return nil, fmt.Errorf("resolve target %s: %w", target, err)
		}
		info, err := os.Lstat(resolved.Absolute)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("target does not exist: %s", target)
			}
			return nil, fmt.Errorf("inspect target %s: %w", target, err)
		}

		ignored, err := ignoreEngine.IsIgnored(resolved.StorageRelative, info.IsDir())
		if err != nil {
			return nil, err
		}
		if ignored {
			return nil, fmt.Errorf("target is ignored: %s", target)
		}

		if recursive && info.IsDir() {
			traversal, err := storage.TraverseScope(root, workingDir, resolved.StorageRelative)
			if err != nil {
				return nil, fmt.Errorf("traverse target %s: %w", target, err)
			}
			if !traversal.Complete {
				return nil, fmt.Errorf("cannot tag recursively: traversal incomplete: %v", traversal.Failures)
			}
			for _, observed := range traversal.Objects {
				if !observed.Ignored {
					objectPaths[observed.StorageRelative] = struct{}{}
				}
			}
		} else {
			objectPaths[resolved.StorageRelative] = struct{}{}
		}
	}

	paths := make([]string, 0, len(objectPaths))
	for objectPath := range objectPaths {
		paths = append(paths, objectPath)
	}
	sort.Strings(paths)

	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer database.Close()

	objectIDs := make(map[string]int64, len(paths))
	if err := database.WithReadTransaction(ctx, func(conn *sql.Conn) error {
		for _, objectPath := range paths {
			var id int64
			var lifecycle string
			err := conn.QueryRowContext(ctx, `
				SELECT id, lifecycle_state FROM objects WHERE root_relative_path=?
				ORDER BY CASE lifecycle_state WHEN 'active' THEN 0 ELSE 1 END, id DESC LIMIT 1
			`, objectPath).Scan(&id, &lifecycle)
			if err == sql.ErrNoRows {
				if autoload {
					continue
				}
				return fmt.Errorf("target is not indexed: %s", objectPath)
			}
			if err != nil {
				return fmt.Errorf("resolve indexed target %s: %w", objectPath, err)
			}
			if lifecycle != "active" {
				return fmt.Errorf("target is not active: %s", objectPath)
			}
			objectIDs[objectPath] = id
		}
		return nil
	}); err != nil {
		return nil, err
	}

	if autoload {
		missing := []string{}
		for _, objectPath := range paths {
			if _, ok := objectIDs[objectPath]; !ok {
				missing = append(missing, objectPath)
			}
		}
		if len(missing) > 0 {
			for _, objectPath := range missing {
				absolute, err := filepath.Abs(filepath.Join(layout.RootDirectory, filepath.FromSlash(objectPath)))
				if err != nil {
					return nil, err
				}
				if _, err := os.Lstat(absolute); err != nil {
					return nil, fmt.Errorf("autoload target does not exist: %s", objectPath)
				}
			}
			for _, missingPath := range scopedAutoloadPaths(layout, missing) {
				reconciliation, err := storage.RunReconciliation(ctx, root, workingDir, missingPath, storage.ReconcileOptions{})
				if err != nil {
					return nil, fmt.Errorf("autoload reconciliation for %s: %w", missingPath, err)
				}
				if reconciliation.Plan == nil || !reconciliation.Plan.Complete {
					return nil, fmt.Errorf("autoload reconciliation incomplete for %s", missingPath)
				}
			}
			if err := database.WithReadTransaction(ctx, func(conn *sql.Conn) error {
				for _, objectPath := range missing {
					var id int64
					var lifecycle string
					if err := conn.QueryRowContext(ctx, `SELECT id, lifecycle_state FROM objects WHERE root_relative_path=? AND lifecycle_state='active' LIMIT 1`, objectPath).Scan(&id, &lifecycle); err != nil {
						return fmt.Errorf("autoload target is still unindexed: %s", objectPath)
					}
					objectIDs[objectPath] = id
				}
				return nil
			}); err != nil {
				return nil, err
			}
		}
	}

	createdAt := timeNowRFC3339()
	assignmentCount := 0
	if err := database.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		tagIDs := make(map[string]int64, len(tags))
		for _, requested := range tags {
			var id int64
			var err error
			if requested.Category == "" {
				err = conn.QueryRowContext(ctx, `SELECT id FROM tags WHERE category IS NULL AND value=? LIMIT 1`, requested.Value).Scan(&id)
			} else {
				err = conn.QueryRowContext(ctx, `SELECT id FROM tags WHERE category=? AND value=? LIMIT 1`, requested.Category, requested.Value).Scan(&id)
			}
			if err == sql.ErrNoRows {
				var result sql.Result
				if requested.Category == "" {
					result, err = conn.ExecContext(ctx, `INSERT INTO tags(category, value, created_at) VALUES (NULL, ?, ?)`, requested.Value, createdAt)
				} else {
					result, err = conn.ExecContext(ctx, `INSERT INTO tags(category, value, created_at) VALUES (?, ?, ?)`, requested.Category, requested.Value, createdAt)
				}
				if err != nil {
					return fmt.Errorf("create tag %s: %w", requested.String(), err)
				}
				id, err = result.LastInsertId()
				if err != nil {
					return fmt.Errorf("read created tag %s: %w", requested.String(), err)
				}
			} else if err != nil {
				return fmt.Errorf("resolve tag %s: %w", requested.String(), err)
			}
			tagIDs[requested.String()] = id
		}

		for _, objectPath := range paths {
			objectID, ok := objectIDs[objectPath]
			if !ok {
				return fmt.Errorf("target missing from validated batch: %s", objectPath)
			}
			for _, requested := range tags {
				result, err := conn.ExecContext(ctx, `
					INSERT OR IGNORE INTO assignments(object_id, tag_id, assigned_at) VALUES (?, ?, ?)
				`, objectID, tagIDs[requested.String()], createdAt)
				if err != nil {
					return fmt.Errorf("assign tag %s to %s: %w", requested.String(), objectPath, err)
				}
				if rows, err := result.RowsAffected(); err == nil && rows > 0 {
					assignmentCount++
				}
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &AssignmentResult{ObjectPaths: paths, TagCount: len(tags), Assignments: assignmentCount}, nil
}

type UntagResult struct {
	ObjectPaths []string
	TagCount    int
	Assignments int
}

// Unassign validates every target and tag first, then removes assignments in
// one write transaction. Tag definitions and user files are never deleted.
func Unassign(ctx context.Context, root *storage.Root, workingDir string, tags []Tag, targets []string, recursive bool) (*UntagResult, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	if len(tags) == 0 {
		return nil, fmt.Errorf("tag list is empty")
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("at least one target is required")
	}

	layout, err := storage.NewLayout(root)
	if err != nil {
		return nil, err
	}
	ignoreEngine, err := storage.LoadIgnoreEngine(layout)
	if err != nil {
		return nil, fmt.Errorf("load ignore rules: %w", err)
	}

	objectPaths := map[string]struct{}{}
	for _, target := range targets {
		resolved, err := root.ResolveTarget(workingDir, target)
		if err != nil {
			return nil, fmt.Errorf("resolve target %s: %w", target, err)
		}
		info, err := os.Lstat(resolved.Absolute)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("target does not exist: %s", target)
			}
			return nil, fmt.Errorf("inspect target %s: %w", target, err)
		}
		ignored, err := ignoreEngine.IsIgnored(resolved.StorageRelative, info.IsDir())
		if err != nil {
			return nil, err
		}
		if ignored {
			return nil, fmt.Errorf("target is ignored: %s", target)
		}

		if recursive && info.IsDir() {
			traversal, err := storage.TraverseScope(root, workingDir, resolved.StorageRelative)
			if err != nil {
				return nil, fmt.Errorf("traverse target %s: %w", target, err)
			}
			if !traversal.Complete {
				return nil, fmt.Errorf("cannot untag recursively: traversal incomplete: %v", traversal.Failures)
			}
			for _, observed := range traversal.Objects {
				if !observed.Ignored {
					objectPaths[observed.StorageRelative] = struct{}{}
				}
			}
		} else {
			objectPaths[resolved.StorageRelative] = struct{}{}
		}
	}

	paths := make([]string, 0, len(objectPaths))
	for objectPath := range objectPaths {
		paths = append(paths, objectPath)
	}
	sort.Strings(paths)

	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer database.Close()

	objectIDs := make(map[string]int64, len(paths))
	if err := database.WithReadTransaction(ctx, func(conn *sql.Conn) error {
		for _, objectPath := range paths {
			var id int64
			var lifecycle string
			if err := conn.QueryRowContext(ctx, `SELECT id, lifecycle_state FROM objects WHERE root_relative_path=? LIMIT 1`, objectPath).Scan(&id, &lifecycle); err != nil {
				if err == sql.ErrNoRows {
					return fmt.Errorf("target is not indexed: %s", objectPath)
				}
				return fmt.Errorf("resolve indexed target %s: %w", objectPath, err)
			}
			if lifecycle != "active" {
				return fmt.Errorf("target is not active: %s", objectPath)
			}
			objectIDs[objectPath] = id
		}
		return nil
	}); err != nil {
		return nil, err
	}

	removed := 0
	if err := database.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		for _, objectPath := range paths {
			for _, requested := range tags {
				var tagID int64
				var err error
				if requested.Category == "" {
					err = conn.QueryRowContext(ctx, `SELECT id FROM tags WHERE category IS NULL AND value=? LIMIT 1`, requested.Value).Scan(&tagID)
				} else {
					err = conn.QueryRowContext(ctx, `SELECT id FROM tags WHERE category=? AND value=? LIMIT 1`, requested.Category, requested.Value).Scan(&tagID)
				}
				if err == sql.ErrNoRows {
					continue
				}
				if err != nil {
					return fmt.Errorf("resolve tag %s: %w", requested.String(), err)
				}
				result, err := conn.ExecContext(ctx, `DELETE FROM assignments WHERE object_id=? AND tag_id=?`, objectIDs[objectPath], tagID)
				if err != nil {
					return fmt.Errorf("remove tag %s from %s: %w", requested.String(), objectPath, err)
				}
				if rows, err := result.RowsAffected(); err == nil && rows > 0 {
					removed++
				}
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &UntagResult{ObjectPaths: paths, TagCount: len(tags), Assignments: removed}, nil
}

func timeNowRFC3339() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.999999999Z07:00")
}

func scopedAutoloadPaths(layout *storage.Layout, missing []string) []string {
	paths := append([]string{}, missing...)
	sort.Strings(paths)
	result := []string{}
	for _, candidate := range paths {
		covered := false
		for _, existing := range result {
			if candidate == existing || strings.HasPrefix(candidate, strings.TrimSuffix(existing, "/")+"/") {
				covered = true
				break
			}
		}
		if covered {
			continue
		}
		result = append(result, candidate)
	}
	return result
}
