package tag

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Tag struct {
	Category string
	Value    string
}

func (t Tag) String() string {
	if t.Category != "" {
		return t.Category + ":" + t.Value
	}
	return t.Value
}

// ParseList parses a comma-separated tag expression without normalization.
// Categories and values are trimmed only at their surrounding whitespace edges.
func ParseList(expression string) ([]Tag, error) {
	if !utf8.ValidString(expression) {
		return nil, fmt.Errorf("tag list is not valid UTF-8")
	}
	if expression == "" {
		return nil, fmt.Errorf("tag list is empty")
	}

	parts := strings.Split(expression, ",")
	parsed := make([]Tag, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, raw := range parts {
		component := strings.TrimSpace(raw)
		if component == "" {
			return nil, fmt.Errorf("tag list contains an empty tag")
		}

		category := ""
		value := component
		if strings.Contains(component, ":") {
			first := strings.Index(component, ":")
			category = strings.TrimSpace(component[:first])
			value = strings.TrimSpace(component[first+1:])
			if strings.Contains(category, ",") || strings.Contains(category, ":") {
				return nil, fmt.Errorf("category contains a reserved comma or colon: %q", category)
			}
			if strings.Contains(value, ",") || strings.Contains(value, ":") {
				return nil, fmt.Errorf("tag value contains a reserved comma or colon: %q", value)
			}
			if category == "" {
				return nil, fmt.Errorf("tag category is empty")
			}
		}
		if strings.Contains(value, ",") || strings.Contains(value, ":") {
			return nil, fmt.Errorf("tag value contains a reserved comma or colon: %q", value)
		}
		if value == "" {
			return nil, fmt.Errorf("tag value is empty")
		}

		tag := Tag{Category: category, Value: value}
		identity := tag.String()
		if _, exists := seen[identity]; exists {
			continue
		}
		seen[identity] = struct{}{}
		parsed = append(parsed, tag)
	}
	return parsed, nil
}

func Strings(tags []Tag) []string {
	values := make([]string, len(tags))
	for i, tag := range tags {
		values[i] = tag.String()
	}
	return values
}
