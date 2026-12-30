package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

type ChecksumState string

const (
	ChecksumValid  ChecksumState = "valid"
	ChecksumAbsent ChecksumState = "absent"
	ChecksumStale  ChecksumState = "stale"
	ChecksumFailed ChecksumState = "failed"
)

type ChecksumResult struct {
	State          ChecksumState
	SHA256         string
	Size           int64
	ModTime        string
	FilesystemHint string
	Error          string
}

type ChecksumRecord struct {
	SHA256         string
	Size           int64
	ModTime        string
	FilesystemHint string
}

// HashFile streams a regular file through SHA-256 and verifies that the opened
// file remained stable before reporting a valid current checksum.
func HashFile(ctx context.Context, absolute string) ChecksumResult {
	before, err := os.Lstat(absolute)
	if err != nil {
		return ChecksumResult{State: ChecksumFailed, Error: err.Error()}
	}
	if before.Mode()&os.ModeSymlink != 0 {
		return ChecksumResult{State: ChecksumFailed, Error: "symlinks are not hashed"}
	}
	if !before.Mode().IsRegular() {
		return ChecksumResult{State: ChecksumFailed, Error: "non-regular objects are not hashed"}
	}

	file, err := os.Open(absolute)
	if err != nil {
		return ChecksumResult{State: ChecksumFailed, Error: err.Error()}
	}
	defer file.Close()

	opened, err := file.Stat()
	if err != nil {
		return ChecksumResult{State: ChecksumFailed, Error: err.Error()}
	}
	if !sameChecksumMetadata(before, opened) {
		return ChecksumResult{State: ChecksumFailed, Error: "file changed before hashing began"}
	}

	hasher := sha256.New()
	buffer := make([]byte, 128*1024)
	for {
		if err := ctx.Err(); err != nil {
			return ChecksumResult{State: ChecksumFailed, Error: err.Error()}
		}
		n, readErr := file.Read(buffer)
		if n > 0 {
			if _, err := hasher.Write(buffer[:n]); err != nil {
				return ChecksumResult{State: ChecksumFailed, Error: err.Error()}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return ChecksumResult{State: ChecksumFailed, Error: readErr.Error()}
		}
	}

	afterOpened, err := file.Stat()
	if err != nil {
		return ChecksumResult{State: ChecksumFailed, Error: err.Error()}
	}
	after, err := os.Lstat(absolute)
	if err != nil {
		return ChecksumResult{State: ChecksumFailed, Error: err.Error()}
	}
	if !sameChecksumMetadata(before, opened) || !sameChecksumMetadata(opened, afterOpened) || !sameChecksumMetadata(before, after) {
		return ChecksumResult{State: ChecksumStale, Error: "file changed while hashing"}
	}

	object := ObservedObject{}
	populateFilesystemMetadata(&object, after)
	return ChecksumResult{
		State:          ChecksumValid,
		SHA256:         hex.EncodeToString(hasher.Sum(nil)),
		Size:           after.Size(),
		ModTime:        object.ModTime,
		FilesystemHint: object.FilesystemHint,
	}
}

func sameChecksumMetadata(left, right os.FileInfo) bool {
	if left.Mode() != right.Mode() || left.Size() != right.Size() || !left.ModTime().Equal(right.ModTime()) {
		return false
	}
	return sameIdentity(left, right)
}

// ChecksumForObservation reuses an existing checksum only when metadata reuse
// is explicitly permitted and the observation matches it. Verify forces a new hash.
func ChecksumForObservation(ctx context.Context, observation ObservedObject, existing *ChecksumRecord, checksumEnabled, verify bool) ChecksumResult {
	if observation.Type != "file" {
		return ChecksumResult{State: ChecksumAbsent, Error: "only regular files have content checksums"}
	}
	if !checksumEnabled {
		if verify {
			return ChecksumResult{State: ChecksumAbsent, Error: "checksum policy is disabled; --verify did not override it"}
		}
		return ChecksumResult{State: ChecksumAbsent, Error: "checksum policy is disabled"}
	}

	if existing != nil && existing.SHA256 != "" && !verify {
		if existing.Size == observation.Size && existing.ModTime == observation.ModTime {
			if existing.FilesystemHint == observation.FilesystemHint || existing.FilesystemHint == "" {
				return ChecksumResult{
					State:          ChecksumValid,
					SHA256:         existing.SHA256,
					Size:           existing.Size,
					ModTime:        existing.ModTime,
					FilesystemHint: existing.FilesystemHint,
				}
			}
		}
	}
	return HashFile(ctx, observation.Absolute)
}
