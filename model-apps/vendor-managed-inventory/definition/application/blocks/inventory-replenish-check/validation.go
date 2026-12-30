package block

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func toInt64Val(v any) int64 {
	switch val := v.(type) {
	case int64:
		return val
	case float64:
		return int64(val)
	case json.Number:
		n, _ := val.Int64()
		return n
	default:
		n, _ := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(val)), 10, 64)
		return n
	}
}

func parseReplenishCheckInput(record map[string]any, rawInput any) (string, int64, error) {
	invID := strings.TrimSpace(fmt.Sprint(record["id"]))
	if record["id"] == nil || invID == "" {
		return "", 0, fmt.Errorf("缺少库存记录主键")
	}
	days := int64(7)
	if params, ok := rawInput.(map[string]any); ok && params["safetyDays"] != nil {
		d := toInt64Val(params["safetyDays"])
		if d > 0 {
			days = d
		}
	}
	return invID, days, nil
}
