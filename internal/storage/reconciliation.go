package storage

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"
)

type ReconcileAction string

const (
	ActionCreate     ReconcileAction = "create"
	ActionUpdate     ReconcileAction = "update"
	ActionMove       ReconcileAction = "move"
	ActionIgnore     ReconcileAction = "ignore"
	ActionReactivate ReconcileAction = "reactivate"
	ActionDelete     ReconcileAction = "delete"
)

type StoredObject struct {
	ID             int64
	Path           string
	Name           string
	Type           string
	Size           int64
	ModTime        string
	ChangeTime     string
	Checksum       string
	FilesystemHint string
	Lifecycle      string
}

type ReconcileItem struct {
	Action   ReconcileAction
	Path     string
	ObjectID int64
	Observed *ObservedObject
	Reason   string
}

type ReconcilePlan struct {
	Items       []ReconcileItem
	Ambiguities []string
	Complete    bool
}

func (p *ReconcilePlan) Sort() {
	sort.Slice(p.Items, func(i, j int) bool {
		if p.Items[i].Path == p.Items[j].Path {
			if p.Items[i].Action == ActionDelete && p.Items[j].Action == ActionCreate {
				return true
			}
			if p.Items[i].Action == ActionCreate && p.Items[j].Action == ActionDelete {
				return false
			}
			if p.Items[i].ObjectID == p.Items[j].ObjectID {
				return p.Items[i].Action < p.Items[j].Action
			}
			return p.Items[i].ObjectID < p.Items[j].ObjectID
		}
		return p.Items[i].Path < p.Items[j].Path
	})
	sort.Strings(p.Ambiguities)
}

