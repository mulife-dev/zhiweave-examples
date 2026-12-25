package block

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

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

type thresholdRule struct {
	Key      string
	Version  string
	Metric   string
	Severity string
	Unit     string
	HasLower bool
	Lower    float64
	HasUpper bool
	Upper    float64
	RawLower any
	RawUpper any
}

func validateRule(item any, keys, metrics map[string]bool) (*thresholdRule, error) {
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
	return &thresholdRule{
		Key: key, Version: version, Metric: metric, Severity: severity, Unit: unit,
		HasLower: hasLower, Lower: lower, HasUpper: hasUpper, Upper: upper,
		RawLower: rule["lower"], RawUpper: rule["upper"],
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
