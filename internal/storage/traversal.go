package storage

import (
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// ObservedObject describes one regular file, directory, or symlink found by traversal.
type ObservedObject struct {
	Absolute        string
	StorageRelative string
	Type            string
	Size            int64
	Mode            fs.FileMode
	ModTime         string
	ChangeTime      string
	Device          uint64
	Inode           uint64
	FilesystemHint  string
	LinkText        string
	Ignored         bool
	Checksum        string
	MIMEType        string
	Extension       string
	FileName        string
}

// TraversalResult separates confirmed observations from traversal failures.
// Complete is false for unreadable or unstable scopes, so callers must not infer deletion.
type TraversalResult struct {
	Objects  []ObservedObject
	Complete bool
	Failures []string
}

// TraverseScope walks no target as the storage root, "." as the working directory,
// or one file/directory target. It never follows symlinks outside the storage.
func TraverseScope(root *Root, workingDir, target string) (*TraversalResult, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	layout, err := NewLayout(root)
	if err != nil {
		return nil, err
	}
	ignoreEngine, err := LoadIgnoreEngine(layout)
	if err != nil {
		return nil, fmt.Errorf("load ignore rules: %w", err)
	}

	if workingDir == "" {
		workingDir, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("get working directory: %w", err)
		}
	}

	scope := "."
	if target != "" {
		scope = target
	}
	resolved, err := root.ResolveTarget(workingDir, scope)
	if err != nil {
		return nil, err
	}

	result := &TraversalResult{Objects: []ObservedObject{}, Complete: true}
	info, err := os.Lstat(resolved.Absolute)
	if err != nil {
		if os.IsNotExist(err) {
			return result, nil
		}
		result.Complete = false
		result.Failures = append(result.Failures, fmt.Sprintf("inspect %s: %v", resolved.StorageRelative, err))
		return result, nil
	}

	if own, _ := layout.IsOwnMetadata(resolved.Absolute); own {
		return result, nil
	}
	if filepath.Base(resolved.Absolute) == IgnoreFileName {
		return result, nil
	}

	if info.Mode().IsRegular() {
		stable, err := ObserveStable(layout, resolved.Absolute, resolved.StorageRelative)
		if err != nil {
			result.Complete = false
			result.Failures = append(result.Failures, err.Error())
		} else if !stable.Stable {
			result.Complete = false
			result.Failures = append(result.Failures, stable.Warning)
		} else {
			result.Objects = append(result.Objects, stable.Object)
		}
		markIgnored(result, ignoreEngine)
		sortObservations(result.Objects)
		return result, nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		stable, err := ObserveStable(layout, resolved.Absolute, resolved.StorageRelative)
		if err != nil {
			result.Complete = false
			result.Failures = append(result.Failures, err.Error())
		} else if !stable.Stable {
			result.Complete = false
			result.Failures = append(result.Failures, stable.Warning)
		} else {
			result.Objects = append(result.Objects, stable.Object)
		}
		markIgnored(result, ignoreEngine)
		sortObservations(result.Objects)
		return result, nil
	}
	if info.IsDir() {
		rootDevice, err := deviceID(root.Absolute())
		if err == nil {
			err = filepath.WalkDir(resolved.Absolute, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					result.Complete = false
					result.Failures = append(result.Failures, fmt.Sprintf("traverse %s: %v", path, walkErr))
					return nil
				}
				own, ownErr := layout.IsOwnMetadata(path)
				if ownErr == nil && own {
					if entry.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}

				entryInfo, err := os.Lstat(path)
				if err != nil {
					result.Complete = false
					result.Failures = append(result.Failures, fmt.Sprintf("inspect %s: %v", path, err))
					return nil
				}
				if entryInfo.IsDir() {
					device, deviceErr := deviceID(path)
					if deviceErr == nil && device != rootDevice {
						return filepath.SkipDir
					}
				}
				if entryInfo.Mode().IsRegular() {
					rel, relErr := layout.StorageRelative(path)
					if relErr != nil {
						result.Complete = false
						result.Failures = append(result.Failures, relErr.Error())
						return nil
					}
					stable, stableErr := ObserveStable(layout, path, rel)
					if stableErr != nil {
						result.Complete = false
						result.Failures = append(result.Failures, stableErr.Error())
					} else if !stable.Stable {
						result.Complete = false
						result.Failures = append(result.Failures, stable.Warning)
					} else {
						result.Objects = append(result.Objects, stable.Object)
					}
					return nil
				}
				if entryInfo.Mode().IsDir() {
					rel, relErr := layout.StorageRelative(path)
					if relErr != nil {
						result.Complete = false
						result.Failures = append(result.Failures, relErr.Error())
						return nil
					}
					object, obsErr := observation(layout, path, rel, entryInfo)
					if obsErr == nil {
						result.Objects = append(result.Objects, object)
					}
					return nil
				}
				if entryInfo.Mode()&os.ModeSymlink != 0 {
					rel, relErr := layout.StorageRelative(path)
					if relErr == nil {
						stable, stableErr := ObserveStable(layout, path, rel)
						if stableErr != nil {
							result.Complete = false
							result.Failures = append(result.Failures, stableErr.Error())
						} else if !stable.Stable {
							result.Complete = false
							result.Failures = append(result.Failures, stable.Warning)
						} else {
							result.Objects = append(result.Objects, stable.Object)
						}
					}
				}
				return nil
			})
			if err != nil {
				result.Complete = false
				result.Failures = append(result.Failures, err.Error())
			}
		} else {
			result.Complete = false
			result.Failures = append(result.Failures, fmt.Sprintf("inspect mount boundary for %s", resolved.StorageRelative))
		}
	}

	markIgnored(result, ignoreEngine)
	sortObservations(result.Objects)
	return result, nil
}