func (d *Database) StoredActiveObjects(ctx context.Context) ([]StoredObject, error) {
	if d == nil || d.db == nil {
		return nil, fmt.Errorf("database is not open")
	}
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, root_relative_path, name, object_type, COALESCE(size, 0),
		       COALESCE(mtime, ''), COALESCE(ctime, ''),
		       COALESCE(checksum_sha256, ''), COALESCE(filesystem_hint, ''), lifecycle_state
		FROM objects
		WHERE lifecycle_state IN ('active', 'ignored')
		ORDER BY root_relative_path, id
	`)
	if err != nil {
		return nil, fmt.Errorf("read active objects: %w", err)
	}
	defer rows.Close()
	objects := []StoredObject{}
	for rows.Next() {
		var object StoredObject
		if err := rows.Scan(&object.ID, &object.Path, &object.Name, &object.Type, &object.Size,
			&object.ModTime, &object.ChangeTime, &object.Checksum, &object.FilesystemHint, &object.Lifecycle); err != nil {
			return nil, fmt.Errorf("scan active object: %w", err)
		}
		objects = append(objects, object)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active objects: %w", err)
	}
	return objects, nil
}

func BuildReconcilePlan(result *TraversalResult, stored []StoredObject, scope string) *ReconcilePlan {
	plan := &ReconcilePlan{Complete: result != nil && result.Complete}
	if result == nil {
		plan.Complete = false
		plan.Ambiguities = append(plan.Ambiguities, "traversal result is missing")
		plan.Sort()
		return plan
	}
	if !result.Complete {
		plan.Ambiguities = append(plan.Ambiguities, "traversal incomplete; uncertain absence excluded")
	}

	storedByPath := map[string]StoredObject{}
	storedInScope := []StoredObject{}
	for _, object := range stored {
		storedByPath[object.Path] = object
		if inScope(object.Path, scope) {
			storedInScope = append(storedInScope, object)
		}
	}

	observedPaths := map[string]ObservedObject{}
	for _, observed := range result.Objects {
		observedPaths[observed.StorageRelative] = observed
		if existing, ok := storedByPath[observed.StorageRelative]; ok {
			identityChanged := existing.Type == observed.Type && existing.FilesystemHint != "" && observed.FilesystemHint != "" && existing.FilesystemHint != observed.FilesystemHint
			if existing.Type != observed.Type || identityChanged {
				plan.Items = append(plan.Items,
					ReconcileItem{Action: ActionDelete, ObjectID: existing.ID, Path: observed.StorageRelative, Reason: "object identity changed; old identity and tags not transferred"},
					ReconcileItem{Action: ActionCreate, Path: observed.StorageRelative, Observed: &observed, Reason: "new object identity"},
				)
				if identityChanged {
					plan.Ambiguities = append(plan.Ambiguities, "same-path identity changed for "+observed.StorageRelative+"; old tags not transferred")
				}
				continue
			}
			if observed.Ignored {
				if existing.Lifecycle == "active" {
					plan.Items = append(plan.Items, ReconcileItem{Action: ActionIgnore, ObjectID: existing.ID, Path: observed.StorageRelative, Observed: &observed, Reason: "now excluded by ignore rules"})
				}
				continue
			}
			if existing.Lifecycle == "ignored" {
				plan.Items = append(plan.Items, ReconcileItem{Action: ActionReactivate, ObjectID: existing.ID, Path: observed.StorageRelative, Observed: &observed, Reason: "ignore rule removed and object identity retained"})
				continue
			}
			if !storedObjectMatchesObserved(existing, observed) {
				plan.Items = append(plan.Items, ReconcileItem{Action: ActionUpdate, ObjectID: existing.ID, Path: observed.StorageRelative, Observed: &observed, Reason: "same path and type preserves identity"})
			}
		}
	}

	if result.Complete {
		matchedMoveIDs := map[int64]bool{}
		usedStoredIDs := map[int64]bool{}
		ambiguousStoredIDs := map[int64]bool{}
		candidateUsage := map[int64]int{}
		candidateForObserved := map[string][]StoredObject{}

		missingByIdentity := map[string][]StoredObject{}
		for _, missing := range storedInScope {
			if missing.Lifecycle != "active" || missing.FilesystemHint == "" {
				continue
			}
			if _, present := observedPaths[missing.Path]; present {
				continue
			}
			key := missing.Type + "\x00" + missing.FilesystemHint
			missingByIdentity[key] = append(missingByIdentity[key], missing)
		}
		for _, observed := range result.Objects {
			if _, exists := storedByPath[observed.StorageRelative]; exists {
				continue
			}
			candidates := []StoredObject{}
			if observed.FilesystemHint != "" {
				key := observed.Type + "\x00" + observed.FilesystemHint
				candidates = append(candidates, missingByIdentity[key]...)
			}
			candidateForObserved[observed.StorageRelative] = candidates
			if len(candidates) == 1 {
				candidateUsage[candidates[0].ID]++
			}
		}
		for _, observed := range result.Objects {
			if _, exists := storedByPath[observed.StorageRelative]; exists {
				continue
			}
			candidates := candidateForObserved[observed.StorageRelative]
			if len(candidates) == 1 {
				candidate := candidates[0]
				if candidateUsage[candidate.ID] != 1 || usedStoredIDs[candidate.ID] {
					ambiguousStoredIDs[candidate.ID] = true
					plan.Ambiguities = append(plan.Ambiguities, "ambiguous move identity "+candidate.Path+"; tags not transferred")
					plan.Items = append(plan.Items, ReconcileItem{Action: ActionCreate, Path: observed.StorageRelative, Observed: &observed, Reason: "ambiguous identity; new object without inherited tags"})
					continue
				}
				usedStoredIDs[candidate.ID] = true
				matchedMoveIDs[candidate.ID] = true
				plan.Items = append(plan.Items, ReconcileItem{Action: ActionMove, ObjectID: candidate.ID, Path: observed.StorageRelative, Observed: &observed, Reason: "unique stable filesystem identity"})
				continue
			}
			if len(candidates) > 1 {
				plan.Ambiguities = append(plan.Ambiguities, "ambiguous move for "+observed.StorageRelative+"; tags not transferred")
				for _, candidate := range candidates {
					ambiguousStoredIDs[candidate.ID] = true
				}
			}
			plan.Items = append(plan.Items, ReconcileItem{Action: ActionCreate, Path: observed.StorageRelative, Observed: &observed, Reason: "new object; identity not inherited from content"})
		}

		for _, missing := range storedInScope {
			if missing.Lifecycle != "active" || ambiguousStoredIDs[missing.ID] {
				continue
			}
			if _, present := observedPaths[missing.Path]; present {
				continue
			}
			if !matchedMoveIDs[missing.ID] {
				plan.Items = append(plan.Items, ReconcileItem{Action: ActionDelete, ObjectID: missing.ID, Path: missing.Path, Reason: "confirmed missing in complete scope"})
			}
		}
	}

	plan.Sort()
	return plan
}

func inScope(relativePath, scope string) bool {
	if scope == "" || scope == "." {
		return true
	}
	scope = strings.TrimSuffix(strings.TrimPrefix(scope, "./"), "/")
	return relativePath == scope || strings.HasPrefix(relativePath, scope+"/")
}

func ApplyReconcilePlan(ctx context.Context, database *Database, plan *ReconcilePlan) error {
	return ApplyReconcilePlanWithProgress(ctx, database, plan, nil)
}

func ApplyReconcilePlanWithProgress(ctx context.Context, database *Database, plan *ReconcilePlan, progress func(ReconcileProgress)) error {
	if database == nil || database.db == nil {
		return fmt.Errorf("database is not open")
	}
	if plan == nil {
		return fmt.Errorf("reconciliation plan is nil")
	}
	// Partial plans may apply confirmed creates and updates; deletion inference is absent.
	return database.WithWriteTransaction(ctx, func(conn *sql.Conn) error {
		now := time.Now().UTC().Format(time.RFC3339Nano)
		resolver, err := newTechnicalTagResolver(ctx, conn)
		if err != nil {
			return err
		}
		defer resolver.Close()

		current := 0
		total := len(plan.Items)
		lastReport := time.Now().Add(-time.Second)
		for _, item := range plan.Items {
			if !plan.Complete && item.Action == ActionDelete {
				continue
			}
			switch item.Action {
			case ActionCreate:
				if item.Observed == nil {
					return fmt.Errorf("create action has no observation")
				}
				lifecycle := "active"
				if item.Observed.Ignored {
					lifecycle = "ignored"
				}
				insertResult, err := conn.ExecContext(ctx, `
					INSERT INTO objects(root_relative_path, name, object_type, size, mtime, ctime,
						checksum_sha256, filesystem_hint, indexed_at, lifecycle_state, deleted_at)
					VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, NULL)
				`, item.Path, item.Name(), item.Observed.Type, item.Observed.Size,
					item.Observed.ModTime, item.Observed.ChangeTime, item.Observed.Checksum, item.Observed.FilesystemHint, now, lifecycle)
				if err != nil {
					return fmt.Errorf("create object %s: %w", item.Path, err)
				}
				if lifecycle == "active" {
					objectID, err := insertResult.LastInsertId()
					if err != nil {
						return fmt.Errorf("read created object id %s: %w", item.Path, err)
					}
					if err := applyTechnicalTags(ctx, conn, resolver, objectID, item.Observed, now); err != nil {
						return err
					}
				}
			case ActionUpdate:
				if item.Observed == nil {
					return fmt.Errorf("update action has no observation")
				}
				_, err := conn.ExecContext(ctx, `
					UPDATE objects SET size=?, mtime=?, ctime=?, checksum_sha256=NULLIF(?, ''), filesystem_hint=?, lifecycle_state='active', deleted_at=NULL
					WHERE id=? AND lifecycle_state='active'
				`, item.Observed.Size, item.Observed.ModTime, item.Observed.ChangeTime, item.Observed.Checksum, item.Observed.FilesystemHint, item.ObjectID)
				if err != nil {
					return fmt.Errorf("update object %s: %w", item.Path, err)
				}
				if item.Observed.Checksum != "" {
					if err := refreshTechnicalTags(ctx, conn, resolver, item.ObjectID, item.Observed, now); err != nil {
						return err
					}
				}
			case ActionMove:
				if item.Observed == nil {
					return fmt.Errorf("move action has no observation")
				}
				_, err := conn.ExecContext(ctx, `
					UPDATE objects SET root_relative_path=?, name=?, size=?, mtime=?, ctime=?, checksum_sha256=NULLIF(?, ''), filesystem_hint=?, lifecycle_state='active', deleted_at=NULL
					WHERE id=? AND lifecycle_state='active'
				`, item.Path, item.Name(), item.Observed.Size, item.Observed.ModTime, item.Observed.ChangeTime, item.Observed.Checksum, item.Observed.FilesystemHint, item.ObjectID)
				if err != nil {
					return fmt.Errorf("move object %s: %w", item.Path, err)
				}
				if err := refreshTechnicalTags(ctx, conn, resolver, item.ObjectID, item.Observed, now); err != nil {
					return err
				}
			case ActionDelete:
				_, err := conn.ExecContext(ctx, `
					UPDATE objects SET lifecycle_state='deleted', deleted_at=? WHERE id=? AND lifecycle_state='active'
				`, now, item.ObjectID)
				if err != nil {
					return fmt.Errorf("delete object %s: %w", item.Path, err)
				}
			case ActionIgnore:
				_, err := conn.ExecContext(ctx, `
					UPDATE objects SET lifecycle_state='ignored', deleted_at=NULL, size=?, mtime=?, ctime=?, filesystem_hint=?
					WHERE id=? AND lifecycle_state='active'
				`, item.Observed.Size, item.Observed.ModTime, item.Observed.ChangeTime, item.Observed.FilesystemHint, item.ObjectID)
				if err != nil {
					return fmt.Errorf("ignore object %s: %w", item.Path, err)
				}
			case ActionReactivate:
				_, err := conn.ExecContext(ctx, `
					UPDATE objects SET lifecycle_state='active', deleted_at=NULL, size=?, mtime=?, ctime=?, filesystem_hint=?
					WHERE id=? AND lifecycle_state='ignored'
				`, item.Observed.Size, item.Observed.ModTime, item.Observed.ChangeTime, item.Observed.FilesystemHint, item.ObjectID)
				if err != nil {
					return fmt.Errorf("reactivate object %s: %w", item.Path, err)
				}
				if err := refreshTechnicalTags(ctx, conn, resolver, item.ObjectID, item.Observed, now); err != nil {
					return err
				}
			}
			current++
			if progress != nil {
				nowReport := time.Now()
				if nowReport.Sub(lastReport) >= 100*time.Millisecond || current == total {
					progress(ReconcileProgress{Stage: ReconcileProgressWriting, Current: current, Total: total, Path: item.Path, Action: item.Action})
					lastReport = nowReport
				}
			}
		}
		if progress != nil && len(plan.Items) > 0 {
			progress(ReconcileProgress{Stage: ReconcileProgressCommitting, Current: total, Total: total})
		}
		return nil
	})
}

func (i ReconcileItem) Name() string {
	if i.Observed == nil {
		return i.Path
	}
	parts := strings.Split(strings.Trim(i.Path, "/"), "/")
	return parts[len(parts)-1]
}

type technicalTagResolver struct {
	selectTag *sql.Stmt
	insertTag *sql.Stmt
	assignTag *sql.Stmt
	ids       map[string]int64
}

func newTechnicalTagResolver(ctx context.Context, conn *sql.Conn) (*technicalTagResolver, error) {
	selectTag, err := conn.PrepareContext(ctx, `SELECT id FROM tags WHERE category=? AND value=? LIMIT 1`)
	if err != nil {
		return nil, fmt.Errorf("prepare technical tag lookup: %w", err)
	}
	insertTag, err := conn.PrepareContext(ctx, `INSERT INTO tags(category, value, created_at) VALUES (?, ?, ?)`)
	if err != nil {
		selectTag.Close()
		return nil, fmt.Errorf("prepare technical tag insert: %w", err)
	}
	assignTag, err := conn.PrepareContext(ctx, `INSERT OR IGNORE INTO assignments(object_id, tag_id, assigned_at) VALUES (?, ?, ?)`)
	if err != nil {
		selectTag.Close()
		insertTag.Close()
		return nil, fmt.Errorf("prepare technical tag assignment: %w", err)
	}
	return &technicalTagResolver{selectTag: selectTag, insertTag: insertTag, assignTag: assignTag, ids: make(map[string]int64)}, nil
}

func (r *technicalTagResolver) Close() {
	if r == nil {
		return
	}
	if r.assignTag != nil {
		_ = r.assignTag.Close()
	}
	if r.insertTag != nil {
		_ = r.insertTag.Close()
	}
	if r.selectTag != nil {
		_ = r.selectTag.Close()
	}
}

func applyTechnicalTags(ctx context.Context, conn *sql.Conn, resolver *technicalTagResolver, objectID int64, observed *ObservedObject, now string) error {
	if observed == nil || observed.Type != "file" {
		return nil
	}

	tags := []struct{ Category, Value string }{
		{Category: "mime-type", Value: observed.MIMEType},
		{Category: "file.name", Value: filepathBase(observed.StorageRelative)},
	}
	if observed.Extension != "" {
		tags = append(tags, struct{ Category, Value string }{Category: "file.extension", Value: observed.Extension})
	}

	for _, requested := range tags {
		if requested.Value == "" {
			continue
		}
		key := requested.Category + "\x00" + requested.Value
		tagID, cached := resolver.ids[key]
		if !cached {
			err := resolver.selectTag.QueryRowContext(ctx, requested.Category, requested.Value).Scan(&tagID)
			if err == sql.ErrNoRows {
				result, err := resolver.insertTag.ExecContext(ctx, requested.Category, requested.Value, now)
				if err != nil {
					return fmt.Errorf("create technical tag %s:%s: %w", requested.Category, requested.Value, err)
				}
				tagID, err = result.LastInsertId()
				if err != nil {
					return fmt.Errorf("read technical tag id %s:%s: %w", requested.Category, requested.Value, err)
				}
			} else if err != nil {
				return fmt.Errorf("resolve technical tag %s:%s: %w", requested.Category, requested.Value, err)
			}
			resolver.ids[key] = tagID
		}
		if _, err := resolver.assignTag.ExecContext(ctx, objectID, tagID, now); err != nil {
			return fmt.Errorf("assign technical tag %s:%s: %w", requested.Category, requested.Value, err)
		}
	}
	return nil
}

func refreshTechnicalTags(ctx context.Context, conn *sql.Conn, resolver *technicalTagResolver, objectID int64, observed *ObservedObject, now string) error {
	if observed == nil || observed.Type != "file" {
		return nil
	}
	if _, err := conn.ExecContext(ctx, `
		DELETE FROM assignments
		WHERE object_id=? AND tag_id IN (
			SELECT id FROM tags WHERE category IN ('mime-type','file.extension','file.name')
		)
	`, objectID); err != nil {
		return fmt.Errorf("remove obsolete technical tags: %w", err)
	}
	return applyTechnicalTags(ctx, conn, resolver, objectID, observed, now)
}

func filepathBase(storageRelative string) string {
	parts := strings.Split(strings.Trim(storageRelative, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func storedObjectMatchesObserved(stored StoredObject, observed ObservedObject) bool {
	if stored.Type != observed.Type || stored.Size != observed.Size || stored.ModTime != observed.ModTime || stored.ChangeTime != observed.ChangeTime || stored.FilesystemHint != observed.FilesystemHint {
		return false
	}
	if observed.Type == "file" {
		if observed.Checksum == "" {
			return stored.Checksum == ""
		}
		return stored.Checksum == observed.Checksum
	}
	return true
}
