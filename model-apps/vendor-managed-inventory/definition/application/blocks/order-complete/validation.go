package block

import (
	"encoding/json"
	"strconv"
	"strings"
)

func extractRefID(val any) string {
	switch v := val.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case map[string]any:
		return extractRefID(v["id"])
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		var nested map[string]any
		if json.Unmarshal(raw, &nested) == nil {
			return extractRefID(nested["id"])
		}
		s := strings.Trim(strings.TrimSpace(string(raw)), "\"")
		if s == "null" || s == "0" {
			return ""
		}
		return s
	}
}

func toPositiveInt64(val any) (int64, bool) {
	switch v := val.(type) {
	case int:
		return int64(v), v > 0
	case int64:
		return v, v > 0
	case float64:
		return int64(v), v > 0
	case json.Number:
		n, err := v.Int64()
		return n, err == nil && n > 0
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n, err == nil && n > 0
	default:
		return 0, false
	}
}
