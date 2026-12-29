package storage

import (
	"fmt"
	"io/fs"
	"os"
	"syscall"
	"time"
)

// StableObservation contains metadata only if bounded revalidation succeeded.
type StableObservation struct {
	Object  ObservedObject
	Stable  bool
	Warning string
}

// ObserveStable revalidates regular files and symlinks to avoid asserting a
// stale checksum or identity hint after concurrent replacement or symlink swap.
func ObserveStable(layout *Layout, absolute, storageRelative string) (*StableObservation, error) {
	if layout == nil {
		return nil, fmt.Errorf("storage layout is nil")
	}

	for attempt := 0; attempt < 3; attempt++ {
		before, err := os.Lstat(absolute)
		if err != nil {
			if os.IsNotExist(err) {
				return &StableObservation{Stable: false, Warning: "object disappeared during observation"}, nil
			}
			return nil, fmt.Errorf("inspect object before observation %s: %w", storageRelative, err)
		}

		if !before.Mode().IsRegular() && before.Mode()&os.ModeSymlink == 0 {
			object, err := observation(layout, absolute, storageRelative, before)
			if err != nil {
				return nil, err
			}
			populateFilesystemMetadata(&object, before)
			return &StableObservation{Object: object, Stable: true}, nil
		}

		if before.Mode()&os.ModeSymlink != 0 {
			linkBefore, err := os.Readlink(absolute)
			if err != nil {
				return &StableObservation{Stable: false, Warning: "could not read symlink during observation"}, nil
			}
			time.Sleep(time.Duration(attempt) * time.Millisecond)
			after, err := os.Lstat(absolute)
			if err != nil {
				return &StableObservation{Stable: false, Warning: "symlink changed or disappeared during observation"}, nil
			}
			linkAfter, err := os.Readlink(absolute)
			if err != nil {
				return &StableObservation{Stable: false, Warning: "could not re-read symlink during observation"}, nil
			}
			if linkBefore == linkAfter && sameIdentity(before, after) {
				object, err := observation(layout, absolute, storageRelative, after)
				if err != nil {
					return nil, err
				}
				populateFilesystemMetadata(&object, after)
				object.LinkText = linkAfter
				return &StableObservation{Object: object, Stable: true}, nil
			}
			continue
		}

		file, err := os.Open(absolute)
		if err != nil {
			return &StableObservation{Stable: false, Warning: "could not open file for revalidation"}, nil
		}
		opened, statErr := file.Stat()
		closeErr := file.Close()
		if statErr != nil {
			return &StableObservation{Stable: false, Warning: "could not stat opened file"}, nil
		}
		if closeErr != nil {
			return &StableObservation{Stable: false, Warning: "could not close revalidated file"}, nil
		}
		after, err := os.Lstat(absolute)
		if err != nil {
			return &StableObservation{Stable: false, Warning: "file changed or disappeared during observation"}, nil
		}
		if sameIdentity(before, after) && sameIdentity(before, opened) && sameMetadata(before, after) && sameMetadata(before, opened) {
			object, err := observation(layout, absolute, storageRelative, after)
			if err != nil {
				return nil, err
			}
			populateFilesystemMetadata(&object, after)
			return &StableObservation{Object: object, Stable: true}, nil
		}
	}

	return &StableObservation{Stable: false, Warning: "object remained unstable after bounded revalidation"}, nil
}

func populateFilesystemMetadata(object *ObservedObject, info fs.FileInfo) {
	object.ModTime = info.ModTime().UTC().Format(time.RFC3339Nano)
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		object.Device = stat.Dev
		object.Inode = stat.Ino
		object.ChangeTime = time.Unix(stat.Ctim.Sec, stat.Ctim.Nsec).UTC().Format(time.RFC3339Nano)
		object.FilesystemHint = fmt.Sprintf("dev=%d,ino=%d", stat.Dev, stat.Ino)
	}
}

func sameIdentity(left, right fs.FileInfo) bool {
	leftStat, leftOK := left.Sys().(*syscall.Stat_t)
	rightStat, rightOK := right.Sys().(*syscall.Stat_t)
	if leftOK && rightOK {
		return leftStat.Dev == rightStat.Dev && leftStat.Ino == rightStat.Ino
	}
	return left.Name() == right.Name() && left.Size() == right.Size()
}

func sameMetadata(left, right fs.FileInfo) bool {
	return left.Mode() == right.Mode() && left.Size() == right.Size() && left.ModTime().Equal(right.ModTime())
}
