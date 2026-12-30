package block

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseFloatOrZero(val any) float64 {
	if val == nil {
		return 0
	}
	parsed, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(val)), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0
	}
	return parsed
}

func validateRewardAction(action string, record map[string]any) (any, float64, string, error) {
	if action != "issue" && action != "void" {
		return nil, 0, "", fmt.Errorf("不支持的奖励动作: %s", action)
	}
	memberID, ok := extractRefID(record["memberId"])
	if !ok {
		return nil, 0, "", fmt.Errorf("奖励单缺少所属会员引用")
	}
	pts, err := strconv.ParseFloat(fmt.Sprint(record["rewardPoints"]), 64)
	if err != nil || math.IsNaN(pts) || math.IsInf(pts, 0) || pts <= 0 {
		return nil, 0, "", fmt.Errorf("奖励积分必须大于 0")
	}
	status, _ := record["status"].(string)
	return memberID, pts, status, nil
}

func extractRefID(val any) (any, bool) {
	switch typed := val.(type) {
	case nil:
		return nil, false
	case int, int64, float64, string:
		if strings.TrimSpace(fmt.Sprint(typed)) == "" || fmt.Sprint(typed) == "0" {
			return nil, false
		}
		return typed, true
	case map[string]any:
		if id, ok := typed["id"]; ok && id != nil {
			return id, true
		}
	default:
		raw, err := json.Marshal(typed)
		if err == nil {
			var obj map[string]any
			if json.Unmarshal(raw, &obj) == nil {
				if id, ok := obj["id"]; ok && id != nil {
					return id, true
				}
			}
		}
	}
	return nil, false
}
