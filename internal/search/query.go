package search

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/szabogabriel/ate/internal/storage"
	appTag "github.com/szabogabriel/ate/internal/tag"
)

type Query struct {
	PositiveTags   []appTag.Tag
	ExcludedTags   []appTag.Tag
	AnyMatch       bool
	IgnoreCase     bool
	Untagged       bool
	Scope          string
	NamePattern    string
	ObjectType     string
	IncludeDeleted bool
	DeletedOnly    bool
}

func ValidateQuery(q Query) error {
	if q.IncludeDeleted && q.DeletedOnly {
		return fmt.Errorf("--include-deleted and --deleted are conflicting")
	}
	if q.Untagged && len(q.PositiveTags) > 0 {
		return fmt.Errorf("--untagged conflicts with positive tag predicates")
	}
	if q.Untagged && len(q.ExcludedTags) > 0 {
		return fmt.Errorf("--untagged conflicts with --exclude")
	}
	if q.AnyMatch && len(q.PositiveTags) == 0 {
		return fmt.Errorf("--any requires at least one positive tag")
	}
	if q.ObjectType != "" && q.ObjectType != "file" && q.ObjectType != "directory" && q.ObjectType != "symlink" {
		return fmt.Errorf("unsupported --type %q: expected file, directory, or symlink", q.ObjectType)
	}
	return nil
}

func ResolveScope(root *storage.Root, workingDir, scope string) (*storage.ResolvedTarget, error) {
	if root == nil {
		return nil, fmt.Errorf("storage root is nil")
	}
	resolved, err := root.ResolveTarget(workingDir, scope)
	if err != nil {
		return nil, err
	}
	if err := ValidateExistingScope(resolved.Absolute); err != nil {
		return nil, err
	}
	return resolved, nil
}

func ValidateExistingScope(resolvedAbsolute string) error {
	info, err := os.Lstat(resolvedAbsolute)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("scope does not exist")
		}
		return fmt.Errorf("inspect scope: %w", err)
	}
	if !info.IsDir() && !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("scope is not a file, directory, or symlink")
	}
	return nil
}

func ParseFindArgs(args []string) (Query, []string, error) {
	q := Query{}
	fs := flag.NewFlagSet("find", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&q.AnyMatch, "any", false, "match any positive tag")
	var exclude string
	fs.StringVar(&exclude, "exclude", "", "comma-separated excluded tags")
	fs.BoolVar(&q.IgnoreCase, "ignore-case", false, "ignore tag case")
	fs.BoolVar(&q.IgnoreCase, "i", false, "ignore tag case")
	fs.BoolVar(&q.Untagged, "untagged", false, "match untagged objects")
	fs.StringVar(&q.Scope, "scope", "", "restrict search scope")
	fs.StringVar(&q.NamePattern, "name", "", "match filename pattern")
	fs.StringVar(&q.ObjectType, "type", "", "match object type")
	fs.BoolVar(&q.IncludeDeleted, "include-deleted", false, "include deleted history")
	fs.BoolVar(&q.DeletedOnly, "deleted", false, "search deleted history only")

	seen := map[string]bool{}
	positionalSeen := false
	terminated := false
	valueOptions := map[string]bool{"exclude": true, "scope": true, "name": true, "type": true}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionalSeen = true
			terminated = true
			continue
		}
		if terminated {
			continue
		}
		if arg != "" && arg[0] == '-' {
			if positionalSeen {
				return q, nil, fmt.Errorf("misplaced option %q: options must precede positional arguments", arg)
			}
			name := arg
			if len(name) > 2 && name[:2] == "--" {
				name = name[2:]
				for j := 0; j < len(name); j++ {
					if name[j] == '=' {
						name = name[:j]
						break
					}
				}
			} else if len(name) > 1 && name[0] == '-' {
				name = name[1:]
			}
			if seen[name] {
				return q, nil, fmt.Errorf("repeated --%s option", name)
			}
			seen[name] = true
			if valueOptions[name] && !containsEquals(arg) {
				i++
			}
			continue
		}
		positionalSeen = true
	}

	if err := fs.Parse(args); err != nil {
		return q, nil, err
	}
	operands := fs.Args()
	if len(operands) > 1 {
		return q, nil, fmt.Errorf("ate find: maximum 1 tag-list argument")
	}
	if len(operands) == 1 {
		positive, err := appTag.ParseList(operands[0])
		if err != nil {
			return q, nil, fmt.Errorf("invalid positive tags: %w", err)
		}
		q.PositiveTags = positive
	}
	if exclude != "" {
		excluded, err := appTag.ParseList(exclude)
		if err != nil {
			return q, nil, fmt.Errorf("invalid excluded tags: %w", err)
		}
		q.ExcludedTags = excluded
	}
	if err := ValidateQuery(q); err != nil {
		return q, nil, err
	}
	return q, operands, nil
}

func containsEquals(arg string) bool {
	for i := 0; i < len(arg); i++ {
		if arg[i] == '=' {
			return true
		}
	}
	return false
}
