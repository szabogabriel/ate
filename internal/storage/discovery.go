package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrStorageNotFound = errors.New("ATE storage not found")

type CandidateKind string

const (
	CandidateValid        CandidateKind = "valid"
	CandidatePartial      CandidateKind = "partial"
	CandidateInvalid      CandidateKind = "invalid"
	CandidateInaccessible CandidateKind = "inaccessible"
	CandidateUnsupported  CandidateKind = "unsupported"
)

type Candidate struct {
	Path   string
	Kind   CandidateKind
	Reason string
}

type Discovery struct {
	WorkingDirectory string
	Root             *Root
	Candidate        Candidate
}

// DiscoverStorage walks upward from workingDir and stops at the nearest .ate
// candidate. It performs no writes and never falls back to an outer candidate.
func DiscoverStorage(workingDir string) (*Discovery, error) {
	if workingDir == "" {
		var err error
		workingDir, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("get working directory: %w", err)
		}
	}

	absolute, err := filepath.Abs(workingDir)
	if err != nil {
		return nil, fmt.Errorf("resolve working directory: %w", err)
	}
	absolute = filepath.Clean(absolute)

	info, err := os.Lstat(absolute)
	if err != nil {
		return nil, fmt.Errorf("inspect working directory %s: %w", absolute, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		resolved, resolveErr := filepath.EvalSymlinks(absolute)
		if resolveErr != nil {
			return nil, fmt.Errorf("resolve working directory symlinks %s: %w", absolute, resolveErr)
		}
		absolute = filepath.Clean(resolved)
		info, err = os.Lstat(absolute)
		if err != nil {
			return nil, fmt.Errorf("inspect resolved working directory %s: %w", absolute, err)
		}
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("working directory is not a directory: %s", absolute)
	}

	current := absolute
	for {
		candidatePath := filepath.Join(current, MetadataDirectoryName)
		candidate, err := classifyCandidate(candidatePath)
		if err == nil {
			root, rootErr := NewRoot(current)
			if rootErr != nil {
				return nil, fmt.Errorf("resolve discovered storage root %s: %w", current, rootErr)
			}
			return &Discovery{
				WorkingDirectory: absolute,
				Root:             root,
				Candidate:        candidate,
			}, nil
		}

		if !errors.Is(err, errCandidateMissing) {
			return nil, err
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return nil, ErrStorageNotFound
}

var errCandidateMissing = errors.New("candidate missing")

func classifyCandidate(candidatePath string) (Candidate, error) {
	info, err := os.Lstat(candidatePath)
	if err != nil {
		if os.IsNotExist(err) {
			return Candidate{}, errCandidateMissing
		}
		return Candidate{
			Path:   candidatePath,
			Kind:   CandidateInaccessible,
			Reason: fmt.Sprintf("metadata candidate cannot be inspected: %v", err),
		}, nil
	}

	candidate := Candidate{Path: candidatePath}
	if info.Mode()&os.ModeSymlink != 0 {
		candidate.Kind = CandidateInvalid
		candidate.Reason = "metadata path is a symbolic link"
		return candidate, nil
	}
	if !info.IsDir() {
		candidate.Kind = CandidateInvalid
		candidate.Reason = "metadata path is not a directory"
		return candidate, nil
	}

	configPath := filepath.Join(candidatePath, ConfigFileName)
	databasePath := filepath.Join(candidatePath, DatabaseFileName)

	configKind, configReason, err := classifyMetadataFile(configPath, true)
	if err != nil {
		candidate.Kind = CandidateInaccessible
		candidate.Reason = configReason
		return candidate, nil
	}
	if configKind != "" {
		candidate.Kind = CandidatePartial
		candidate.Reason = configKind
		return candidate, nil
	}

	databaseKind, databaseReason, err := classifyMetadataFile(databasePath, false)
	if err != nil {
		candidate.Kind = CandidateInaccessible
		candidate.Reason = databaseReason
		return candidate, nil
	}
	if databaseKind != "" {
		candidate.Kind = CandidatePartial
		candidate.Reason = databaseKind
		return candidate, nil
	}

	candidate.Kind = CandidateValid
	return candidate, nil
}

func classifyMetadataFile(path string, isConfig bool) (kind string, reason string, err error) {
	info, statErr := os.Lstat(path)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			name := DatabaseFileName
			if isConfig {
				name = ConfigFileName
			}
			return "missing " + name, "metadata is missing " + name, nil
		}
		if os.IsPermission(statErr) {
			return "", "metadata path is inaccessible: " + path, statErr
		}
		return "", "metadata path cannot be inspected: " + path, statErr
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return "invalid symbolic-link metadata", "metadata path is a symbolic link: " + path, nil
	}
	if !info.Mode().IsRegular() {
		return "invalid non-regular metadata", "metadata path is not a regular file: " + path, nil
	}
	if info.Size() == 0 {
		name := DatabaseFileName
		if isConfig {
			name = ConfigFileName
		}
		return "empty " + name, "metadata file is empty: " + path, nil
	}

	return "", "", nil
}
