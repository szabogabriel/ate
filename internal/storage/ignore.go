package storage

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type IgnoreRule struct {
	BaseDir       string
	Pattern       string
	Negated       bool
	DirectoryOnly bool
	Anchored      bool
}

type IgnoreEngine struct {
	layout *Layout
	rules  []IgnoreRule
}

func LoadIgnoreEngine(layout *Layout) (*IgnoreEngine, error) {
	if layout == nil {
		return nil, fmt.Errorf("storage layout is nil")
	}
	engine := &IgnoreEngine{layout: layout}
	err := filepath.WalkDir(layout.RootDirectory, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("traverse ignore scope %s: %w", filePath, walkErr)
		}
		if own, _ := layout.IsOwnMetadata(filePath); own {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			ignorePath, err := layout.IgnorePathForDirectory(filePath)
			if err != nil {
				return err
			}
			if err := engine.loadRulesFile(ignorePath); err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return engine, nil
}

func (e *IgnoreEngine) loadRulesFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	baseDir, err := filepath.Rel(e.layout.RootDirectory, filepath.Dir(filePath))
	if err != nil {
		return fmt.Errorf("resolve ignore base %s: %w", filePath, err)
	}
	baseDir = filepath.ToSlash(filepath.Clean(baseDir))
	if baseDir == "." {
		baseDir = ""
	}

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "\\") && strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSuffix(line, "\r")
		rule, err := parseIgnoreRule(baseDir, line)
		if err != nil {
			return fmt.Errorf("parse %s at line %d: %w", filePath, lineNumber, err)
		}
		if rule != nil {
			e.rules = append(e.rules, *rule)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read ignore file %s: %w", filePath, err)
	}
	return nil
}

func parseIgnoreRule(baseDir, line string) (*IgnoreRule, error) {
	if line == "" {
		return nil, nil
	}
	if !strings.HasSuffix(line, "\\") {
		line = strings.TrimSuffix(line, "\r")
	}
	negated := strings.HasPrefix(line, "!")
	if negated {
		line = strings.TrimPrefix(line, "!")
		if line == "" {
			return nil, fmt.Errorf("empty negated pattern")
		}
	}
	if strings.HasPrefix(line, "\\") && len(line) > 1 && (line[1] == '#' || line[1] == '!') {
		line = line[1:]
		negated = false
	}

	directoryOnly := strings.HasSuffix(line, "/")
	if directoryOnly {
		line = strings.TrimSuffix(line, "/")
	}
	anchored := strings.HasPrefix(line, "/")
	if anchored {
		line = strings.TrimPrefix(line, "/")
	}
	if line == "" {
		return nil, nil
	}
	line = strings.ReplaceAll(line, "\\*", "*")
	line = strings.ReplaceAll(line, "\\?", "?")
	return &IgnoreRule{BaseDir: baseDir, Pattern: filepath.ToSlash(line), Negated: negated, DirectoryOnly: directoryOnly, Anchored: anchored}, nil
}

func (e *IgnoreEngine) IsIgnored(storageRelative string, isDir bool) (bool, error) {
	if e == nil {
		return false, nil
	}
	name := strings.TrimPrefix(filepath.ToSlash(storageRelative), "./")
	name = strings.TrimPrefix(name, "/")
	ignored := false
	if name == "" || name == "." {
		return false, nil
	}

	for _, ancestor := range ignoreAncestors(name) {
		ancestorIgnored := false
		for _, rule := range e.rules {
			matches, err := ruleMatches(rule, ancestor, true)
			if err != nil {
				return false, err
			}
			if matches {
				ancestorIgnored = !rule.Negated
			}
		}
		if ancestorIgnored {
			return true, nil
		}
	}

	for _, rule := range e.rules {
		matches, err := ruleMatches(rule, name, isDir)
		if err != nil {
			return false, err
		}
		if matches {
			ignored = !rule.Negated
		}
	}
	return ignored, nil
}

func ignoreAncestors(name string) []string {
	parts := strings.Split(strings.Trim(name, "/"), "/")
	ancestors := make([]string, 0, len(parts)-1)
	for i := 1; i < len(parts); i++ {
		ancestors = append(ancestors, strings.Join(parts[:i], "/"))
	}
	return ancestors
}

func ruleMatches(rule IgnoreRule, name string, isDir bool) (bool, error) {
	if rule.DirectoryOnly && !isDir {
		return false, nil
	}
	if rule.BaseDir != "" {
		if name == rule.BaseDir {
			name = ""
		} else if strings.HasPrefix(name, rule.BaseDir+"/") {
			name = strings.TrimPrefix(name, rule.BaseDir+"/")
		} else {
			return false, nil
		}
	}
	if rule.Anchored || strings.Contains(rule.Pattern, "/") {
		matched, err := globMatch(rule.Pattern, name)
		return matched, err
	}
	if strings.Contains(name, "/") {
		for _, part := range strings.Split(name, "/") {
			matched, err := globMatch(rule.Pattern, part)
			if err != nil {
				return false, err
			}
			if matched {
				return true, nil
			}
		}
		return false, nil
	}
	matched, err := globMatch(rule.Pattern, name)
	return matched, err
}

func globMatch(pattern, name string) (bool, error) {
	pattern = strings.TrimPrefix(pattern, "/")
	patternParts := strings.Split(pattern, "/")
	nameParts := strings.Split(strings.Trim(name, "/"), "/")

	var match func(int, int) (bool, error)
	match = func(pi, ni int) (bool, error) {
		if pi == len(patternParts) {
			return ni == len(nameParts), nil
		}
		if patternParts[pi] == "**" {
			if pi == len(patternParts)-1 {
				return true, nil
			}
			for next := ni; next <= len(nameParts); next++ {
				matched, err := match(pi+1, next)
				if err != nil {
					return false, err
				}
				if matched {
					return true, nil
				}
			}
			return false, nil
		}
		if ni >= len(nameParts) {
			return false, nil
		}
		matched, err := path.Match(patternParts[pi], nameParts[ni])
		if err != nil {
			return false, fmt.Errorf("invalid ignore pattern %q: %w", pattern, err)
		}
		if !matched {
			return false, nil
		}
		return match(pi+1, ni+1)
	}
	return match(0, 0)
}
