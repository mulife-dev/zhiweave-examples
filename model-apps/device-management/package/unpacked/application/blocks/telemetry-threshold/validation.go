package block

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func extractRefID(val any) string {
	switch v := val.(type) {
	case nil:
		return ""
	case string:
		s := strings.TrimSpace(v)
		if s == "null" || s == "0" {
			return ""
		}
		return s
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

func applyRuleBoundOverride(rule map[string]any, rawLower, rawUpper any) {
	hasLower, _ := rule["hasLower"].(bool)
	lower, _ := rule["lowerNum"].(float64)
	rawL := rule["rawLower"]
	hasUpper, _ := rule["hasUpper"].(bool)
	upper, _ := rule["upperNum"].(float64)
	rawU := rule["rawUpper"]
	if rawLower != nil {
		if v, err := number(rawLower); err == nil {
			hasLower, lower, rawL = true, v, v
		}
	}
	if rawUpper != nil {
		if v, err := number(rawUpper); err == nil {
			hasUpper, upper, rawU = true, v, v
		}
	}
	if hasLower && hasUpper && lower >= upper {
		return
	}
	rule["hasLower"] = hasLower
	rule["lowerNum"] = lower
	rule["rawLower"] = rawL
	rule["hasUpper"] = hasUpper
	rule["upperNum"] = upper
	rule["rawUpper"] = rawU
}

// number accepts finite numeric values without treating null or booleans as zero.
func number(value any) (float64, error) {
	var result float64
	var err error
	switch v := value.(type) {
	case float64:
		result = v
	case int:
		result = float64(v)
	case int64:
		result = float64(v)
	case json.Number:
		result, err = strconv.ParseFloat(string(v), 64)
	case string:
		result, err = strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("指标或阈值必须是有限数值")
	}
	if err != nil || math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, fmt.Errorf("指标或阈值必须是有限数值")
	}
	return result, nil
}

func validateRule(item any, keys, metrics map[string]bool) (map[string]any, error) {
	rule, ok := item.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("规则必须是对象")
	}
	key, _ := rule["key"].(string)
	version, _ := rule["version"].(string)
	metric, _ := rule["metric"].(string)
	severity, _ := rule["severity"].(string)
	unit, _ := rule["unit"].(string)
	if key == "" || version == "" || keys[key] || metrics[metric] || unit == "" {
		return nil, fmt.Errorf("规则身份、指标或单位无效")
	}
	if metric != "temperature" && metric != "vibration" && metric != "loadPercent" {
		return nil, fmt.Errorf("规则引用未知指标")
	}
	if severity != "minor" && severity != "major" && severity != "critical" {
		return nil, fmt.Errorf("告警等级无效")
	}
	keys[key] = true
	metrics[metric] = true
	hasLower, hasUpper := rule["lower"] != nil, rule["upper"] != nil
	if !hasLower && !hasUpper {
		return nil, fmt.Errorf("规则至少设置一个边界")
	}
	var lower, upper float64
	var err error
	if hasLower {
		lower, err = number(rule["lower"])
		if err != nil {
			return nil, err
		}
	}
	if hasUpper {
		upper, err = number(rule["upper"])
		if err != nil {
			return nil, err
		}
	}
	if hasLower && hasUpper && lower >= upper {
		return nil, fmt.Errorf("下限必须小于上限")
	}
	return map[string]any{
		"key": key, "version": version, "metric": metric, "severity": severity, "unit": unit,
		"hasLower": hasLower, "lowerNum": lower, "hasUpper": hasUpper, "upperNum": upper,
		"rawLower": rule["lower"], "rawUpper": rule["upper"],
	}, nil
}

func alarmTitle(metric, direction string) string {
	switch metric + ":" + direction {
	case "temperature:below":
		return "温度低于下限告警"
	case "temperature:above":
		return "温度超上限告警"
	case "vibration:above":
		return "振动超上限告警"
	case "loadPercent:below":
		return "负载低于下限告警"
	case "loadPercent:above":
		return "负载超上限告警"
	case "temperature:normal", "vibration:normal", "loadPercent:normal":
		return "指标恢复正常"
	default:
		return "设备监测越界告警"
	}
}
