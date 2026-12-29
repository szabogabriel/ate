package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// LocateMatch describes a ranked indexed match for a file outside the storage.
type LocateMatch struct {
	RootRelative string
	Absolute     string
	Score        int
	Reason       string
}

// LocateFile matches an external regular file against active indexed file records.
// Matching is ranked by checksum, basename, size, and modification time.
func LocateFile(ctx context.Context, root *Root, externalAbsolute string) ([]LocateMatch, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}

	absolute, err := filepath.Abs(externalAbsolute)
	if err != nil {
		return nil, fmt.Errorf("resolve external path: %w", err)
	}
	absolute = filepath.Clean(absolute)
	info, err := os.Lstat(absolute)
	if err != nil {
		return nil, fmt.Errorf("inspect external file %s: %w", absolute, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("external target may not be a symbolic link: %s", absolute)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("external target is not a regular file: %s", absolute)
	}

	layout, err := NewLayout(root)
	if err != nil {
		return nil, err
	}
	database, err := OpenDatabase(layout.DatabasePath, DatabaseReadOnly)
	if err != nil {
		return nil, fmt.Errorf("open storage database: %w", err)
	}
	defer database.Close()

	rows, err := database.SQL().QueryContext(ctx, `
		SELECT root_relative_path, name, size, mtime, checksum_sha256
		FROM objects
		WHERE lifecycle_state = 'active' AND object_type = 'file'
		ORDER BY root_relative_path
	`)
	if err != nil {
		return nil, fmt.Errorf("query indexed files: %w", err)
	}
	defer rows.Close()

	hash := HashFile(ctx, absolute)
	if hash.State != ChecksumValid {
		return nil, fmt.Errorf("hash external file %s: %s", absolute, hash.Error)
	}

	basename := filepath.Base(absolute)
	matches := make([]LocateMatch, 0)
	for rows.Next() {
		var rootRelative, name string
		var size sqlNullInt64
		var mtime sqlNullString
		var checksum sqlNullString
		if err := rows.Scan(&rootRelative, &name, &size, &mtime, &checksum); err != nil {
			return nil, fmt.Errorf("read indexed file: %w", err)
		}

		score := 0
		reasons := make([]string, 0, 4)
		nameMatches := name == basename
		if checksum.Valid && strings.EqualFold(checksum.String, hash.SHA256) {
			score += 100
			reasons = append(reasons, "checksum")
		}
		if nameMatches {
			score += 50
			reasons = append(reasons, "name")
		}
		if size.Valid && size.Int64 == hash.Size {
			score += 30
			reasons = append(reasons, "size")
		}
		if mtime.Valid {
			if parsed, parseErr := time.Parse(time.RFC3339Nano, mtime.String); parseErr == nil && parsed.Equal(info.ModTime().UTC()) {
				score += 20
				reasons = append(reasons, "mtime")
			}
		}
		if score == 0 {
			continue
		}

		matches = append(matches, LocateMatch{
			RootRelative: rootRelative,
			Absolute:     filepath.Join(root.Absolute(), filepath.FromSlash(rootRelative)),
			Score:        score,
			Reason:       strings.Join(reasons, "+"),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate indexed files: %w", err)
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		return matches[i].RootRelative < matches[j].RootRelative
	})
	if len(matches) > 0 {
		top := matches[0].Score
		filtered := matches[:0]
		for _, match := range matches {
			if match.Score == top {
				filtered = append(filtered, match)
			}
		}
		matches = filtered
	}
	return matches, nil
}

// sqlNullInt64 avoids adding a database dependency to CLI matching code.
type sqlNullInt64 struct {
	Int64 int64
	Valid bool
}

// sqlNullString avoids requiring database/sql caller types in public CLI code.
type sqlNullString struct {
	String string
	Valid  bool
}

func (n *sqlNullInt64) Scan(value interface{}) error {
	switch v := value.(type) {
	case int64:
		n.Int64, n.Valid = v, true
	case int:
		n.Int64, n.Valid = int64(v), true
	case nil:
		n.Valid = false
	default:
		return fmt.Errorf("invalid nullable integer: %T", value)
	}
	return nil
}

func (n *sqlNullString) Scan(value interface{}) error {
	switch v := value.(type) {
	case string:
		n.String, n.Valid = v, true
	case nil:
		n.Valid = false
	default:
		return fmt.Errorf("invalid nullable string: %T", value)
	}
	return nil
}
