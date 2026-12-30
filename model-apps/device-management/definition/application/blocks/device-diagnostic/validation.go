package block

import (
	"fmt"
	"strings"
)

func extractRef(v any) string {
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

func parseDiagnosticInput(record map[string]any, rawInput any) (string, string, string, error) {
	deviceID := extractRef(record["id"])
	if deviceID == "" {
		return "", "", "", fmt.Errorf("缺少设备主键")
	}
	mode := "quick"
	note := ""
	if params, ok := rawInput.(map[string]any); ok {
		if m := strings.TrimSpace(fmt.Sprint(params["mode"])); m != "" && params["mode"] != nil {
			mode = m
		}
		if n := strings.TrimSpace(fmt.Sprint(params["note"])); n != "" && params["note"] != nil {
			note = n
		}
	}
	return deviceID, mode, note, nil
}
