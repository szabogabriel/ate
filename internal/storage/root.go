package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Root identifies an ATE storage root and its resolved filesystem location.
type Root struct {
	absolute string
	resolved string
}

// ResolvedTarget describes a target that was checked against a storage root.
type ResolvedTarget struct {
	Absolute        string
	StorageRelative string
}

// NewRoot creates a storage root from an existing directory.
func NewRoot(root string) (*Root, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root: %w", err)
	}
	absolute = filepath.Clean(absolute)

	info, err := os.Lstat(absolute)
	if err != nil {
		return nil, fmt.Errorf("inspect storage root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("storage root may not be a symbolic link: %s", absolute)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("storage root is not a directory: %s", absolute)
	}

	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root symlinks: %w", err)
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root absolute path: %w", err)
	}

	return &Root{absolute: absolute, resolved: filepath.Clean(resolved)}, nil
}

func (r *Root) Absolute() string {
	return r.absolute
}

func (r *Root) Resolved() string {
	return r.resolved
}

// ResolveTarget resolves a working-directory-relative or absolute target.
// It rejects lexical escape, unresolved intermediate symlinks, and symlinks
// that escape the resolved storage root. A final symlink is retained because
// ATE indexes symlinks themselves rather than following their targets.
func (r *Root) ResolveTarget(workingDir, target string) (*ResolvedTarget, error) {
	if target == "" {
		return nil, fmt.Errorf("target path is empty")
	}

	workingDir, err := filepath.Abs(workingDir)
	if err != nil {
		return nil, fmt.Errorf("resolve working directory: %w", err)
	}

	absolute := target
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(workingDir, absolute)
	}
	absolute = filepath.Clean(absolute)

	if !pathWithin(r.absolute, absolute) {
		return nil, fmt.Errorf("target is outside storage root: %s", target)
	}

	rel, err := filepath.Rel(r.absolute, absolute)
	if err != nil {
		return nil, fmt.Errorf("calculate storage-relative target: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("target is outside storage root: %s", target)
	}

	lexicalCurrent := r.absolute
	resolvedCurrent := r.resolved
	if rel != "." {
		parts := strings.Split(rel, string(filepath.Separator))
		for i, part := range parts {
			lexicalCurrent = filepath.Join(lexicalCurrent, part)
			resolvedCurrent = filepath.Join(resolvedCurrent, part)

			info, err := os.Lstat(lexicalCurrent)
			if err != nil {
				if os.IsNotExist(err) {
					break
				}
				return nil, fmt.Errorf("inspect target path %s: %w", lexicalCurrent, err)
			}

			if info.Mode()&os.ModeSymlink != 0 {
				if i == len(parts)-1 {
					continue
				}
				resolved, err := filepath.EvalSymlinks(lexicalCurrent)
				if err != nil {
					return nil, fmt.Errorf("resolve intermediate symlink %s: %w", lexicalCurrent, err)
				}
				resolved, err = filepath.Abs(resolved)
				if err != nil {
					return nil, fmt.Errorf("resolve intermediate symlink absolute path: %w", err)
				}
				resolved = filepath.Clean(resolved)
				if !pathWithin(r.resolved, resolved) {
					return nil, fmt.Errorf("target traverses a symlink outside the storage root: %s", target)
				}
				resolvedCurrent = resolved
			}
		}
	}

	storageRelative, err := filepath.Rel(r.resolved, resolvedCurrent)
	if err != nil {
		return nil, fmt.Errorf("calculate resolved storage-relative path: %w", err)
	}
	if storageRelative == ".." || strings.HasPrefix(storageRelative, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("resolved target is outside storage root: %s", target)
	}

	return &ResolvedTarget{
		Absolute:        resolvedCurrent,
		StorageRelative: filepath.ToSlash(storageRelative),
	}, nil
}

func (r *Root) WorkingRelative(workingDir, absolute string) (string, error) {
	workingDir, err := filepath.Abs(workingDir)
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	absolute, err = filepath.Abs(absolute)
	if err != nil {
		return "", fmt.Errorf("resolve output absolute path: %w", err)
	}
	rel, err := filepath.Rel(workingDir, absolute)
	if err != nil {
		return "", fmt.Errorf("calculate working-directory-relative path: %w", err)
	}
	return filepath.ToSlash(rel), nil
}

func pathWithin(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
