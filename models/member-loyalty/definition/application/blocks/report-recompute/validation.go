package block

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseFloat(val any) float64 {
	if val == nil {
		return 0
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(val)), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

func extractRefID(val any) string {
	switch typed := val.(type) {
	case nil:
		return ""
	case string:
		s := strings.TrimSpace(typed)
		if s == "" || s == "0" || s == "<nil>" {
			return ""
		}
		return s
	case int, int64, float64:
		s := strings.TrimSpace(fmt.Sprint(typed))
		if s == "" || s == "0" {
			return ""
		}
		return s
	case map[string]any:
		if id, ok := typed["id"]; ok && id != nil {
			return extractRefID(id)
		}
	default:
		raw, err := json.Marshal(typed)
		if err == nil {
			var obj map[string]any
			if json.Unmarshal(raw, &obj) == nil {
				if id, ok := obj["id"]; ok && id != nil {
					return extractRefID(id)
				}
			}
		}
	}
	return ""
}

func validateReportRecord(record map[string]any) (string, string, string, string, error) {
	status, _ := record["status"].(string)
	if status == "settled" {
		return "", "", "", "", fmt.Errorf("已结算月结单不可直接重算，请先执行重开对账")
	}
	reportID := extractRefID(record["id"])
	if reportID == "" {
		return "", "", "", "", fmt.Errorf("月结单缺少主键标识")
	}
	memberID := extractRefID(record["memberId"])
	if memberID == "" {
		return "", "", "", "", fmt.Errorf("月结单缺少会员引用")
	}
	periodKey, _ := record["periodKey"].(string)
	periodKey = strings.TrimSpace(periodKey)
	if periodKey == "" {
		return "", "", "", "", fmt.Errorf("月结单缺少结算账期")
	}
	ver := strings.TrimSpace(fmt.Sprint(record["version"]))
	if ver == "" || ver == "<nil>" || ver == "0" {
		ver = "1"
	}
	return reportID, memberID, periodKey, ver, nil
}
