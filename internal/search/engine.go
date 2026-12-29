package search

import (
	"context"
	"database/sql"
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/szabogabriel/ate/internal/storage"
	appTag "github.com/szabogabriel/ate/internal/tag"
)

type SearchResult struct {
	ObjectID        int64
	RootRelative    string
	WorkingRelative string
	ObjectType      string
	LifecycleState  string
}

func Execute(ctx context.Context, root *storage.Root, workingDir string, query Query) ([]SearchResult, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	if err := ValidateQuery(query); err != nil {
		return nil, err
	}
	layout, err := storage.NewLayout(root)
	if err != nil {
		return nil, err
	}
	database, err := storage.OpenDatabase(layout.DatabasePath, storage.DatabaseReadOnly)
	if err != nil {
		return nil, err
	}
	defer database.Close()

	objectTags, err := loadObjectTags(ctx, database.SQL())
	if err != nil {
		return nil, err
	}
	scopeTypes, err := loadScopeTypes(ctx, database.SQL())
	if err != nil {
		return nil, err
	}

	states := []string{"active"}
	if query.IncludeDeleted {
		states = []string{"active", "deleted"}
	}
	if query.DeletedOnly {
		states = []string{"deleted"}
	}

	rows, err := database.SQL().QueryContext(ctx, `
		SELECT id, root_relative_path, name, object_type, lifecycle_state
		FROM objects
		WHERE lifecycle_state IN ('active','deleted','ignored')
		ORDER BY root_relative_path, id
	`)
	if err != nil {
		return nil, fmt.Errorf("search indexed objects: %w", err)
	}
	defer rows.Close()

	objects := []SearchResult{}
	for rows.Next() {
		var id int64
		var rootRelative, name, objectType, lifecycle string
		if err := rows.Scan(&id, &rootRelative, &name, &objectType, &lifecycle); err != nil {
			return nil, fmt.Errorf("scan search object: %w", err)
		}
		if !containsState(states, lifecycle) {
			continue
		}
		if query.ObjectType != "" && query.ObjectType != objectType {
			continue
		}
		if query.Scope != "" {
			if !scopeMatchesInMemory(scopeTypes, query.Scope, rootRelative) {
				continue
			}
		}
		if query.NamePattern != "" {
			matched, err := globMatchName(query.NamePattern, name)
			if err != nil {
				return nil, err
			}
			if !matched {
				continue
			}
		}

		positiveMatch := matchesPositiveTagMap(objectTags[id], query.PositiveTags, query.AnyMatch, query.IgnoreCase)
		if len(query.PositiveTags) > 0 && !positiveMatch {
			continue
		}
		if query.Untagged && len(objectTags[id]) != 0 {
			continue
		}
		if matchesExcludedTagMap(objectTags[id], query.ExcludedTags, query.IgnoreCase) {
			continue
		}

		workingRelative, err := root.WorkingRelative(workingDir, rootAbsolute(root, rootRelative))
		if err != nil {
			return nil, err
		}
		objects = append(objects, SearchResult{
			ObjectID:        id,
			RootRelative:    rootRelative,
			WorkingRelative: workingRelative,
			ObjectType:      objectType,
			LifecycleState:  lifecycle,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(objects, func(i, j int) bool {
		if objects[i].RootRelative == objects[j].RootRelative {
			if objects[i].LifecycleState == objects[j].LifecycleState {
				return objects[i].ObjectID < objects[j].ObjectID
			}
			return objects[i].LifecycleState < objects[j].LifecycleState
		}
		return objects[i].RootRelative < objects[j].RootRelative
	})
	return objects, nil
}

func rootAbsolute(root *storage.Root, rootRelative string) string {
	return filepath.Join(root.Absolute(), filepath.FromSlash(rootRelative))
}

func containsState(states []string, state string) bool {
	for _, stateValue := range states {
		if stateValue == state {
			return true
		}
	}
	return false
}

func globMatchName(pattern, name string) (bool, error) {
	matched, err := path.Match(pattern, name)
	if err != nil {
		return false, fmt.Errorf("invalid name pattern %q: %w", pattern, err)
	}
	return matched, nil
}

func matchesPositiveTags(ctx context.Context, database *sql.DB, objectID int64, tags []appTag.Tag, anyMatch, ignoreCase bool) (bool, error) {
	if len(tags) == 0 {
		return true, nil
	}
	for _, requested := range tags {
		matched, err := objectHasTag(ctx, database, objectID, requested, ignoreCase)
		if err != nil {
			return false, err
		}
		if matched && anyMatch {
			return true, nil
		}
		if !matched && !anyMatch {
			return false, nil
		}
	}
	return !anyMatch, nil
}

func matchesExcludedTags(ctx context.Context, database *sql.DB, objectID int64, tags []appTag.Tag, ignoreCase bool) (bool, error) {
	for _, requested := range tags {
		matched, err := objectHasTag(ctx, database, objectID, requested, ignoreCase)
		if err != nil {
			return false, err
		}
		if matched {
			return true, nil
		}
	}
	return false, nil
}

func objectHasTag(ctx context.Context, database *sql.DB, objectID int64, requested appTag.Tag, ignoreCase bool) (bool, error) {
	var count int
	var err error
	if ignoreCase {
		if requested.Category == "" {
			err = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments a JOIN tags t ON t.id=a.tag_id WHERE a.object_id=? AND t.category IS NULL AND LOWER(t.value)=LOWER(?)`, objectID, requested.Value).Scan(&count)
		} else {
			err = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments a JOIN tags t ON t.id=a.tag_id WHERE a.object_id=? AND LOWER(COALESCE(t.category,''))=LOWER(?) AND LOWER(t.value)=LOWER(?)`, objectID, requested.Category, requested.Value).Scan(&count)
		}
	} else if requested.Category == "" {
		err = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments a JOIN tags t ON t.id=a.tag_id WHERE a.object_id=? AND t.category IS NULL AND t.value=?`, objectID, requested.Value).Scan(&count)
	} else {
		err = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments a JOIN tags t ON t.id=a.tag_id WHERE a.object_id=? AND t.category=? AND t.value=?`, objectID, requested.Category, requested.Value).Scan(&count)
	}
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func isUntagged(ctx context.Context, database *sql.DB, objectID int64) (bool, error) {
	var count int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM assignments WHERE object_id=?`, objectID).Scan(&count); err != nil {
		return false, err
	}
	return count == 0, nil
}

func scopeMatches(ctx context.Context, database *sql.DB, scope, rootRelative string) (bool, error) {
	var objectType string
	err := database.QueryRowContext(ctx, `SELECT object_type FROM objects WHERE root_relative_path=? AND lifecycle_state IN ('active','deleted') LIMIT 1`, scope).Scan(&objectType)
	if err == sql.ErrNoRows {
		return rootRelative == scope || strings.HasPrefix(rootRelative, strings.TrimSuffix(scope, "/")+"/"), nil
	}
	if err != nil {
		return false, err
	}
	if objectType == "directory" {
		return rootRelative == scope || strings.HasPrefix(rootRelative, strings.TrimSuffix(scope, "/")+"/"), nil
	}
	return rootRelative == scope, nil
}

func loadObjectTags(ctx context.Context, database *sql.DB) (map[int64][]appTag.Tag, error) {
	rows, err := database.QueryContext(ctx, `SELECT a.object_id, COALESCE(t.category,''), t.value FROM assignments a JOIN tags t ON t.id=a.tag_id ORDER BY a.object_id, COALESCE(t.category,''), t.value`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[int64][]appTag.Tag{}
	for rows.Next() {
		var objectID int64
		var category, value string
		if err := rows.Scan(&objectID, &category, &value); err != nil {
			return nil, err
		}
		result[objectID] = append(result[objectID], appTag.Tag{Category: category, Value: value})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func loadScopeTypes(ctx context.Context, database *sql.DB) (map[string]string, error) {
	rows, err := database.QueryContext(ctx, `SELECT root_relative_path, object_type FROM objects WHERE lifecycle_state IN ('active','deleted')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var path, objectType string
		if err := rows.Scan(&path, &objectType); err != nil {
			return nil, err
		}
		result[path] = objectType
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func matchesPositiveTagMap(tags []appTag.Tag, requested []appTag.Tag, anyMatch, ignoreCase bool) bool {
	if len(requested) == 0 {
		return true
	}
	for _, wanted := range requested {
		matched := tagMapHas(tags, wanted, ignoreCase)
		if matched && anyMatch {
			return true
		}
		if !matched && !anyMatch {
			return false
		}
	}
	return !anyMatch
}

func matchesExcludedTagMap(tags []appTag.Tag, excluded []appTag.Tag, ignoreCase bool) bool {
	for _, wanted := range excluded {
		if tagMapHas(tags, wanted, ignoreCase) {
			return true
		}
	}
	return false
}

func tagMapHas(tags []appTag.Tag, wanted appTag.Tag, ignoreCase bool) bool {
	for _, actual := range tags {
		if wanted.Category == "" {
			if actual.Category != "" {
				continue
			}
		} else if ignoreCase {
			if !strings.EqualFold(actual.Category, wanted.Category) {
				continue
			}
		} else if actual.Category != wanted.Category {
			continue
		}
		if ignoreCase {
			if strings.EqualFold(actual.Value, wanted.Value) {
				return true
			}
		} else if actual.Value == wanted.Value {
			return true
		}
	}
	return false
}

func EscapeText(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch r {
		case '\n':
			builder.WriteString("\\n")
		case '\r':
			builder.WriteString("\\r")
		case '\t':
			builder.WriteString("\\t")
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&builder, "\\x%02x", r)
			} else {
				builder.WriteRune(r)
			}
		}
	}
	return builder.String()
}

func scopeMatchesInMemory(scopeTypes map[string]string, scope, rootRelative string) bool {
	objectType, exists := scopeTypes[scope]
	if exists && objectType == "directory" {
		return rootRelative == scope || strings.HasPrefix(rootRelative, strings.TrimSuffix(scope, "/")+"/")
	}
	if exists {
		return rootRelative == scope
	}
	return rootRelative == scope || strings.HasPrefix(rootRelative, strings.TrimSuffix(scope, "/")+"/")
}
