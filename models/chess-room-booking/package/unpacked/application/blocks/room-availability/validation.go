package block

import (
	"fmt"
	"strings"
)

func refID(v any) string {
	switch val := v.(type) {
	case map[string]any:
		if val["id"] != nil {
			return strings.TrimSpace(fmt.Sprint(val["id"]))
		}
		return ""
	case nil:
		return ""
	default:
		return strings.TrimSpace(fmt.Sprint(val))
	}
}

func parseAvailabilityInput(record map[string]any, rawInput any) (string, string, error) {
	roomID := refID(record["id"])
	if roomID == "" {
		return "", "", fmt.Errorf("缺少包间主键")
	}
	note := ""
	if params, ok := rawInput.(map[string]any); ok && params["note"] != nil {
		note = strings.TrimSpace(fmt.Sprint(params["note"]))
	}
	return roomID, note, nil
}