func observation(layout *Layout, absolute, storageRelative string, info fs.FileInfo) (ObservedObject, error) {
	if layout == nil {
		return ObservedObject{}, fmt.Errorf("storage layout is nil")
	}
	if strings.HasPrefix(storageRelative, "../") || storageRelative == ".." {
		return ObservedObject{}, fmt.Errorf("observed path is outside storage root: %s", storageRelative)
	}
	objectType := ""
	if info.Mode().IsRegular() {
		objectType = "file"
	} else if info.IsDir() {
		objectType = "directory"
	} else if info.Mode()&os.ModeSymlink != 0 {
		objectType = "symlink"
	} else {
		return ObservedObject{}, fmt.Errorf("special object excluded: %s", storageRelative)
	}
	object := ObservedObject{
		Absolute:        absolute,
		StorageRelative: filepath.ToSlash(storageRelative),
		Type:            objectType,
		Size:            info.Size(),
		Mode:            info.Mode(),
	}
	populateFilesystemMetadata(&object, info)
	populateTechnicalMetadata(&object)
	if objectType == "symlink" {
		if linkText, err := os.Readlink(absolute); err == nil {
			object.LinkText = linkText
		}
	}
	return object, nil
}

func sortObservations(objects []ObservedObject) {
	sort.Slice(objects, func(i, j int) bool {
		return objects[i].StorageRelative < objects[j].StorageRelative
	})
}

func deviceID(path string) (uint64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("filesystem identity unavailable")
	}
	return uint64(stat.Dev), nil
}

func markIgnored(result *TraversalResult, engine *IgnoreEngine) {
	if result == nil || engine == nil {
		return
	}
	for i := range result.Objects {
		ignored, err := engine.IsIgnored(result.Objects[i].StorageRelative, result.Objects[i].Type == "directory")
		if err != nil {
			result.Complete = false
			result.Failures = append(result.Failures, err.Error())
			continue
		}
		result.Objects[i].Ignored = ignored
	}
}

func populateTechnicalMetadata(object *ObservedObject) {
	if object.Type != "file" {
		return
	}
	object.FileName = filepath.Base(object.StorageRelative)
	extension := strings.TrimPrefix(strings.ToLower(filepath.Ext(object.FileName)), ".")
	object.Extension = extension

	mimeType := ""
	if object.FileName != "" {
		mimeType = mime.TypeByExtension(filepath.Ext(object.FileName))
	}
	if mimeType == "" {
		file, err := os.Open(object.Absolute)
		if err == nil {
			buffer := make([]byte, 512)
			count, readErr := file.Read(buffer)
			closeErr := file.Close()
			if (readErr == nil || count > 0) && closeErr == nil {
				mimeType = http.DetectContentType(buffer[:count])
			}
		}
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	if semicolon := strings.Index(mimeType, ";"); semicolon >= 0 {
		mimeType = strings.TrimSpace(mimeType[:semicolon])
	}
	object.MIMEType = mimeType
}
