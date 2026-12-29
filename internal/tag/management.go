package tag

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"github.com/szabogabriel/ate/internal/storage"
)

type TagInfo struct {
	Category    string
	Value       string
	Assignments int
}

func (t TagInfo) String() string {
	if t.Category != "" {
		return t.Category + ":" + t.Value
	}
	return t.Value
}

func openTagDatabase(ctx context.Context, root *storage.Root) (*storage.Database, error) {
	layout, err := storage.NewLayout(root)
	if err != nil {
		return nil, err
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadWrite)
	if err != nil {
		return nil, err
	}
	return database, nil
}

func ListGlobal(ctx context.Context, root *storage.Root) ([]TagInfo, error) {
	layout, err := storage.NewLayout(root)
	if err != nil {
		return nil, err
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadOnly)
	if err != nil {
		return nil, err
	}
	defer database.Close()
	rows, err := database.SQL().QueryContext(ctx, `
		SELECT COALESCE(t.category, ''), t.value, COUNT(a.tag_id)
		FROM tags t
		LEFT JOIN assignments a ON a.tag_id=t.id
		GROUP BY t.id, t.category, t.value
		ORDER BY COALESCE(t.category, ''), t.value
	`)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()
	result := []TagInfo{}
	for rows.Next() {
		var info TagInfo
		if err := rows.Scan(&info.Category, &info.Value, &info.Assignments); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		result = append(result, info)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func ListForObject(ctx context.Context, root *storage.Root, objectPath string) ([]TagInfo, error) {
	layout, err := storage.NewLayout(root)
	if err != nil {
		return nil, err
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadOnly)
	if err != nil {
		return nil, err
	}
	defer database.Close()
	rows, err := database.SQL().QueryContext(ctx, `
		SELECT COALESCE(t.category, ''), t.value, 1
		FROM objects o
		JOIN assignments a ON a.object_id=o.id
		JOIN tags t ON t.id=a.tag_id
		WHERE o.root_relative_path=? AND o.lifecycle_state='active'
		ORDER BY COALESCE(t.category, ''), t.value
	`, objectPath)
	if err != nil {
		return nil, fmt.Errorf("list object tags: %w", err)
	}
	defer rows.Close()
	result := []TagInfo{}
	for rows.Next() {
		var info TagInfo
		if err := rows.Scan(&info.Category, &info.Value, &info.Assignments); err != nil {
			return nil, fmt.Errorf("scan object tag: %w", err)
		}
		result = append(result, info)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		var exists int
		if err := database.SQL().QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE root_relative_path=? AND lifecycle_state='active'`, objectPath).Scan(&exists); err != nil {
			return nil, err
		}
		if exists == 0 {
			return nil, fmt.Errorf("target is not indexed or is not active: %s", objectPath)
		}
	}
	return result, nil
}

func findTagID(ctx context.Context, conn *sql.Conn, requested Tag) (int64, error) {
	var id int64
	var err error
	if requested.Category == "" {
		err = conn.QueryRowContext(ctx, `SELECT id FROM tags WHERE category IS NULL AND value=? LIMIT 1`, requested.Value).Scan(&id)
	} else {
		err = conn.QueryRowContext(ctx, `SELECT id FROM tags WHERE category=? AND value=? LIMIT 1`, requested.Category, requested.Value).Scan(&id)
	}
	if err == sql.ErrNoRows {
		return 0, sql.ErrNoRows
	}
	return id, err
}

func Rename(ctx context.Context, root *storage.Root, oldTag, newTag Tag, merge bool) error {
	if oldTag == newTag {
		return nil
	}
	database, err := openTagDatabase(ctx, root)
	if err != nil {
		return err
	}
	defer database.Close()
	return database.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		oldID, err := findTagID(ctx, conn, oldTag)
		if err == sql.ErrNoRows {
			return fmt.Errorf("tag does not exist: %s", oldTag.String())
		}
		if err != nil {
			return err
		}
		newID, err := findTagID(ctx, conn, newTag)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if err == nil {
			if !merge {
				return fmt.Errorf("rename collision: %s already exists", newTag.String())
			}
			rows, err := conn.QueryContext(ctx, `SELECT object_id FROM assignments WHERE tag_id=?`, oldID)
			if err != nil {
				return err
			}
			objectIDs := []int64{}
			for rows.Next() {
				var objectID int64
				if err := rows.Scan(&objectID); err != nil {
					rows.Close()
					return err
				}
				objectIDs = append(objectIDs, objectID)
			}
			if err := rows.Close(); err != nil {
				return err
			}
			sort.Slice(objectIDs, func(i, j int) bool { return objectIDs[i] < objectIDs[j] })
			for _, objectID := range objectIDs {
				if _, err := conn.ExecContext(ctx, `INSERT OR IGNORE INTO assignments(object_id, tag_id, assigned_at) VALUES (?, ?, ?)`, objectID, newID, timeNowRFC3339()); err != nil {
					return err
				}
			}
			if _, err := conn.ExecContext(ctx, `DELETE FROM assignments WHERE tag_id=?`, oldID); err != nil {
				return err
			}
			if _, err := conn.ExecContext(ctx, `DELETE FROM tags WHERE id=?`, oldID); err != nil {
				return err
			}
			return nil
		}
		if _, err := conn.ExecContext(ctx, `UPDATE tags SET category=?, value=? WHERE id=?`, categoryOrNil(newTag), newTag.Value, oldID); err != nil {
			return fmt.Errorf("rename tag: %w", err)
		}
		return nil
	})
}

func categoryOrNil(tag Tag) interface{} {
	if tag.Category == "" {
		return nil
	}
	return tag.Category
}

func Delete(ctx context.Context, root *storage.Root, target Tag) error {
	database, err := openTagDatabase(ctx, root)
	if err != nil {
		return err
	}
	defer database.Close()
	return database.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		tagID, err := findTagID(ctx, conn, target)
		if err == sql.ErrNoRows {
			return fmt.Errorf("tag does not exist: %s", target.String())
		}
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `DELETE FROM assignments WHERE tag_id=?`, tagID); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `DELETE FROM tags WHERE id=?`, tagID); err != nil {
			return err
		}
		return nil
	})
}
