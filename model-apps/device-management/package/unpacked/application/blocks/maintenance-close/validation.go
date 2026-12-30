package block

import (
	"encoding/json"
	"fmt"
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

func validateCloseRecord(record map[string]any) (string, string, string, error) {
	code, _ := record["code"].(string)
	deviceID := extractRefID(record["device"])
	if deviceID == "" {
		return "", "", "", fmt.Errorf("维保工单缺少设备标识")
	}
	alarmID := extractRefID(record["alarm"])
	return strings.TrimSpace(code), deviceID, alarmID, nil
}
