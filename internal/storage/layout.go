package storage

import (
	"fmt"
	"path/filepath"
	"strings"
)

const (
	MetadataDirectoryName = ".ate"
	ConfigFileName        = "config"
	DatabaseFileName      = "ate.db"
	IgnoreFileName        = ".ateignore"
)

// Layout defines the portable files belonging to one storage.
type Layout struct {
	RootDirectory     string
	MetadataDirectory string
	ConfigPath        string
	DatabasePath      string
}

// NewLayout creates a layout for an existing or not-yet-created storage root.
func NewLayout(root *Root) (*Layout, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}

	metadata := filepath.Join(root.Absolute(), MetadataDirectoryName)
	return &Layout{
		RootDirectory:     filepath.Clean(root.Absolute()),
		MetadataDirectory: filepath.Clean(metadata),
		ConfigPath:        filepath.Join(metadata, ConfigFileName),
		DatabasePath:      filepath.Join(metadata, DatabaseFileName),
	}, nil
}

// IsOwnMetadata reports whether absolute is inside this storage's own
// metadata directory. This path must be excluded from this storage traversal.
func (l *Layout) IsOwnMetadata(absolute string) (bool, error) {
	if l == nil {
		return false, fmt.Errorf("storage layout is nil")
	}
	absolute = filepath.Clean(absolute)

	rel, err := filepath.Rel(l.MetadataDirectory, absolute)
	if err != nil {
		return false, fmt.Errorf("compare metadata path: %w", err)
	}
	if rel == "." {
		return true, nil
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
}

// IsNestedMetadata reports whether absolute is a nested .ate directory rather
// than this storage's own metadata directory. Nested metadata is ordinary data
// for the outer storage and remains subject to ignore rules.
func (l *Layout) IsNestedMetadata(absolute string) (bool, error) {
	if l == nil {
		return false, fmt.Errorf("storage layout is nil")
	}

	own, err := l.IsOwnMetadata(absolute)
	if err != nil {
		return false, err
	}
	if own {
		return false, nil
	}

	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(l.RootDirectory, absolute)
	}
	absolute = filepath.Clean(absolute)

	within, err := l.Contains(absolute)
	if err != nil {
		return false, err
	}
	if !within {
		return false, nil
	}
	return filepath.Base(absolute) == MetadataDirectoryName, nil
}

// Contains reports whether absolute is within the storage root.
func (l *Layout) Contains(absolute string) (bool, error) {
	if l == nil {
		return false, fmt.Errorf("storage layout is nil")
	}
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(l.RootDirectory, absolute)
	}
	absolute = filepath.Clean(absolute)

	rel, err := filepath.Rel(l.RootDirectory, absolute)
	if err != nil {
		return false, fmt.Errorf("compare storage path: %w", err)
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
}

// StorageRelative returns a slash-stable root-relative path for absolute.
func (l *Layout) StorageRelative(absolute string) (string, error) {
	if l == nil {
		return "", fmt.Errorf("storage layout is nil")
	}
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(l.RootDirectory, absolute)
	}
	absolute = filepath.Clean(absolute)

	rel, err := filepath.Rel(l.RootDirectory, absolute)
	if err != nil {
		return "", fmt.Errorf("calculate storage-relative path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path is outside storage root: %s", absolute)
	}
	return filepath.ToSlash(rel), nil
}

// RootIgnorePath returns the root .ateignore path.
func (l *Layout) RootIgnorePath() string {
	return filepath.Join(l.RootDirectory, IgnoreFileName)
}

// IgnorePathForDirectory returns the .ateignore path in directory.
func (l *Layout) IgnorePathForDirectory(directory string) (string, error) {
	if l == nil {
		return "", fmt.Errorf("storage layout is nil")
	}
	if !filepath.IsAbs(directory) {
		directory = filepath.Join(l.RootDirectory, directory)
	}
	directory = filepath.Clean(directory)

	within, err := l.Contains(directory)
	if err != nil {
		return "", err
	}
	if !within {
		return "", fmt.Errorf("ignore directory is outside storage root: %s", directory)
	}
	return filepath.Join(directory, IgnoreFileName), nil
}
