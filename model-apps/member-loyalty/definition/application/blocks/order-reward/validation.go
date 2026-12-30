package block

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func validateOrderSync(record map[string]any) (string, string, string, float64, error) {
	syncNo, _ := record["syncNo"].(string)
	if strings.TrimSpace(syncNo) == "" || len(syncNo) > 64 {
		return "", "", "", 0, fmt.Errorf("回传单号无效")
	}
	storeCode, _ := record["externalStoreCode"].(string)
	orderNo, _ := record["externalOrderNo"].(string)
	if strings.TrimSpace(storeCode) == "" || strings.TrimSpace(orderNo) == "" {
		return "", "", "", 0, fmt.Errorf("外部门店编码或订单编号不能为空")
	}
	if _, isStr := record["orderAmount"].(string); isStr {
		return "", "", "", 0, fmt.Errorf("消费金额不能为字符串")
	}
	amount, err := strconv.ParseFloat(fmt.Sprint(record["orderAmount"]), 64)
	if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return "", "", "", 0, fmt.Errorf("消费金额必须大于 0")
	}
	return syncNo, storeCode, orderNo, amount, nil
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

func parseFloatOrDefault(val any, fallback float64) float64 {
	if val == nil {
		return fallback
	}
	parsed, err := strconv.ParseFloat(fmt.Sprint(val), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return fallback
	}
	return parsed
}
