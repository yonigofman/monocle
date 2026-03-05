package rubyhash

import (
	"fmt"
	"strings"
)

// ToRuby converts a Go data structure (typically from YAML/JSON) into a Ruby Hash string.
func ToRuby(v interface{}) string {
	switch val := v.(type) {
	case string:
		return fmt.Sprintf("%q", val)
	case int, int64, float64:
		return fmt.Sprintf("%v", val)
	case bool:
		return fmt.Sprintf("%v", val)
	case nil:
		return "nil"
	case []interface{}:
		items := make([]string, len(val))
		for i, item := range val {
			items[i] = ToRuby(item)
		}
		return "[" + strings.Join(items, ", ") + "]"
	case map[string]interface{}:
		pairs := make([]string, 0, len(val))
		for k, v := range val {
			if isSimpleIdentifier(k) {
				pairs = append(pairs, fmt.Sprintf("%s: %s", k, ToRuby(v)))
			} else {
				pairs = append(pairs, fmt.Sprintf("%q => %s", k, ToRuby(v)))
			}
		}
		return "{" + strings.Join(pairs, ", ") + "}"
	case map[interface{}]interface{}:
		pairs := make([]string, 0, len(val))
		for k, v := range val {
			pairs = append(pairs, fmt.Sprintf("%s => %s", ToRuby(k), ToRuby(v)))
		}
		return "{" + strings.Join(pairs, ", ") + "}"
	default:
		return fmt.Sprintf("%v", val)
	}
}

func isSimpleIdentifier(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_') {
				return false
			}
		} else {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
				return false
			}
		}
	}
	return true
}
